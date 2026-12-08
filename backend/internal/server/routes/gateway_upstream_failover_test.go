//go:build unit

package routes

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestChatUpstreamBridgeSwitchesBeforeOutput(t *testing.T) {
	const (
		first   = int64(4921)
		second  = int64(4922)
		role    = `data: {"choices":[{"index":0,"delta":{"role":"assistant"}}]}` + "\n\n"
		text    = `data: {"choices":[{"index":0,"delta":{"content":"first text"}}]}` + "\n\n"
		failure = `data: {"error":{"type":"rate_limit_error","message":"Rate limited"}}` + "\n\n"
		success = `data: {"choices":[{"index":0,"delta":{"content":"second text"},"finish_reason":"stop"}]}` + "\n\n"
	)
	for _, tc := range []struct {
		platform, clientModel, upstreamModel, path, firstBody string
		wantSwitch                                            bool
		idle                                                  bool
	}{
		{service.PlatformKimi, "kimi-k2.5", "kimi-k2.5", "/v1/messages", role + failure, true, false},
		{service.PlatformZhipu, "glm-5", "glm-5", "/v1/responses", role, true, false},
		{service.PlatformMiniMax, "MiniMax-M2.5", "MiniMax-M2.5", "/v1/responses", role + text + failure, false, false},
		{service.PlatformKimi, "kimi-k2.5", "kimi-k2.5", "/v1/chat/completions", role + failure, true, false},
		{service.PlatformZhipu, "glm-5", "glm-5", "/v1/chat/completions", role, true, true},
		{service.PlatformKimi, "kimi-k2.5", "kimi-k2.5", "/v1/responses", role, true, true},
	} {
		name := tc.platform + tc.path
		if tc.idle {
			name += "/idle"
		}
		t.Run(name, func(t *testing.T) {
			group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = tc.platform })
			mapping := map[string]any{tc.clientModel: tc.upstreamModel}
			accounts := []service.Account{
				newPoolPolicyAccountWithMapping(first, tc.platform, 1, mapping),
				newPoolPolicyAccountWithMapping(second, tc.platform, 2, mapping),
			}
			for i := range accounts {
				accounts[i].Credentials["api_protocol"] = service.APIProtocolChatCompletions
			}
			var closed chan struct{}
			interval := 0
			if tc.idle {
				interval = 1
			}
			upstream := &captureUpstream{response: func(_ *http.Request, id int64) *http.Response {
				if id == first {
					resp := compositeDispatchResponse("text/event-stream", tc.firstBody)
					if tc.idle {
						r, w := io.Pipe()
						t.Cleanup(func() { _ = w.Close() })
						closed = make(chan struct{})
						resp.Body = struct {
							io.Reader
							io.Closer
						}{io.MultiReader(strings.NewReader(tc.firstBody), r), upstreamTestCloseFunc(func() error {
							defer close(closed)
							return r.Close()
						})}
					}
					return resp
				}
				return compositeDispatchResponse("text/event-stream", success)
			}}
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
				group: group, accounts: accounts, upstream: upstream,
				gatewayCache: newStickyMemoryGatewayCache(), streamDataIntervalTimeout: interval,
			})
			body := fmt.Sprintf(`{"model":%q,"input":"hi","stream":true}`, tc.clientModel)
			switch tc.path {
			case "/v1/messages":
				body = fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"hi"}],"max_tokens":128,"stream":true}`, tc.clientModel)
			case "/v1/chat/completions":
				body = fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"hi"}],"stream":true}`, tc.clientModel)
			}
			newRequest := func() *http.Request {
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("session_id", "compat-bridge-failover")
				return req
			}
			req := newRequest()
			w := httptest.NewRecorder()
			if tc.idle {
				done := make(chan struct{})
				go func() {
					defer close(done)
					router.ServeHTTP(w, req)
				}()
				select {
				case <-done:
				case <-time.After(5 * time.Second):
					t.Fatal("gateway waited too long for an idle upstream")
				}
				select {
				case <-closed:
				default:
					t.Fatal("failed upstream body was not closed")
				}
			} else {
				router.ServeHTTP(w, req)
			}
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			wantIDs := []int64{first}
			if tc.wantSwitch {
				wantIDs = append(wantIDs, second)
				require.Contains(t, w.Body.String(), "second text")
				require.NotContains(t, w.Body.String(), "Rate limited")
				// A remains eligible for other sessions. This session must begin
				// its next request at B instead of retrying A and switching again.
				next := httptest.NewRecorder()
				router.ServeHTTP(next, newRequest())
				require.Equal(t, http.StatusOK, next.Code, next.Body.String())
				require.Contains(t, next.Body.String(), "second text")
				wantIDs = append(wantIDs, second)
			} else {
				require.Contains(t, w.Body.String(), "first text")
				require.Contains(t, w.Body.String(), "event: response.failed")
				require.NotContains(t, w.Body.String(), "event: response.completed")
			}
			var ids []int64
			for _, out := range upstream.capturedSnapshot() {
				require.True(t, strings.HasSuffix(out.path, "/chat/completions"), out.path)
				ids = append(ids, out.accountID)
			}
			require.True(t, slices.Equal(wantIDs, ids), "wanted upstreams %v, got %v", wantIDs, ids)
		})
	}
}

type upstreamTestCloseFunc func() error

func (fn upstreamTestCloseFunc) Close() error { return fn() }

func TestBufferedChatUpstreamSwitchesOnErrorEnvelopeOrReadFailure(t *testing.T) {
	const (
		first   = int64(4941)
		second  = int64(4942)
		limited = `{"error":{"type":"rate_limit_error","message":"Rate limited"}}`
		invalid = `{"error":{"type":"invalid_request_error","param":"temperature","message":"Invalid temperature"}}`
	)
	for _, tc := range []struct {
		name, path, body, envelope string
		readFailure                bool
	}{
		{"chat rate limited", "/v1/chat/completions", `{"model":"kimi-k2.5","messages":[{"role":"user","content":"hi"}]}`, limited, false},
		{"messages rate limited", "/v1/messages", `{"model":"kimi-k2.5","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}`, limited, false},
		{"responses rate limited", "/v1/responses", `{"model":"kimi-k2.5","input":"hi"}`, limited, false},
		{"responses interrupted", "/v1/responses", `{"model":"kimi-k2.5","input":"hi"}`, "", true},
		{"messages invalid request", "/v1/messages", `{"model":"kimi-k2.5","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}`, invalid, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = service.PlatformKimi })
			mapping := map[string]any{"kimi-k2.5": "kimi-k2.5"}
			accounts := []service.Account{
				newPoolPolicyAccountWithMapping(first, service.PlatformKimi, 1, mapping),
				newPoolPolicyAccountWithMapping(second, service.PlatformKimi, 2, mapping),
			}
			for i := range accounts {
				accounts[i].Credentials["api_protocol"] = service.APIProtocolChatCompletions
			}
			upstream := &captureUpstream{response: func(_ *http.Request, id int64) *http.Response {
				if id != first {
					return nil
				}
				resp := compositeDispatchResponse("application/json", tc.envelope)
				if tc.readFailure {
					resp.Body = io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF))
				}
				return resp
			}}
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{group: group, accounts: accounts, upstream: upstream})
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			want := []int64{first, second}
			if tc.envelope == invalid {
				require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
				require.Contains(t, w.Body.String(), "Invalid temperature")
				want = []int64{first}
			} else {
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				require.Contains(t, w.Body.String(), `"ok"`)
				require.NotContains(t, w.Body.String(), "Rate limited")
			}
			var seen []int64
			for _, attempt := range upstream.capturedSnapshot() {
				require.True(t, strings.HasSuffix(attempt.path, "/chat/completions"), attempt.path)
				seen = append(seen, attempt.accountID)
			}
			require.Equal(t, want, seen)
		})
	}
}

func TestOpenAIUpstreamSwitchesFreshRequestsWithoutReplayingContinuation(t *testing.T) {
	const (
		first  = int64(4931)
		second = int64(4932)
	)
	for _, name := range []string{"fresh conversation", "previous response"} {
		t.Run(name, func(t *testing.T) {
			group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = service.PlatformOpenAI })
			mapping := map[string]any{"gpt-4.1": "gpt-4.1"}
			accounts := []service.Account{
				newPoolPolicyAccountWithMapping(first, service.PlatformOpenAI, 1, mapping),
				newPoolPolicyAccountWithMapping(second, service.PlatformOpenAI, 2, mapping),
			}
			fresh := name == "fresh conversation"
			failFirst := fresh
			upstream := &captureUpstream{response: func(_ *http.Request, accountID int64) *http.Response {
				if failFirst && accountID == first {
					resp := compositeDispatchResponse("application/json", `{"error":{"type":"server_error","message":"Unavailable"}}`)
					if !fresh {
						resp.StatusCode = http.StatusServiceUnavailable
					}
					return resp
				}
				return nil
			}}
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{group: group, accounts: accounts, upstream: upstream})
			send := func(extra string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"gpt-4.1","input":"hello","stream":false`+extra+`}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("session_id", "native-responses-failover")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				return w
			}
			initial := send("")
			require.Equal(t, http.StatusOK, initial.Code, initial.Body.String())
			require.Contains(t, initial.Body.String(), "resp_pool")
			want := []int64{first, second, second}
			if fresh {
				next := send("")
				require.Equal(t, http.StatusOK, next.Code, next.Body.String())
				require.Contains(t, next.Body.String(), "resp_pool")
			} else {
				failFirst = true
				next := send(`,"previous_response_id":"resp_pool"`)
				require.GreaterOrEqual(t, next.Code, http.StatusInternalServerError, next.Body.String())
				want = []int64{first, first}
			}
			var seen []int64
			for _, out := range upstream.capturedSnapshot() {
				seen = append(seen, out.accountID)
			}
			require.Equal(t, want, seen)
		})
	}
}

func TestClaudeUpstreamSwitchesOnOverloadAfterPreamble(t *testing.T) {
	const (
		first  = int64(4931)
		second = int64(4932)
		model  = "claude-sonnet-4-5"
		start  = "event: message_start\n" + `data: {"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","model":"claude-sonnet-4-5","content":[],"usage":{"input_tokens":1}}}` + "\n\n"
		block  = "event: content_block_start\n" + `data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n"
		busy   = "event: error\n" + `data: {"type":"error","error":{"type":"overloaded_error","message":"First upstream overloaded"}}` + "\n\n"
		output = "event: content_block_delta\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"second upstream"}}` + "\n\n"
		stop   = "event: message_stop\n" + `data: {"type":"message_stop"}` + "\n\n"
	)
	group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = service.PlatformAnthropic })
	mapping := map[string]any{model: model}
	accounts := []service.Account{
		newPoolPolicyAccountWithMapping(first, service.PlatformAnthropic, 1, mapping),
		newPoolPolicyAccountWithMapping(second, service.PlatformAnthropic, 2, mapping),
	}
	for i := range accounts {
		accounts[i].Extra = map[string]any{"anthropic_passthrough": true}
	}
	upstream := &captureUpstream{response: func(_ *http.Request, id int64) *http.Response {
		if id == first {
			return compositeDispatchResponse("text/event-stream", start+block+busy)
		}
		return compositeDispatchResponse("text/event-stream", start+block+output+stop)
	}}
	router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{group: group, accounts: accounts, upstream: upstream})
	body := fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"hi"}],"max_tokens":128,"stream":true}`, model)
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "second upstream")
	require.NotContains(t, w.Body.String(), "First upstream overloaded")
	calls := upstream.capturedSnapshot()
	require.Len(t, calls, 2)
	require.Equal(t, []int64{first, second}, []int64{calls[0].accountID, calls[1].accountID})
}
