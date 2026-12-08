package service

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const DeepSeekAmbiguousBadRequestReason GatewayFailureReason = "deepseek_ambiguous_bad_request"

// A bare invalid-parameters envelope does not identify whether the request or
// the selected DeepSeek adapter rejected it. Try the remaining eligible
// accounts in this group without treating the error as account health evidence.
func isDeepSeekAmbiguousBadRequest(account *Account, body []byte) bool {
	if account == nil || account.Platform != PlatformDeepseek || !gjson.ValidBytes(body) {
		return false
	}
	if hit, _, _ := detectOpenAICyberPolicy(body); hit {
		return false
	}
	root := gjson.ParseBytes(body)
	for _, envelope := range []gjson.Result{root, root.Get("response")} {
		for _, key := range []string{"param", "code", "details", "detail", "reason", "errors"} {
			if signal := envelope.Get(key); signal.Type != gjson.Null && signal.String() != "" {
				return false
			}
		}
	}
	rejection := root.Get("error")
	if !rejection.Exists() {
		rejection = root.Get("response.error")
	}
	if !rejection.Exists() {
		rejection = root
	} else {
		switch root.Get("type").String() {
		case "", "error", "response.failed":
		default:
			return false
		}
	}
	if !rejection.IsObject() || !isDeepSeekGenericInvalidRequestType(rejection.Get("type").String()) {
		return false
	}
	message := strings.TrimSpace(rejection.Get("message").String())
	if !strings.EqualFold(strings.TrimSuffix(message, "."), "Invalid request parameters") {
		return false
	}
	bare := true
	rejection.ForEach(func(key, value gjson.Result) bool {
		switch key.String() {
		case "message", "type":
			return true
		case "code":
			bare = value.Type == gjson.Null || value.String() == "" || isDeepSeekGenericInvalidRequestType(value.String())
		case "param":
			bare = value.Type == gjson.Null || value.String() == ""
		default:
			bare = false
		}
		return bare
	})
	return bare
}

func isDeepSeekGenericInvalidRequestType(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "invalid_request", "invalid_request_error":
		return true
	default:
		return false
	}
}

func (s *OpenAIGatewayService) canRetryDeepSeekAmbiguousBadRequest(account *Account, status int, body []byte) bool {
	return s != nil && s.accountRepo != nil && status == http.StatusBadRequest && isDeepSeekAmbiguousBadRequest(account, body)
}

func (s *OpenAIGatewayService) deepSeekStreamFailover(c *gin.Context, resp *http.Response, account *Account, model string, payload []byte) *UpstreamFailoverError {
	if !s.canReplayDeepSeekStream(c, account) {
		return nil
	}
	if !gjson.GetBytes(payload, "error").IsObject() && !gjson.GetBytes(payload, "response.error").IsObject() {
		return nil
	}
	requestID := resp.Header.Get("x-request-id")
	message := extractOpenAISSEErrorMessage(payload)
	if isDeepSeekAmbiguousBadRequest(account, payload) {
		message = s.recordOpenAIStreamUpstreamError(c, account, false, requestID, "failover", payload, message)
		failure := newDeepSeekAmbiguousBadRequest(resp.Header, payload)
		failure.StreamFailedFrame = &OpenAIStreamFailedFrame{Platform: account.Platform, Payload: payload, Message: message}
		return failure
	}
	if shouldFailoverCompatibleStreamError(payload, message) {
		return s.newOpenAIStreamFailoverErrorWithModel(c, account, false, requestID, payload, message, model, resp.Header)
	}
	return nil
}

func (s *OpenAIGatewayService) canReplayDeepSeekStream(c *gin.Context, account *Account) bool {
	return s.managesDeepSeekFailover(account) && c != nil && c.Request != nil &&
		c.Request.Context().Err() == nil && !IsResponseCommitted(c) && !GatewayStreamSemanticOutputStarted(c)
}

func (s *OpenAIGatewayService) managesDeepSeekFailover(account *Account) bool {
	return s != nil && s.accountRepo != nil && account != nil && account.Platform == PlatformDeepseek
}

func newDeepSeekAmbiguousBadRequest(headers http.Header, body []byte) *UpstreamFailoverError {
	return &UpstreamFailoverError{
		StatusCode:        http.StatusBadRequest,
		ResponseBody:      body,
		ResponseHeaders:   headers.Clone(),
		Stage:             GatewayFailureStageRequestCompatibility,
		Scope:             GatewayFailureScopeRequest,
		Reason:            DeepSeekAmbiguousBadRequestReason,
		NextAccountAction: NextAccountRetry,
		ClientMessage:     "Invalid request parameters.",
	}
}
