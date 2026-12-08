package smartrouting

import (
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/http/httpguts"
)

// Codex falls back to HTTP on an upgrade response of 426. The model arrives
// after the upgrade, so choose the transport for the configured Key here and
// leave model selection, permission checks and billing to the HTTP request.
func (m *Module) codexWebSocketNeedsHTTP(c *gin.Context) bool {
	if c.Request.Method != http.MethodGet ||
		!strings.EqualFold(strings.TrimSpace(c.GetHeader("Upgrade")), "websocket") ||
		!httpguts.HeaderValuesContainsToken(c.Request.Header.Values("Connection"), "upgrade") ||
		!openai.IsCodexOfficialClientRequestStrict(c.Request.UserAgent()) {
		return false
	}
	switch c.FullPath() {
	case "/v1/responses", "/responses", "/backend-api/codex/responses":
	default:
		return false
	}
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key == nil || key.User == nil || key.GroupID == nil ||
		!compositeDispatchPrimaryAllowed(key.Group, service.CompositeRouteEndpointResponses) || key.Group.ClaudeCodeOnly ||
		service.NormalizeMaxReasoningEffort(key.Group.MaxReasoningEffort) != "" || len(key.Group.ReasoningEffortMappings) > 0 ||
		m.composite == nil || m.groups == nil || m.apiKeys == nil {
		return false
	}
	ctx := c.Request.Context()
	state := service.SmartRoutingStateFromContext(ctx)
	if state == nil || state.MainGroupID != *key.GroupID || smartRoutingForcePlatform(ctx) {
		return false
	}
	profile, err := m.requestProfile(ctx, key.ID)
	if err != nil || profile == nil || !profile.Enabled || !routingProfileUsable(profile) {
		return false
	}
	groupID := enabledCompositeGroupID(profile)
	if groupID <= 0 {
		return false
	}
	group, err := m.groups.GetByIDLite(ctx, groupID)
	if err != nil || !service.IsGroupContextValid(group) || !compositeGroupCompatible(key.Group, group) {
		return false
	}
	allowed, err := m.apiKeys.CheckSmartRoutingGroupPermission(ctx, key.UserID, group)
	return err == nil && allowed
}
