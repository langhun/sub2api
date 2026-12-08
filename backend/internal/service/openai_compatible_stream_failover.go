package service

import (
	"bufio"
	"errors"
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const (
	compatibleStreamPreambleMaxBytes = 64 * 1024
	compatibleStreamPreambleMaxItems = 64
)

func canReplayCompatibleStream(c *gin.Context) bool {
	return c != nil && c.Request != nil && c.Request.Context().Err() == nil &&
		!IsResponseCommitted(c) && !GatewayStreamSemanticOutputStarted(c)
}

func (s *OpenAIGatewayService) compatibleStreamFailover(c *gin.Context, resp *http.Response, account *Account, model string, payload []byte) *UpstreamFailoverError {
	if !canReplayCompatibleStream(c) {
		return nil
	}
	if account != nil && account.IsGrok() && isGrokContentPolicyRejection(http.StatusForbidden, payload) {
		return nil
	}
	if s.canRetryDeepSeekAmbiguousBadRequest(account, http.StatusBadRequest, payload) {
		return s.deepSeekStreamFailover(c, resp, account, model, payload)
	}
	message := extractOpenAISSEErrorMessage(payload)
	if !shouldFailoverCompatibleStreamError(payload, message) {
		return nil
	}
	return s.newOpenAIStreamFailoverErrorWithModel(c, account, false, resp.Header.Get("x-request-id"), payload, message, model, resp.Header)
}

func isCompatibleBufferedError(body []byte) bool {
	return (gjson.GetBytes(body, "error").IsObject() ||
		(gjson.GetBytes(body, "type").String() == "response.failed" && gjson.GetBytes(body, "response.error").IsObject())) &&
		gjson.ValidBytes(body)
}

func shouldFailoverCompatibleStreamError(payload []byte, message string) bool {
	if hit, _, _ := detectOpenAICyberPolicy(payload); hit || isOpenAIContextWindowError(message, payload) {
		return false
	}
	// Validation errors may say "please retry" with a different value.
	if openAIStreamFailedEventSemanticStatus(payload, message) == http.StatusBadRequest {
		return isOpenAITransientProcessingError(http.StatusBadRequest, message, payload) ||
			isOpenAICompatibleModelNotFound400(payload)
	}
	if openAIStreamErrorEventShouldFailover(payload, message) {
		return true
	}
	if !openAIStreamFailedEventShouldFailover(payload, message) {
		return false
	}
	if gjson.GetBytes(payload, "type").String() == "response.failed" {
		return true
	}
	switch firstNonEmpty(gjson.GetBytes(payload, "response.error.type").String(), gjson.GetBytes(payload, "error.type").String()) {
	case "api_error", "server_error", "internal_server_error":
		return true
	}
	for _, path := range openAIStreamErrorStatusPaths {
		status := gjson.GetBytes(payload, path).Int()
		if status == http.StatusRequestTimeout || status >= 500 && status <= 599 {
			return true
		}
	}
	return false
}

func (s *OpenAIGatewayService) compatibleEarlyStreamReadFailure(c *gin.Context, resp *http.Response, account *Account, model string, err error) *UpstreamFailoverError {
	if s.accountRepo == nil || !canReplayCompatibleStream(c) || errors.Is(err, bufio.ErrTooLong) ||
		!shouldClassifyOpenAIUpstreamStreamReadError(err, c.Request.Context()) {
		return nil
	}
	return s.newOpenAIStreamFailoverErrorWithModel(c, account, false, resp.Header.Get("x-request-id"), nil,
		"Upstream stream ended before returning output", model, resp.Header)
}

func (s *OpenAIGatewayService) compatibleAnthropicReadFailure(c *gin.Context, resp *http.Response, account *Account, model string, stream *anthropicCompatStream, err error) *UpstreamFailoverError {
	if stream.sawTerminal || stream.upstreamErrType != "" {
		return nil
	}
	return s.compatibleEarlyStreamReadFailure(c, resp, account, model, err)
}

func isCompatibleAnthropicPreamble(payload string) bool {
	event := gjson.Parse(payload)
	switch event.Get("type").String() {
	case "message_start":
		return event.Get("message.content.#").Int() == 0
	case "content_block_start":
		block := event.Get("content_block")
		switch block.Get("type").String() {
		case "text":
			return block.Get("text").String() == "" && !block.Get("citations.0").Exists()
		case "thinking":
			return block.Get("thinking").String() == "" && block.Get("signature").String() == ""
		}
	case "ping":
		return true
	}
	return false
}

type compatibleAnthropicPreambleBuffer struct {
	events    []*apicompat.AnthropicStreamEvent
	bytes     int
	exhausted bool
}

func (b *compatibleAnthropicPreambleBuffer) hold(payload string, event *apicompat.AnthropicStreamEvent) bool {
	if !isCompatibleAnthropicPreamble(payload) {
		return false
	}
	if event.Type == "ping" {
		return true
	}
	if len(b.events) >= compatibleStreamPreambleMaxItems || b.bytes+len(payload) > compatibleStreamPreambleMaxBytes {
		b.exhausted = true
		return false
	}
	b.events = append(b.events, event)
	b.bytes += len(payload)
	return true
}
