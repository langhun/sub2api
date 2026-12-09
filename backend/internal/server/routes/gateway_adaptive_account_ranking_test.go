//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestGatewayAdaptiveAccountRankingAvoidsFailedAccountAcrossRequests(t *testing.T) {
	for i, tc := range []struct {
		platform string
		model    string
		batch    bool
		disabled bool
		status   int
	}{
		{platform: service.PlatformDeepseek, model: "deepseek-chat", status: http.StatusServiceUnavailable},
		{platform: service.PlatformDeepseek, model: "deepseek-chat", batch: true, status: http.StatusUnauthorized},
		{platform: service.PlatformOpenAI, model: "gpt-4o-mini", status: http.StatusServiceUnavailable},
		{platform: service.PlatformOpenAI, model: "gpt-4o-mini", batch: true, status: http.StatusServiceUnavailable},
		{platform: service.PlatformDeepseek, model: "deepseek-chat", disabled: true, status: http.StatusServiceUnavailable},
	} {
		name := tc.platform + "/legacy"
		if tc.batch {
			name = tc.platform + "/load-batch"
		}
		if tc.disabled {
			name += "/ranking-disabled"
		}
		t.Run(name, func(t *testing.T) {
			first := int64(75100 + 2*i)
			second := first + 1
			a := newPoolPolicyAccountWithMapping(first, tc.platform, 1, map[string]any{tc.model: tc.model})
			b := newPoolPolicyAccountWithMapping(second, tc.platform, 800, map[string]any{tc.model: tc.model})
			a.Credentials["base_url"] = "https://adaptive-first.test"
			b.Credentials["base_url"] = "https://adaptive-second.test"
			upstream := &captureUpstream{response: func(_ *http.Request, id int64) *http.Response {
				if id == first {
					r := compositeDispatchResponse("application/json", `{"error":{"type":"server_error","message":"Upstream unavailable"}}`)
					r.StatusCode = tc.status
					return r
				}
				return nil
			}}
			group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = tc.platform })
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
				group: group, accounts: []service.Account{a, b}, upstream: upstream,
				adaptiveAccountRanking: !tc.disabled, loadBatch: tc.batch,
			})
			for _, sessionID := range []string{"original-session", "independent-session"} {
				req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
					strings.NewReader(`{"model":"`+tc.model+`","messages":[{"role":"user","content":"hello"}]}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("session_id", sessionID)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			}
			var ids []int64
			for _, req := range upstream.capturedSnapshot() {
				ids = append(ids, req.accountID)
			}
			want := []int64{first, second, second}
			if tc.disabled {
				want = []int64{first, second, first, second}
			}
			require.Equal(t, want, ids)
		})
	}
}

func TestGatewayAdaptiveRecoveryTriesLowerPriorityAccountAndKeepsWarmupLimited(t *testing.T) {
	for i, tc := range []struct {
		platform, model string
		batch           bool
	}{
		{service.PlatformDeepseek, "deepseek-chat", false},
		{service.PlatformDeepseek, "deepseek-chat", true},
		{service.PlatformOpenAI, "gpt-4o-mini", false},
		{service.PlatformOpenAI, "gpt-4o-mini", true},
	} {
		name := tc.platform + "/legacy"
		if tc.batch {
			name = tc.platform + "/load-batch"
		}
		t.Run(name, func(t *testing.T) {
			first := int64(75600 + i*2)
			group := newPoolPolicyGroup(func(g *service.Group) {
				g.Platform = tc.platform
				g.ID = int64(75680 + i)
			})
			a := newPoolPolicyAccountWithMapping(first, tc.platform, 1, map[string]any{tc.model: tc.model})
			b := newPoolPolicyAccountWithMapping(first+1, tc.platform, 800, map[string]any{tc.model: tc.model})
			ctx := service.WithAdaptiveAccountRanking(context.Background(), group.ID, tc.model, "/v1/chat/completions", false)
			attempt, err := service.BeginAdaptiveAccountAttempt(ctx, &b)
			require.NoError(t, err)
			attempt.Finish(ctx, nil, &service.UpstreamFailoverError{StatusCode: http.StatusServiceUnavailable}, true)
			upstream := &captureUpstream{}
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
				group: group, accounts: []service.Account{a, b}, upstream: upstream,
				gatewayCache: newStickyMemoryGatewayCache(), adaptiveAccountRanking: true, loadBatch: tc.batch,
			})
			send := func(session string) {
				req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
					strings.NewReader(`{"model":"`+tc.model+`","messages":[{"role":"user","content":"`+session+`"}]}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("session_id", session)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			}
			send("existing")
			t.Parallel()
			<-time.After(15 * time.Second)
			send("existing")
			send("recovery-trial")
			send("normal-new")
			var ids []int64
			for _, req := range upstream.capturedSnapshot() {
				ids = append(ids, req.accountID)
			}
			require.Equal(t, []int64{a.ID, a.ID, b.ID, a.ID}, ids)
		})
	}
}

func TestGatewayAdaptiveFirstOutputSwitchesBeforeSharedBudgetExpires(t *testing.T) {
	const model = "deepseek-chat"
	group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = service.PlatformDeepseek })
	a := newPoolPolicyAccountWithMapping(75650, group.Platform, 1, map[string]any{model: model})
	b := newPoolPolicyAccountWithMapping(75651, group.Platform, 2, map[string]any{model: model})
	a.Credentials["api_protocol"] = "chat_completions"
	b.Credentials["api_protocol"] = "chat_completions"
	upstream := &captureUpstream{response: func(req *http.Request, id int64) *http.Response {
		if id == a.ID {
			// No headers at all. The transport must see the primary deadline,
			// even though the downstream request itself remains alive.
			select {
			case <-req.Context().Done():
			case <-time.After(3 * time.Second):
			}
			r := compositeDispatchResponse("application/json", `{"error":{"type":"server_error","message":"late upstream"}}`)
			r.StatusCode = http.StatusServiceUnavailable
			return r
		}
		return compositeDispatchResponse("text/event-stream", `data: {"choices":[{"index":0,"delta":{"content":"backup text"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}}
	router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
		group: group, accounts: []service.Account{a, b}, upstream: upstream,
		adaptiveAccountRanking: true, streamFirstOutputTimeout: 1,
	})
	start := time.Now()
	w := postPoolPolicyRequest(t, router, "/v1/chat/completions", `{"model":"deepseek-chat","messages":[{"role":"user","content":"hello"}],"stream":true}`)
	require.Less(t, time.Since(start), 2*time.Second)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "backup text")
	require.NotContains(t, w.Body.String(), "late upstream")
	captured := upstream.capturedSnapshot()
	require.Len(t, captured, 2)
	require.Equal(t, a.ID, captured[0].accountID)
	require.Equal(t, b.ID, captured[1].accountID)
}

func TestGatewayAdaptiveAccountRankingPrefersHealthyButKeepsSlowFallback(t *testing.T) {
	for _, backup := range []bool{true, false} {
		name := "healthy-backup"
		if !backup {
			name = "slow-only"
		}
		t.Run(name, func(t *testing.T) {
			const model = "deepseek-chat"
			first := int64(75201)
			if !backup {
				first++
			}
			second := int64(75203)
			group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = service.PlatformDeepseek })
			a := newPoolPolicyAccountWithMapping(first, group.Platform, 1, map[string]any{model: model})
			accounts := []service.Account{a}
			if backup {
				accounts = append(accounts, newPoolPolicyAccountWithMapping(second, group.Platform, 800, map[string]any{model: model}))
			}
			// Seed recorded first-output samples without adding 24 seconds of
			// wall time per subtest. Selection still goes through a real route.
			for range 3 {
				ctx := service.WithAdaptiveAccountRanking(context.Background(), group.ID, model, "/v1/chat/completions", true)
				slow := 9000
				attempt, err := service.BeginAdaptiveAccountAttempt(ctx, &a)
				require.NoError(t, err)
				require.NotNil(t, attempt)
				attempt.Finish(ctx, &slow, nil, true)
			}
			upstream := &captureUpstream{response: func(_ *http.Request, _ int64) *http.Response {
				return compositeDispatchResponse("text/event-stream", `data: {"choices":[{"index":0,"delta":{"content":"ok"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
			}}
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
				group: group, accounts: accounts, upstream: upstream, adaptiveAccountRanking: true, loadBatch: true,
			})
			w := postPoolPolicyRequest(t, router, "/v1/chat/completions", `{"model":"deepseek-chat","messages":[{"role":"user","content":"hello"}],"stream":true}`)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			require.Contains(t, w.Body.String(), `"ok"`)
			captured := upstream.capturedSnapshot()
			require.Len(t, captured, 1)
			if backup {
				require.Equal(t, second, captured[0].accountID)
			} else {
				require.Equal(t, first, captured[0].accountID)
			}
		})
	}
}

func TestGatewayAdaptiveAccountRankingPreservesExistingSession(t *testing.T) {
	for i, platform := range []string{service.PlatformDeepseek, service.PlatformOpenAI} {
		for j, batch := range []bool{false, true} {
			name := platform + "/legacy"
			if batch {
				name = platform + "/load-batch"
			}
			t.Run(name, func(t *testing.T) {
				model := "deepseek-chat"
				if platform == service.PlatformOpenAI {
					model = "gpt-4o-mini"
				}
				first := int64(75300 + 4*i + 2*j)
				second := first + 1
				group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = platform })
				a := newPoolPolicyAccountWithMapping(first, platform, 1, map[string]any{model: model})
				b := newPoolPolicyAccountWithMapping(second, platform, 800, map[string]any{model: model})
				upstream := &captureUpstream{}
				router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
					group: group, accounts: []service.Account{a, b}, upstream: upstream,
					gatewayCache: newStickyMemoryGatewayCache(), adaptiveAccountRanking: true, loadBatch: batch,
				})
				send := func(session string) {
					req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
						strings.NewReader(`{"model":"`+model+`","messages":[{"role":"user","content":"`+session+`"}]}`))
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("session_id", session)
					w := httptest.NewRecorder()
					router.ServeHTTP(w, req)
					require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				}
				send("existing")
				ctx := service.WithAdaptiveAccountRanking(context.Background(), group.ID, model, "/v1/chat/completions", false)
				attempt, err := service.BeginAdaptiveAccountAttempt(ctx, &a)
				require.NoError(t, err)
				require.NotNil(t, attempt)
				attempt.Finish(ctx, nil, &service.UpstreamFailoverError{StatusCode: http.StatusServiceUnavailable}, true)
				send("existing")
				send("new")
				var ids []int64
				for _, req := range upstream.capturedSnapshot() {
					ids = append(ids, req.accountID)
				}
				require.Equal(t, []int64{first, first, second}, ids)
			})
		}
	}
}

func TestGatewayAdaptiveAccountRankingUsesScoreWhenBasePrioritiesMatch(t *testing.T) {
	const model = "deepseek-chat"
	group := newPoolPolicyGroup(func(g *service.Group) { g.Platform = service.PlatformDeepseek })
	accounts := []service.Account{
		newPoolPolicyAccountWithMapping(75401, group.Platform, 1, map[string]any{model: model}),
		newPoolPolicyAccountWithMapping(75402, group.Platform, 1, map[string]any{model: model}),
	}
	for i, account := range accounts {
		for range 3 - 2*i {
			ctx := service.WithAdaptiveAccountRanking(context.Background(), group.ID, model, "/v1/chat/completions", true)
			attempt, err := service.BeginAdaptiveAccountAttempt(ctx, &account)
			require.NoError(t, err)
			slow := 9000
			attempt.Finish(ctx, &slow, nil, true)
		}
	}
	upstream := &captureUpstream{response: func(_ *http.Request, _ int64) *http.Response {
		return compositeDispatchResponse("text/event-stream", `data: {"choices":[{"index":0,"delta":{"content":"ok"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}}
	router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
		group: group, accounts: accounts, upstream: upstream, adaptiveAccountRanking: true, loadBatch: true,
	})
	w := postPoolPolicyRequest(t, router, "/v1/chat/completions", `{"model":"deepseek-chat","messages":[{"role":"user","content":"hello"}],"stream":true}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	captured := upstream.capturedSnapshot()
	require.Len(t, captured, 1)
	require.Equal(t, accounts[1].ID, captured[0].accountID)
}
