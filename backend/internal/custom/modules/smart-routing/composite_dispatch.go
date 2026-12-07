package smartrouting

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

type requestProfileKey struct{}

func (m *Module) requestProfile(ctx context.Context, keyID int64) (*Profile, error) {
	if profile, ok := ctx.Value(requestProfileKey{}).(*Profile); ok && profile.APIKeyID == keyID {
		return profile, nil
	}
	return m.repo.Get(ctx, keyID)
}

// GatewayMiddleware runs after primary authentication and model admission but
// before the native gateway chooses its protocol handler. It only selects a group.
func (m *Module) GatewayMiddleware(resolver *service.CompositeRouteResolver, subscriptions *service.SubscriptionService, cfg *config.Config) gin.HandlerFunc {
	// Router setup runs once, before serving requests, and shares this resolver
	// with the routing preview. No model-route configuration is copied.
	m.composite = resolver
	var admission compositeSubscriptionService
	if subscriptions != nil {
		admission = subscriptions
	}
	return func(c *gin.Context) {
		if cfg != nil && !cfg.UsesSharedSimpleModePool() {
			m.selectCompositeGroup(c, admission, cfg.RunMode == config.RunModeSimple)
		}
		c.Next()
	}
}

func (m *Module) selectCompositeGroup(c *gin.Context, subscriptions compositeSubscriptionService, simpleMode bool) {
	endpoint := compositeDispatchEndpoint(c)
	if endpoint == "" || m.composite == nil {
		return
	}
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key == nil || key.User == nil || key.GroupID == nil ||
		!smartRoutingPrimaryPlatformAllowed(key.Group, endpoint) || key.Group.ClaudeCodeOnly ||
		(endpoint == service.CompositeRouteEndpointMessages && key.Group.Platform == service.PlatformOpenAI && !key.Group.AllowMessagesDispatch) {
		return
	}
	ctx := c.Request.Context()
	state := service.SmartRoutingStateFromContext(ctx)
	if state == nil || state.MainGroupID != *key.GroupID || smartRoutingForcePlatform(ctx) {
		return
	}
	profile, err := m.requestProfile(ctx, key.ID)
	if err != nil || profile == nil {
		return
	}
	ctx = context.WithValue(ctx, requestProfileKey{}, profile)
	c.Request = c.Request.WithContext(ctx)
	if !profile.Enabled || profile.Mode != "smart" || !routingProfileUsable(profile) {
		return
	}
	var compositeID int64
	for _, candidate := range profile.Groups {
		if candidate.Enabled && candidate.Platform == service.PlatformComposite {
			if compositeID != 0 {
				return
			}
			compositeID = candidate.GroupID
		}
	}
	if compositeID == 0 {
		return
	}
	body, err := pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
	if err != nil {
		if !middleware.RejectRequestBodyReadError(c, "middleware.smart_routing", err) {
			middleware.AbortWithRequestBodyReadFailure(c, "middleware.smart_routing", err)
		}
		return
	}
	requestmodel.ResetRequestBody(c.Request, body)
	if !gjson.ValidBytes(body) {
		return
	}
	model := requestmodel.FromBodyForRoute(c.FullPath(), c.GetHeader("Content-Type"), body)
	if model == "" || !key.Group.ModelAllowlist.Allows(model) ||
		service.IsExplicitImageGenerationIntentValidated(c.Request.URL.Path, model, body) {
		return
	}
	previous := ""
	var previousAccountID int64
	if endpoint == service.CompositeRouteEndpointResponses {
		if service.HasCompactionTriggerInInput(body) || gjson.GetBytes(body, "compaction_trigger").Exists() || gjson.GetBytes(body, "conversation").Exists() {
			return
		}
		previous = strings.TrimSpace(gjson.GetBytes(body, "previous_response_id").String())
		if previous != "" {
			groupID, accountID, err := m.lookupRoutingResponse(ctx, key, previous, true)
			if err != nil || groupID != compositeID || accountID <= 0 || m.openAI == nil {
				return
			}
			// A smart route record is not proof of ownership in the native pool.
			if nativeAccount, err := m.openAI.RoutingResponseAccount(ctx, compositeID, previous, key.UserID, key.ID); err != nil || nativeAccount != accountID {
				return
			}
			previousAccountID = accountID
		}
	}

	stream := gjson.GetBytes(body, "stream").Bool()
	rankState := &service.SmartRoutingRequestState{
		MainGroupID: state.MainGroupID, CurrentGroupID: state.CurrentGroupID,
		EndpointType: endpoint, RequestedModel: model, Stream: stream, SmartRoutingActive: true,
	}
	rankCtx := service.WithSmartRoutingState(ctx, rankState)
	var candidate *service.Group
	ranked, err := m.rankWithComposite(rankCtx, key, profile, model, nil, func(primary, group *service.Group) string {
		if group.ID != compositeID {
			return "candidate group changed during selection"
		}
		if !service.SmartRoutingPrimaryContractMatches(key.Group, primary, state.MainGroupID) || !primary.ModelAllowlist.Allows(model) ||
			(endpoint == service.CompositeRouteEndpointMessages && primary.Platform == service.PlatformOpenAI && !primary.AllowMessagesDispatch) {
			return "primary group contract changed"
		}
		if reason := m.compositeCandidateReason(rankCtx, primary, group, model, endpoint); reason != "" {
			return reason
		}
		candidate = group
		return ""
	})
	if err != nil || candidate == nil || len(ranked) == 0 {
		return
	}
	chosen := ranked[0]
	if previous != "" {
		for _, group := range ranked {
			if group.GroupID == candidate.ID {
				chosen = group
				break
			}
		}
	}
	if chosen.GroupID != candidate.ID || !chosen.Eligible {
		return
	}
	if m.apiKeys == nil {
		return
	}
	if allowed, err := m.apiKeys.CheckSmartRoutingGroupPermission(ctx, key.UserID, candidate); err != nil || !allowed {
		return
	}

	subscription, allowed := compositeDispatchSubscription(ctx, subscriptions, simpleMode, key.UserID, candidate)
	if !allowed {
		return
	}
	selectedKey := *key
	selectedKey.GroupID, selectedKey.Group = &candidate.ID, candidate
	state.NativeGroupDispatch = true
	state.CurrentGroupID, state.FinalGroupID = candidate.ID, candidate.ID
	state.RequestedModel, state.Stream = model, stream
	state.Observer, state.GroupSwitches = m, 1
	if previousAccountID > 0 {
		state.ContinuityGroupID, state.ContinuityAccountID = candidate.ID, previousAccountID
		state.ContinuityLocked = true
	}
	ctx = service.WithAPIKeyContext(ctx, &selectedKey)
	ctx = service.WithGroupContext(ctx, candidate)
	ctx = service.WithHeaderOverrideRequestScope(ctx, key.User.ID, key.ID, selectedKey.GroupID)
	c.Request = c.Request.WithContext(ctx)
	c.Set(string(middleware.ContextKeyAPIKey), &selectedKey)
	if subscription == nil {
		c.Set(string(middleware.ContextKeySubscription), nil)
	} else {
		c.Set(string(middleware.ContextKeySubscription), subscription)
	}
	m.recordDecision(ctx, key, profile, model, chosen, &service.SmartRouteDecision{GroupID: candidate.ID, Reason: chosen.Reason})
	if m.metrics != nil {
		m.metrics.recordDecisionByStrategy(profile.Strategy)
	}
}

func compositeDispatchEndpoint(c *gin.Context) string {
	if c.Request == nil || c.Request.Method != http.MethodPost {
		return ""
	}
	switch c.FullPath() {
	case "/v1/messages":
		return service.CompositeRouteEndpointMessages
	case "/v1/chat/completions", "/chat/completions":
		return service.CompositeRouteEndpointChatCompletions
	case "/v1/responses", "/responses", "/backend-api/codex/responses":
		return service.CompositeRouteEndpointResponses
	default:
		return ""
	}
}

func compositeGroupCompatible(primary, candidate *service.Group) bool {
	return primary != nil && candidate != nil && candidate.Platform == service.PlatformComposite &&
		candidate.IsActive() && !primary.ClaudeCodeOnly && !candidate.ClaudeCodeOnly &&
		(primary.Platform == service.PlatformOpenAI || primary.Platform == service.PlatformAnthropic) &&
		(primary.SubscriptionType == service.SubscriptionTypeStandard || primary.SubscriptionType == service.SubscriptionTypeSubscription) &&
		primary.SubscriptionType == candidate.SubscriptionType
}

func (m *Module) compositeCandidateReason(ctx context.Context, primary, candidate *service.Group, model, endpoint string) string {
	if m.composite == nil || !service.IsGroupContextValid(candidate) || !smartRoutingPrimaryPlatformAllowed(primary, endpoint) {
		return "native composite dispatch unavailable"
	}
	if service.NormalizeMaxReasoningEffort(primary.MaxReasoningEffort) != "" || len(primary.ReasoningEffortMappings) > 0 {
		return "primary reasoning effort policy requires its native group"
	}
	decision, err := m.composite.Resolve(ctx, candidate.ID, model, endpoint)
	if err != nil {
		return "composite model route unavailable"
	}
	if !decision.Matched || decision.OAuthAmbiguous() {
		return "model has no matching composite route"
	}
	if service.IsExplicitImageGenerationIntentValidated("", decision.UpstreamModel, nil) {
		return "image generation is not eligible for smart routing"
	}
	// Preserve the existing long-context pricing guard for OpenAI accounts
	// inside a composite group. This is a group admission check, not selection.
	if m.accounts == nil {
		return "account availability unavailable"
	}
	accounts, err := m.accounts.ListSchedulableByGroupID(ctx, candidate.ID)
	if err != nil {
		return "account availability unavailable"
	}
	if !compositeTargetAvailable(accounts, decision) {
		return "no schedulable accounts for the composite route"
	}
	if !candidate.LongContextPricingEnabled {
		openAIPossible := decision.TargetPlatform == service.PlatformOpenAI
		for _, platform := range decision.CandidatePlatforms {
			openAIPossible = openAIPossible || platform == service.PlatformOpenAI
		}
		if openAIPossible {
			for i := range accounts {
				if accounts[i].Platform != service.PlatformOpenAI || !accounts[i].IsOpenAILongContextBillingEnabled() {
					continue
				}
				primaryEnabled, primaryKnown := m.longContextPricingCapability(ctx, primary)
				if !primaryKnown {
					return "long-context pricing unavailable for comparison"
				}
				if !primaryEnabled {
					return "long-context pricing exceeds primary group"
				}
				break
			}
		}
	}
	return ""
}

func compositeTargetAvailable(accounts []service.Account, decision service.CompositeRouteDecision) bool {
	for i := range accounts {
		account := &accounts[i]
		if decision.TargetPlatform == "" {
			if slices.Contains(decision.CandidatePlatforms, account.Platform) {
				return true
			}
			continue
		}
		if account.Platform == decision.TargetPlatform ||
			((decision.TargetPlatform == service.PlatformAnthropic || decision.TargetPlatform == service.PlatformGemini) &&
				account.Platform == service.PlatformAntigravity && account.IsMixedSchedulingEnabled()) {
			return true
		}
	}
	return false
}

type compositeSubscriptionService interface {
	GetActiveSubscription(context.Context, int64, int64) (*service.UserSubscription, error)
	ValidateAndCheckLimits(*service.UserSubscription, *service.Group) (bool, error)
	EnsureWindowMaintenance(context.Context, *service.UserSubscription) (*service.UserSubscription, error)
}

func compositeDispatchSubscription(ctx context.Context, subscriptions compositeSubscriptionService, simpleMode bool, userID int64, group *service.Group) (*service.UserSubscription, bool) {
	if simpleMode || !group.IsSubscriptionType() {
		return nil, true
	}
	if subscriptions == nil {
		return nil, false
	}
	sub, err := subscriptions.GetActiveSubscription(ctx, userID, group.ID)
	if err != nil || sub == nil || sub.GroupID != group.ID || sub.UserID != userID {
		return nil, false
	}
	maintenance, err := subscriptions.ValidateAndCheckLimits(sub, group)
	if maintenance {
		sub, err = subscriptions.EnsureWindowMaintenance(ctx, sub)
		if err != nil || sub == nil || sub.GroupID != group.ID || sub.UserID != userID {
			return nil, false
		}
		_, err = subscriptions.ValidateAndCheckLimits(sub, group)
	}
	return sub, err == nil
}
