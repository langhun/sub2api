package smartrouting

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type websocketRoutingUserRepo struct {
	service.UserRepository
	user *service.User
}

func (r websocketRoutingUserRepo) GetByID(context.Context, int64) (*service.User, error) {
	return r.user, nil
}

func TestCodexWebSocketTransportForCompositeCandidate(t *testing.T) {
	for _, tc := range []struct {
		name, path, platform string
		enabled, candidate   bool
		allowed, codex       bool
		want                 int
	}{
		{"codex", "/backend-api/codex/responses", service.PlatformOpenAI, true, true, true, true, http.StatusUpgradeRequired},
		{"v1 alias", "/v1/responses", service.PlatformAnthropic, true, true, true, true, http.StatusUpgradeRequired},
		{"root alias", "/responses", service.PlatformOpenAI, true, true, true, true, http.StatusUpgradeRequired},
		{"disabled", "/v1/responses", service.PlatformOpenAI, false, true, true, true, http.StatusNoContent},
		{"same platform", "/v1/responses", service.PlatformOpenAI, true, false, true, true, http.StatusNoContent},
		{"revoked", "/v1/responses", service.PlatformOpenAI, true, true, false, true, http.StatusNoContent},
		{"direct composite", "/v1/responses", service.PlatformComposite, true, true, true, true, http.StatusNoContent},
		{"other client", "/v1/responses", service.PlatformOpenAI, true, true, true, false, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const keyID, userID, groupID, candidateID int64 = 11, 12, 13, 14
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })
			mainID := groupID
			main := &service.Group{ID: groupID, Platform: tc.platform, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard}
			composite := &service.Group{ID: candidateID, Platform: service.PlatformComposite, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard, Hydrated: true, IsExclusive: true}
			user := &service.User{ID: userID, Status: service.StatusActive}
			if tc.allowed {
				user.AllowedGroups = []int64{candidateID}
			}
			key := &service.APIKey{ID: keyID, UserID: userID, User: user, GroupID: &mainID, Group: main}
			if tc.codex && tc.platform != service.PlatformComposite {
				candidatePlatform := service.PlatformOpenAI
				if tc.candidate {
					candidatePlatform = service.PlatformComposite
				}
				mock.ExpectQuery("SELECT api_key_id").WithArgs(keyID).WillReturnRows(sqlmock.NewRows([]string{
					"api_key_id", "enabled", "mode", "strategy", "price_weight", "speed_weight", "success_weight", "sticky_ttl_seconds", "exploration_rate", "version",
				}).AddRow(keyID, tc.enabled, "smart", "price", 100, 0, 0, 0, 0, 1))
				mock.ExpectQuery("SELECT rg.group_id").WithArgs(keyID).WillReturnRows(sqlmock.NewRows([]string{
					"group_id", "sort_order", "enabled", "name", "platform",
				}).AddRow(candidateID, 0, true, "candidate", candidatePlatform))
			}
			groups := &routingGroupRepoStub{groups: map[int64]*service.Group{candidateID: composite}}
			cfg := &config.Config{}
			m := &Module{repo: NewRepository(db), groups: groups, apiKeys: service.NewAPIKeyService(nil, websocketRoutingUserRepo{user: user}, groups, nil, nil, nil, cfg)}
			r := gin.New()
			r.GET(tc.path, func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyAPIKey), key)
				state := &service.SmartRoutingRequestState{MainGroupID: groupID, CurrentGroupID: groupID}
				c.Request = c.Request.WithContext(service.WithSmartRoutingState(c.Request.Context(), state))
			}, m.GatewayMiddleware(service.NewCompositeRouteResolver(nil), nil, cfg), func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Connection", "Upgrade")
			req.Header.Set("Upgrade", "websocket")
			if tc.codex {
				req.Header.Set("User-Agent", "codex_cli_rs/0.146.0")
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, tc.want, w.Code, w.Body.String())
			if tc.want == http.StatusUpgradeRequired {
				require.Contains(t, w.Body.String(), "HTTP")
				require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			}
			require.Equal(t, groupID, *key.GroupID)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
