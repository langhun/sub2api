//go:build unit

package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type geminiNativeFailoverUpstream struct {
	service.HTTPUpstream
	seen []int64
	do   func(int64) (*http.Response, error)
}

func (u *geminiNativeFailoverUpstream) Do(_ *http.Request, _ string, accountID int64, _ int) (*http.Response, error) {
	u.seen = append(u.seen, accountID)
	return u.do(accountID)
}

func TestGeminiNativeFailoverKeepsSuccessfulAccountSticky(t *testing.T) {
	const (
		groupID = int64(9610)
		a       = int64(9611)
		b       = int64(9612)
		c       = int64(9613)
	)
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name     string
		status   int
		body     string
		wantNext int64
		rebind   bool
		stall    bool
	}{
		{"HTTP unavailable", http.StatusServiceUnavailable, `{"error":{"code":503,"message":"unavailable","status":"UNAVAILABLE"}}`, b, false, false},
		{"overload before stream content", http.StatusOK, ": upstream keepalive\n\ndata: {\"usageMetadata\":{\"promptTokenCount\":1}}\n\ndata: {\"error\":{\"code\":503,\"message\":\"unavailable\",\"status\":\"UNAVAILABLE\"}}\n\n", b, false, false},
		{"does not overwrite a concurrent rebind", http.StatusServiceUnavailable, `{"error":{"code":503,"message":"unavailable","status":"UNAVAILABLE"}}`, c, true, false},
		{"silent stream switches before output", http.StatusOK, ": upstream keepalive\n\n", b, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gid := groupID
			group := &service.Group{
				ID: gid, Hydrated: true, Platform: service.PlatformGemini, Status: service.StatusActive,
				RateMultiplier: 1, SubscriptionType: service.SubscriptionTypeStandard,
				ProfitControlEnabled: true, ProfitMinMargin: 0.5,
			}
			account := func(id int64, priority int) *service.Account {
				rate := 0.1
				return &service.Account{
					ID: id, Platform: service.PlatformGemini, Type: service.AccountTypeAPIKey, Status: service.StatusActive,
					Schedulable: true, Concurrency: 1, Priority: priority, RateMultiplier: &rate,
					Credentials:   map[string]any{"api_key": "test-key"},
					AccountGroups: []service.AccountGroup{{AccountID: id, GroupID: gid}},
				}
			}
			cache := &stickyWritebackCache{accountID: a}
			upstream := &geminiNativeFailoverUpstream{do: func(id int64) (*http.Response, error) {
				switch id {
				case a:
					contentType := "text/event-stream"
					if tt.status != http.StatusOK {
						contentType = "application/json"
					}
					body := io.NopCloser(strings.NewReader(tt.body))
					if tt.stall {
						reader, writer := io.Pipe()
						body = reader
						go func() { _, _ = io.WriteString(writer, tt.body) }()
						t.Cleanup(func() { _ = writer.Close(); _ = reader.Close() })
					}
					return &http.Response{
						StatusCode: tt.status, Header: http.Header{"Content-Type": []string{contentType}},
						Body: body,
					}, nil
				case b, c:
					if tt.rebind && id == b {
						cache.accountID = c
					}
					body := `data: {"candidates":[{"content":{"parts":[{"text":"served"}]},"finishReason":"STOP"}]}` + "\n\n"
					return &http.Response{
						StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"text/event-stream"}},
						Body: io.NopCloser(strings.NewReader(body)),
					}, nil
				default:
					return nil, errors.New("unexpected account")
				}
			}}
			cfg := &config.Config{RunMode: config.RunModeSimple}
			if tt.stall {
				cfg.Gateway.StreamFirstOutputTimeoutSeconds = 1
			}
			repo := &fakeGroupRepo{group: group}
			snapshot := service.NewSchedulerSnapshotService(&fakeSchedulerCache{accounts: []*service.Account{account(a, 1), account(b, 2), account(c, 3)}}, nil, nil, nil, nil)
			gateway := service.NewGatewayService(
				nil, repo, nil, nil, nil, nil, nil, cache, cfg,
				snapshot, nil, service.NewBillingService(cfg, nil), nil, nil, nil, nil,
				&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
			)
			billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billing.Stop)
			h := &GatewayHandler{
				gatewayService: gateway, billingCacheService: billing, cfg: cfg, maxAccountSwitchesGemini: 1,
				geminiCompatService: service.NewGeminiMessagesCompatService(nil, repo, nil, snapshot, nil, nil, upstream, nil, cfg),
				concurrencyHelper:   NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatNone, 0),
			}
			key := &service.APIKey{
				ID: 9620, UserID: 9630, GroupID: &gid, Group: group, Status: service.StatusActive,
				User: &service.User{ID: 9630, Concurrency: 1, Balance: 100},
			}
			router := gin.New()
			router.POST("/v1beta/models/*modelAction", func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyAPIKey), key)
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: key.UserID, Concurrency: 1})
				h.GeminiV1BetaModels(c)
			})
			for range 2 {
				req := httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-2.5-flash:streamGenerateContent?alt=sse",
					strings.NewReader(`{"contents":[{"role":"user","parts":[{"text":"same stream session"}]}]}`)).
					WithContext(context.WithValue(context.Background(), ctxkey.Group, group))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				require.Equal(t, http.StatusOK, rec.Code)
				require.Contains(t, rec.Body.String(), `"text":"served"`)
				require.NotContains(t, rec.Body.String(), "unavailable")
				require.NotContains(t, rec.Body.String(), "upstream keepalive")
			}
			require.Equal(t, []int64{a, b, tt.wantNext}, upstream.seen)
			require.Equal(t, tt.wantNext, cache.accountID)
		})
	}
}
