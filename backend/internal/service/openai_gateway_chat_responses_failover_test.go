package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestResponsesChatStream_RetryBeforeSemanticOutputOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const created = "data: {\"type\":\"response.created\",\"response\":{\"id\":\"resp_1\"}}\n\n"
	const content = "data: {\"type\":\"response.output_text.delta\",\"delta\":\"answer\"}\n\n"
	const transient = "data: {\"type\":\"error\",\"error\":{\"type\":\"server_error\",\"message\":\"temporary upstream failure\"}}\n\n"
	const invalid = "data: {\"type\":\"response.failed\",\"response\":{\"status\":\"failed\",\"error\":{\"code\":\"context_length_exceeded\",\"message\":\"input exceeds the context window\"}}}\n\n"
	const invalidParameter = "data: {\"type\":\"error\",\"error\":{\"type\":\"invalid_request_error\",\"code\":\"invalid_value\",\"param\":\"temperature\",\"message\":\"temperature must be between 0 and 2; please retry with a valid value\"}}\n\n"
	const moderation = "data: {\"type\":\"response.failed\",\"response\":{\"status\":\"failed\",\"error\":{\"code\":\"moderation_blocked\",\"message\":\"Request blocked by moderation; please retry with another prompt\"}}}\n\n"

	for _, mode := range []struct {
		name     string
		interval int
	}{
		{name: "synchronous"},
		{name: "timed", interval: 180},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, tc := range []struct {
				name       string
				stream     string
				readErr    error
				cancelled  bool
				wantRetry  bool
				wantOutput string
			}{
				{name: "empty EOF", wantRetry: true},
				{name: "created then EOF", stream: created, wantRetry: true},
				{name: "created then DONE", stream: created + "data: [DONE]\n\n", wantRetry: true},
				{name: "created then broken transport", stream: created, readErr: io.ErrUnexpectedEOF, wantRetry: true},
				{name: "created then transient error", stream: created + transient, wantRetry: true},
				{name: "cancelled before output", stream: created, cancelled: true},
				{name: "text then EOF", stream: created + content, wantOutput: "answer"},
				{name: "text then transient error", stream: created + content + transient, wantOutput: "answer"},
				{name: "context window error", stream: created + invalid, wantOutput: "input exceeds the context window"},
				{name: "parameter validation with retry wording", stream: created + invalidParameter, wantOutput: "temperature must be between 0 and 2"},
				{name: "moderation error with retry wording", stream: created + moderation, wantOutput: "Request blocked by moderation"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					rec := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(rec)
					c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
					if tc.cancelled {
						ctx, cancel := context.WithCancel(c.Request.Context())
						c.Request = c.Request.WithContext(ctx)
						cancel()
					}
					resp := &http.Response{
						Header: http.Header{"Content-Type": []string{"text/event-stream"}},
						Body:   io.NopCloser(strings.NewReader(tc.stream)),
					}
					if tc.readErr != nil {
						resp.Body = &openAIChatStreamReadErrorCloser{payload: []byte(tc.stream), err: tc.readErr}
					}
					svc := &OpenAIGatewayService{cfg: &config.Config{Gateway: config.GatewayConfig{StreamDataIntervalTimeout: mode.interval}}}

					result, err := svc.handleChatStreamingResponse(resp, c, &Account{ID: 1, Platform: PlatformOpenAI}, "model", "model", "model", time.Now(), 0)

					require.Error(t, err)
					var failure *UpstreamFailoverError
					if tc.wantRetry {
						require.ErrorAs(t, err, &failure)
						require.True(t, failure.ShouldRetryNextAccount())
						require.Nil(t, result, "an attempt that will be replayed must not return usage")
					} else {
						require.False(t, errors.As(err, &failure))
					}
					if tc.wantOutput == "" {
						require.False(t, c.Writer.Written(), "a role frame must not commit the downstream response")
						require.Empty(t, rec.Body.String())
					} else {
						require.Contains(t, rec.Body.String(), tc.wantOutput)
						require.NotContains(t, rec.Body.String(), "data: [DONE]")
					}
				})
			}
		})
	}
}

func TestResponsesChatStream_EmptyCompletionDoesNotReportTTFT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	resp := &http.Response{
		Header: http.Header{"Content-Type": []string{"text/event-stream"}},
		Body: io.NopCloser(strings.NewReader(
			"data: {\"type\":\"response.created\",\"response\":{\"id\":\"resp_1\"}}\n\n" +
				"data: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_1\",\"status\":\"completed\",\"output\":[]}}\n\n",
		)),
	}
	svc := &OpenAIGatewayService{}

	result, err := svc.handleChatStreamingResponse(resp, c, &Account{ID: 1, Platform: PlatformOpenAI}, "model", "model", "model", time.Now(), 0)

	require.NoError(t, err)
	require.Contains(t, rec.Body.String(), `"role":"assistant"`)
	require.Contains(t, rec.Body.String(), `"finish_reason":"stop"`)
	require.Contains(t, rec.Body.String(), "data: [DONE]")
	require.Nil(t, result.FirstTokenMs, "a response with no semantic content cannot have a first token")
}
