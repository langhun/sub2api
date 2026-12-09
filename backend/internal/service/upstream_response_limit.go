package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
)

var ErrUpstreamResponseBodyTooLarge = errors.New("upstream response body too large")
var errUpstreamResponseBodyTimeout = fmt.Errorf("reading upstream response body: %w", context.DeadlineExceeded)

// defaultUpstreamResponseReadMaxBytes 源自 config.DefaultUpstreamResponseReadMaxBytes，
// 仅在 cfg 为 nil 时作为兜底（测试或极端场景）。
const defaultUpstreamResponseReadMaxBytes = config.DefaultUpstreamResponseReadMaxBytes

func resolveUpstreamResponseReadLimit(cfg *config.Config) int64 {
	if cfg != nil && cfg.Gateway.UpstreamResponseReadMaxBytes > 0 {
		return cfg.Gateway.UpstreamResponseReadMaxBytes
	}
	return defaultUpstreamResponseReadMaxBytes
}

func readUpstreamResponseBodyLimited(reader io.Reader, maxBytes int64) ([]byte, error) {
	if reader == nil {
		return nil, errors.New("response body is nil")
	}
	if maxBytes <= 0 {
		maxBytes = defaultUpstreamResponseReadMaxBytes
	}

	body, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("%w: limit=%d", ErrUpstreamResponseBodyTooLarge, maxBytes)
	}
	return body, nil
}

func upstreamResponseBodyTimeout(cfg *config.Config) time.Duration {
	if cfg == nil {
		return 0
	}
	return time.Duration(cfg.Gateway.UpstreamResponseBodyTimeoutSeconds) * time.Second
}

// withUpstreamBodyReadDeadline closes the body to interrupt an in-flight HTTP
// read, while retaining the caller's own size and truncation policy.
func withUpstreamBodyReadDeadline(body io.ReadCloser, timeout time.Duration, read func() ([]byte, error)) ([]byte, error) {
	deadline := newUpstreamBodyDeadline(body, time.Now(), timeout)
	data, err := read()
	if !deadline.stop() && !errors.Is(err, ErrUpstreamResponseBodyTooLarge) {
		return data, errUpstreamResponseBodyTimeout
	}
	return data, err
}

func readUpstreamErrorBodyPrefix(body io.ReadCloser, limit int64, cfg *config.Config) ([]byte, error) {
	return withUpstreamBodyReadDeadline(body, upstreamResponseBodyTimeout(cfg), func() ([]byte, error) {
		return io.ReadAll(io.LimitReader(body, limit))
	})
}

// TooLargeWriter 在响应超限时向客户端写格式化的错误响应。
type TooLargeWriter func(c *gin.Context)

// ReadUpstreamResponseBody 读取上游非流式响应体。
// 超限时自动记录 ops error 并调用 onTooLarge 向客户端写错误。
func ReadUpstreamResponseBody(reader io.Reader, cfg *config.Config, c *gin.Context, onTooLarge TooLargeWriter) ([]byte, error) {
	return readUpstreamResponseBody(reader, cfg, c, onTooLarge, 0)
}

func readTextUpstreamResponseBody(reader io.Reader, cfg *config.Config, c *gin.Context, onTooLarge TooLargeWriter) ([]byte, error) {
	timeout := upstreamResponseBodyTimeout(cfg)
	if c != nil && c.Request != nil && OpenAIImageGenerationIntentFromContext(c.Request.Context()) {
		timeout = 0
	}
	return readUpstreamResponseBody(reader, cfg, c, onTooLarge, timeout)
}

func readUpstreamResponseBody(reader io.Reader, cfg *config.Config, c *gin.Context, onTooLarge TooLargeWriter, timeout time.Duration) ([]byte, error) {
	maxBytes := resolveUpstreamResponseReadLimit(cfg)
	read := func() ([]byte, error) { return readUpstreamResponseBodyLimited(reader, maxBytes) }
	var body []byte
	var err error
	if closer, ok := reader.(io.ReadCloser); ok {
		body, err = withUpstreamBodyReadDeadline(closer, timeout, read)
	} else {
		body, err = read()
	}
	if err != nil {
		if errors.Is(err, ErrUpstreamResponseBodyTooLarge) {
			setOpsUpstreamError(c, http.StatusBadGateway, "upstream response too large", "")
			if onTooLarge != nil {
				onTooLarge(c)
			}
		}
		return nil, err
	}
	return body, nil
}

func textUpstreamBodyTimeoutFailover(c *gin.Context, account *Account, resp *http.Response, err error) *UpstreamFailoverError {
	if !errors.Is(err, errUpstreamResponseBodyTimeout) || !canReplayCompatibleStream(c) {
		return nil
	}
	event := OpsUpstreamErrorEvent{
		UpstreamStatusCode: http.StatusGatewayTimeout,
		UpstreamRequestID:  firstNonEmpty(resp.Header.Get("x-request-id"), resp.Header.Get("x-goog-request-id")),
		Kind:               "response_body_timeout",
		Message:            "Upstream did not finish sending the response body before the deadline",
	}
	if account != nil {
		event.Platform, event.AccountID, event.AccountName = account.Platform, account.ID, account.Name
		event.ProxyID, event.ProxyName = opsUpstreamProxyID(account), opsUpstreamProxyName(account)
	}
	appendOpsUpstreamError(c, event)
	return &UpstreamFailoverError{
		StatusCode:        http.StatusGatewayTimeout,
		ResponseBody:      []byte(`{"error":{"type":"upstream_body_timeout","message":"Upstream response did not finish before the deadline"}}`),
		Scope:             GatewayFailureScopeAccount,
		NextAccountAction: NextAccountRetry,
		cause:             err,
	}
}

// anthropicTooLargeError 以 Anthropic Messages API 格式写入超限错误。
func anthropicTooLargeError(c *gin.Context) {
	c.JSON(http.StatusBadGateway, gin.H{
		"type": "error",
		"error": gin.H{
			"type":    "upstream_error",
			"message": "Upstream response too large",
		},
	})
}

// openAITooLargeError 以 OpenAI / Gemini 格式写入超限错误。
func openAITooLargeError(c *gin.Context) {
	c.JSON(http.StatusBadGateway, gin.H{
		"error": gin.H{
			"type":    "upstream_error",
			"message": "Upstream response too large",
		},
	})
}
