package service

import (
	"context"
	"fmt"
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

func TestGatewayForwardPreOutputAnthropicRequestRejectionDoesNotRetry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name, errType, code string
		wantStatus          int
	}{
		{"invalid request", "invalid_request_error", "", http.StatusBadRequest},
		{"policy rejection", "permission_error", "content_policy_violation", http.StatusForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
			parsed, err := ParseGatewayRequest(NewRequestBodyRef([]byte(`{"model":"claude-3-5-sonnet-latest","stream":true,"messages":[{"role":"user","content":"hello"}]}`)), PlatformAnthropic)
			require.NoError(t, err)

			const preamble = "data: {\"type\":\"message_start\",\"message\":{\"content\":[],\"usage\":{\"input_tokens\":1}}}\n\n"
			payload := fmt.Sprintf(`{"type":"error","error":{"type":%q,"code":%q,"message":"Request rejected"}}`, tt.errType, tt.code)
			upstream := &anthropicHTTPUpstreamRecorder{resp: &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(preamble + "data: " + payload + "\n\n")),
			}}
			svc := newForwardPartialUsageServiceForTest(upstream)
			result, err := svc.Forward(context.Background(), c, newAnthropicOAuthAccountForPartialUsageTest(), parsed)

			var failure *UpstreamFailoverError
			require.ErrorAs(t, err, &failure)
			require.False(t, failure.ShouldRetryNextAccount())
			require.False(t, failure.ShouldReportAccountScheduleFailure())
			require.Equal(t, tt.wantStatus, failure.StatusCode)
			require.Equal(t, tt.wantStatus, failure.ClientStatusCode)
			require.Equal(t, GatewayFailureScopeRequest, failure.Scope)
			require.Nil(t, result)
			require.False(t, c.Writer.Written())
			require.Empty(t, rec.Body.String())
		})
	}
}

type gatewayReleaseFlushRecorder struct {
	*httptest.ResponseRecorder
	flushed chan struct{}
}

func (r *gatewayReleaseFlushRecorder) Flush() {
	r.ResponseRecorder.Flush()
	select {
	case r.flushed <- struct{}{}:
	default:
	}
}

func TestNativeAnthropicPreOutputHeartbeatStillAllowsFailover(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := &gatewayReleaseFlushRecorder{httptest.NewRecorder(), make(chan struct{}, 1)}
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	svc := &OpenAIGatewayService{
		cfg:         &config.Config{Gateway: config.GatewayConfig{StreamKeepaliveInterval: 1}},
		accountRepo: &gatewayForwardErrorPolicyRepoStub{},
	}
	account := newAnthropicOAuthAccountForPartialUsageTest()
	reader, writer := io.Pipe()
	t.Cleanup(func() {
		_ = reader.Close()
		_ = writer.Close()
	})
	const preamble = "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"content\":[],\"usage\":{\"input_tokens\":1}}}\n\n"
	const overload = "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"overloaded_error\",\"message\":\"Overloaded\"}}\n\n"
	heartbeatObserved := make(chan bool, 1)
	go func() {
		defer func() { _ = writer.Close() }()
		_, _ = io.WriteString(writer, preamble)
		select {
		case <-rec.flushed:
			heartbeatObserved <- true
		case <-time.After(3 * time.Second):
			heartbeatObserved <- false
		}
		_, _ = io.WriteString(writer, overload)
	}()
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: reader}
	result, err := svc.handleNativeAnthropicStreamingResponse(c.Request.Context(), resp, c, account, "model", "model", "model", nil, time.Now())

	require.True(t, <-heartbeatObserved, "first semantic output stalled without emitting a heartbeat")
	var failure *UpstreamFailoverError
	require.ErrorAs(t, err, &failure)
	require.True(t, failure.ShouldRetryNextAccount())
	require.Nil(t, result)
	require.True(t, GatewayStreamHasOnlyHeartbeats(c))
	require.Equal(t, -1, OpenAICompactKeepaliveAdjustedWrittenSize(c))
	require.NotContains(t, rec.Body.String(), "event: error")

	const output = "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"ok\"}}\n\n" +
		"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	resp.Body = io.NopCloser(strings.NewReader(preamble + output))
	result, err = svc.handleNativeAnthropicStreamingResponse(c.Request.Context(), resp, c, account, "model", "model", "model", nil, time.Now())

	require.NoError(t, err)
	require.Equal(t, 1, result.Usage.InputTokens)
	require.Contains(t, rec.Body.String(), "event: ping")
	require.Equal(t, 1, strings.Count(rec.Body.String(), "event: message_start"))
	require.Equal(t, 1, strings.Count(rec.Body.String(), "event: message_stop"))
	require.True(t, GatewayStreamSemanticOutputStarted(c))
}

func TestNativeAnthropicRequestRejectionAfterHeartbeatStopsBeforeOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	c.Header("Content-Type", "text/event-stream")
	written, err := io.WriteString(c.Writer, "event: ping\ndata: {\"type\":\"ping\"}\n\n")
	require.NoError(t, err)
	c.Writer.Flush()
	RecordGatewayStreamHeartbeat(c, written)
	recordOpenAIStreamKeepaliveBytes(c, written)
	svc := &OpenAIGatewayService{}
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"text/event-stream"}},
		Body: io.NopCloser(strings.NewReader(
			"event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"content\":[]}}\n\n" +
				"event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"invalid_request_error\",\"message\":\"Request rejected\"}}\n\n" +
				"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")),
	}

	result, err := svc.handleNativeAnthropicStreamingResponse(c.Request.Context(), resp, c, newAnthropicOAuthAccountForPartialUsageTest(), "model", "model", "model", nil, time.Now())

	var failure *UpstreamFailoverError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, http.StatusBadRequest, failure.ClientStatusCode)
	require.False(t, failure.ShouldRetryNextAccount())
	require.Nil(t, result)
	require.True(t, GatewayStreamHasOnlyHeartbeats(c))
}
