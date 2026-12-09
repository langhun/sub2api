//go:build unit

package routes

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAntigravityGatewaySwitchesAfterHeartbeat(t *testing.T) {
	for _, tc := range []struct{ path, payload, terminal string }{
		{"/v1/chat/completions", `{"model":"gemini-3.1-pro-high","messages":[{"role":"user","content":"hi"}],"stream":true}`, "data: [DONE]"},
		{"/v1/responses", `{"model":"gemini-3.1-pro-high","input":"hi","stream":true}`, "event: response.completed"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			const first, second = int64(4961), int64(4962)
			group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = service.PlatformAntigravity })
			account := func(id int64, priority int) service.Account {
				a := newPoolPolicyAccountWithMapping(id, service.PlatformAntigravity, priority,
					map[string]any{"gemini-3.1-pro-high": "gemini-3.1-pro-high"})
				a.Type = service.AccountTypeOAuth
				a.Credentials["access_token"] = "test-oauth-token"
				a.Credentials["project_id"] = "test-project"
				return a
			}
			upstream := &captureUpstream{response: func(_ *http.Request, id int64) *http.Response {
				if id == first {
					r := compositeDispatchResponse("text/event-stream", "")
					reader, writer := io.Pipe()
					t.Cleanup(func() { _ = writer.Close(); _ = reader.Close() })
					r.Body = reader
					return r
				}
				return compositeDispatchResponse("text/event-stream",
					`data: {"response":{"responseId":"healthy","candidates":[{"content":{"parts":[{"text":"second upstream answer"}]},"finishReason":"STOP"}]}}`+"\n\n")
			}}
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
				group: group, accounts: []service.Account{account(first, 1), account(second, 2)},
				upstream: upstream, enableAntigravity: true, streamDataIntervalTimeout: 2, streamKeepaliveInterval: 1,
			})
			w := postPoolPolicyRequest(t, router, tc.path, tc.payload)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			require.Contains(t, w.Body.String(), ": ping")
			require.Contains(t, w.Body.String(), "second upstream answer")
			if tc.path == "/v1/responses" {
				require.Equal(t, 1, strings.Count(w.Body.String(), "event: response.output_text.delta"))
			} else {
				require.Equal(t, 1, strings.Count(w.Body.String(), "second upstream answer"))
			}
			require.Equal(t, 1, strings.Count(w.Body.String(), tc.terminal))
			require.NotContains(t, w.Body.String(), "first_output_timeout")
			var ids []int64
			for _, req := range upstream.capturedSnapshot() {
				ids = append(ids, req.accountID)
			}
			require.Equal(t, []int64{first, second}, ids)
		})
	}
}
