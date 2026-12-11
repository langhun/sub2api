//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type groupOpenAITextUpstream struct{ compositeDispatchUpstream }

func (u *groupOpenAITextUpstream) Do(req *http.Request, _ string, accountID int64, _ int) (*http.Response, error) {
	body := u.record(req, accountID)
	if accountID == 7221 && gjson.GetBytes(body, "stream").Bool() {
		return compositeDispatchResponse("text/event-stream",
			"data: "+`{"id":"chat-test","object":"chat.completion.chunk","model":"gpt-5","choices":[{"index":0,"delta":{"role":"assistant","content":"ok"},"finish_reason":null}]}`+"\n\n"+
				"data: "+`{"id":"chat-test","object":"chat.completion.chunk","model":"gpt-5","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`+"\n\n"+
				"data: [DONE]\n\n"), nil
	}
	return u.respond(req, body), nil
}

func (u *groupOpenAITextUpstream) DoWithTLS(req *http.Request, proxy string, accountID int64, concurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.Do(req, proxy, accountID, concurrency)
}

func TestOrdinaryGroupOpenAITextDiscoveryAndDispatch(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const groupID int64 = 7210
	const textModel = "hermes-gpt"
	for _, platform := range []string{service.PlatformGemini, service.PlatformDeepseek} {
		t.Run(platform, func(t *testing.T) {
			group := &service.Group{
				ID: groupID, Platform: platform, Status: service.StatusActive, Hydrated: true,
				SubscriptionType: service.SubscriptionTypeStandard, RateMultiplier: 1,
			}
			user := &service.User{ID: 7211, Status: service.StatusActive, Balance: 10}
			key := &service.APIKey{ID: 7212, GroupID: &group.ID, Group: group, UserID: user.ID, User: user}
			account := func(id, membership int64, platform string, mapping map[string]any) service.Account {
				return service.Account{
					ID: id, Platform: platform, Type: service.AccountTypeAPIKey,
					Status: service.StatusActive, Schedulable: true, Concurrency: 4, GroupIDs: []int64{membership},
					Credentials: map[string]any{
						"api_key": "test-key", "base_url": "https://upstream.test/v1", "model_mapping": mapping,
					},
					Extra: map[string]any{"openai_responses_supported": false},
				}
			}
			repo := &compositeDispatchAccountRepo{accounts: []service.Account{
				account(7220, groupID, platform, map[string]any{"native-text": "native-text", "shared": "native-text"}),
				account(7221, groupID, service.PlatformOpenAI, map[string]any{
					textModel: "gpt-5", "allowlist-hidden": "gpt-5", "shared": "gpt-5", "gpt-image-1": "gpt-image-1",
					"image-alias": "gpt-image-1",
				}),
				account(7222, groupID+1, service.PlatformOpenAI, map[string]any{textModel: "gpt-5", "outside-only": "gpt-5"}),
			}}
			upstream := &groupOpenAITextUpstream{}
			groupRepo := &compositeDispatchGroupRepo{group: group}
			resolver := service.NewCompositeRouteResolver(nil)
			enabled := false
			resolver.SetGroupRoutingPolicy(func(_ context.Context, id int64) bool { return enabled && id == groupID })
			cfg := &config.Config{RunMode: config.RunModeStandard}
			cfg.Gateway.MaxBodySize = 1024 * 1024
			cfg.Gateway.TextMaxBodySize = 1024 * 1024
			cfg.Gateway.MaxAccountSwitches = 3
			billing := service.NewBillingService(cfg, nil)
			billingCache := service.NewBillingCacheService(nil, compositeDispatchUserRepo{user: user}, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billingCache.Stop)
			concurrency := service.NewConcurrencyService(&compositeDispatchConcurrencyCache{})
			channel := service.NewChannelService(compositeDispatchChannelRepo{}, groupRepo, nil, nil, nil)
			generic := service.NewGatewayService(
				repo, groupRepo, nil, nil, nil, nil, nil, nil, cfg, nil, concurrency, billing,
				nil, billingCache, nil, upstream, &service.DeferredService{}, nil, nil, nil,
				nil, nil, nil, channel, nil, resolver, nil, nil,
			)
			openAI := service.NewOpenAIGatewayService(
				repo, nil, nil, nil, nil, nil, nil, cfg, nil, nil, billing, nil, billingCache,
				upstream, &service.DeferredService{}, nil, nil, nil, channel, nil, nil, nil,
			)
			handlers := &handler.Handlers{
				Gateway: handler.NewGatewayHandler(
					generic, nil, nil, nil, nil, concurrency, billingCache, nil, nil, nil, nil, nil, nil, cfg, nil,
				),
				OpenAIGateway: handler.NewOpenAIGatewayHandler(
					openAI, concurrency, billingCache, &service.APIKeyService{}, nil, nil, nil, nil, cfg,
				),
				AsyncImage: handler.NewAsyncImageHandler(nil, nil),
			}
			router := gin.New()
			forced := false
			var selectedPlatform string
			RegisterGatewayRoutes(router, handlers, middleware.APIKeyAuthMiddleware(func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyAPIKey), key)
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: user.ID, Concurrency: 1})
				ctx := service.WithAPIKeyContext(c.Request.Context(), key)
				if forced {
					ctx = context.WithValue(ctx, ctxkey.ForcePlatform, platform)
				}
				c.Request = c.Request.WithContext(ctx)
				c.Next()
			}), nil, nil, nil, nil, resolver, cfg, func(c *gin.Context) {
				selectedPlatform = getGroupPlatform(c)
				effectiveKey, ok := middleware.GetAPIKeyFromContext(c)
				require.True(t, ok)
				require.Same(t, key, effectiveKey)
				c.Next()
			})

			request := func(method, path, body string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(method, path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				return rec
			}
			models := func(path string) []string {
				rec := request(http.MethodGet, path, "")
				require.Equal(t, http.StatusOK, rec.Code, "%s: %s", path, rec.Body.String())
				require.Equal(t, "list", gjson.Get(rec.Body.String(), "object").String())
				var models []string
				gjson.Get(rec.Body.String(), "data").ForEach(func(_, entry gjson.Result) bool {
					models = append(models, entry.Get("id").String())
					return true
				})
				return models
			}
			require.ElementsMatch(t, []string{"native-text", "shared"}, models("/v1/models"))
			enabled = true
			require.ElementsMatch(t, []string{"native-text", "shared", textModel, "allowlist-hidden"}, models("/v1/models"))
			forced = true
			require.ElementsMatch(t, []string{"native-text", "shared"}, models("/v1/models"))
			forced = false

			group.ModelAllowlist = service.GroupModelAllowlist{
				Enabled: true, Models: []string{"native-text", "shared", textModel, "outside-only", "image-alias"},
			}
			require.ElementsMatch(t, []string{"native-text", "shared", textModel}, models("/models"))
			for _, path := range []string{"/v1/chat/completions", "/chat/completions", "/v1/responses", "/responses"} {
				body := `{"model":"hermes-gpt","messages":[{"role":"user","content":"hi"}]}`
				if strings.HasSuffix(path, "/responses") {
					body = `{"model":"hermes-gpt","input":"hi"}`
				}
				rec := request(http.MethodPost, path, body)
				require.Equal(t, http.StatusOK, rec.Code, "%s: %s (upstream calls: %d)", path, rec.Body.String(), len(upstream.snapshot()))
				require.Equal(t, service.PlatformOpenAI, selectedPlatform)
				require.Contains(t, rec.Body.String(), `"ok"`)
			}
			captured := upstream.snapshot()
			require.Len(t, captured, 4)
			for _, call := range captured {
				require.Equal(t, int64(7221), call.accountID)
				require.Equal(t, "/v1/chat/completions", call.path)
				require.Equal(t, "gpt-5", call.model)
			}
			rec := request(http.MethodPost, "/v1/chat/completions", `{"model":"allowlist-hidden","messages":[{"role":"user","content":"hi"}]}`)
			require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
			require.Equal(t, "model_not_found", gjson.Get(rec.Body.String(), "error.code").String())
			require.Len(t, upstream.snapshot(), 4)
			rec = request(http.MethodPost, "/v1/chat/completions", `{"model":"image-alias","messages":[{"role":"user","content":"hi"}]}`)
			require.GreaterOrEqual(t, rec.Code, http.StatusBadRequest, rec.Body.String())
			require.Len(t, upstream.snapshot(), 4)
			for _, body := range []string{
				`{"model":"outside-only","input":"hi"}`,
				`{"model":"shared","input":"hi"}`,
				`{"model":"hermes-gpt","input":"hi","tools":[{"type":"image_generation"}]}`,
			} {
				request(http.MethodPost, "/v1/responses", body)
				require.Equal(t, platform, selectedPlatform)
			}
			for _, call := range upstream.snapshot()[4:] {
				require.Equal(t, int64(7220), call.accountID)
			}
			repo.accounts[1].Schedulable = false
			before := len(upstream.snapshot())
			rec = request(http.MethodPost, "/v1/chat/completions", `{"model":"hermes-gpt","messages":[{"role":"user","content":"hi"}]}`)
			require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
			require.Len(t, upstream.snapshot(), before, "a cached model route must not use the account from another group")
		})
	}
}
