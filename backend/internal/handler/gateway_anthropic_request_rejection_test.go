package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayAnthropicRequestRejectionPreservesClientError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gateway, openAI := &GatewayHandler{}, &OpenAIGatewayHandler{}
	for _, handler := range []struct {
		name  string
		write func(*gin.Context, *service.UpstreamFailoverError)
	}{
		{"gateway", func(c *gin.Context, err *service.UpstreamFailoverError) {
			gateway.handleFailoverExhausted(c, err, service.PlatformAnthropic, false)
		}},
		{"openai", func(c *gin.Context, err *service.UpstreamFailoverError) {
			openAI.handleAnthropicFailoverExhausted(c, err, false)
		}},
	} {
		for _, tc := range []struct {
			errType string
			status  int
		}{
			{"invalid_request_error", http.StatusBadRequest},
			{"permission_error", http.StatusForbidden},
		} {
			for _, state := range []struct {
				name string
				ping string
			}{
				{name: "before commit"},
				{name: "after heartbeat", ping: "event: ping\ndata: {\"type\":\"ping\"}\n\n"},
			} {
				t.Run(handler.name+"/"+tc.errType+"/"+state.name, func(t *testing.T) {
					rec := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(rec)
					c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
					if state.ping != "" {
						c.Header("Content-Type", "text/event-stream")
						_, err := c.Writer.WriteString(state.ping)
						require.NoError(t, err)
						c.Writer.Flush()
					}

					handler.write(c, &service.UpstreamFailoverError{
						StatusCode:        tc.status,
						ClientStatusCode:  tc.status,
						ClientMessage:     "Request rejected",
						Reason:            service.AnthropicStreamRequestRejectedReason,
						Scope:             service.GatewayFailureScopeRequest,
						NextAccountAction: service.NextAccountStop,
					})

					require.True(t, service.IsOpsRequestScopedError(c))
					expectedJSON := `{"type":"error","error":{"type":"` + tc.errType + `","message":"Request rejected"}}`
					if state.ping == "" {
						require.Equal(t, tc.status, rec.Code)
						require.JSONEq(t, expectedJSON, rec.Body.String())
						return
					}
					require.Equal(t, http.StatusOK, rec.Code)
					body := rec.Body.String()
					require.True(t, strings.HasPrefix(body, state.ping))
					lines := strings.Split(strings.TrimPrefix(body, state.ping), "\n")
					require.Len(t, lines, 4)
					event, eventOK := strings.CutPrefix(lines[0], "event:")
					require.True(t, eventOK)
					require.Equal(t, "error", strings.TrimSpace(event))
					payload, dataOK := strings.CutPrefix(lines[1], "data:")
					require.True(t, dataOK)
					require.JSONEq(t, expectedJSON, payload)
					require.Empty(t, lines[2])
					require.Empty(t, lines[3])
				})
			}
		}
	}
}
