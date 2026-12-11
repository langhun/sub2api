package smartrouting

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

type requestProfileKey struct{}

type initialRoutingRankKey struct{}

// The ingress snapshot can age while the native handler waits for a user slot.
const initialRoutingRankMaxAge = time.Second

type initialRoutingRank struct {
	state            *service.SmartRoutingRequestState
	groups           []Group
	claudeCodeClient bool
	rankedAt         time.Time
}

// takeInitialRoutingRank is only for the first native scheduler call after
// ingress. Refresh an expired or empty ordinary pool before returning NoRoute.
func takeInitialRoutingRank(ctx context.Context, state *service.SmartRoutingRequestState, model string, excluded map[int64]struct{}) []Group {
	initial, _ := ctx.Value(initialRoutingRankKey{}).(*initialRoutingRank)
	if initial == nil || len(initial.groups) == 0 {
		return nil
	}
	groups, basis := initial.groups, initial.state
	initial.groups, initial.state = nil, nil
	if time.Since(initial.rankedAt) >= initialRoutingRankMaxAge || !groups[0].Eligible {
		return nil
	}
	nativeModel := basis.RequestedModel
	if basis.EndpointType == service.CompositeRouteEndpointMessages && basis.RequiredOpenAICapability == service.OpenAIEndpointCapabilityChatCompletions {
		nativeModel = service.NormalizeOpenAICompatRequestedModel(nativeModel)
	}
	if state.MainGroupID != basis.MainGroupID || state.CurrentGroupID != basis.CurrentGroupID ||
		state.EndpointType != basis.EndpointType || state.Stream != basis.Stream ||
		service.IsClaudeCodeClient(ctx) != initial.claudeCodeClient ||
		state.RequestedModel != basis.RequestedModel || model != nativeModel ||
		state.RequiredOpenAICapability != basis.RequiredOpenAICapability ||
		state.RequiredOpenAITransport != basis.RequiredOpenAITransport ||
		state.RequiredOpenAIImageCapability != "" || state.RequireCompact || state.ImageGenerationIntent ||
		state.ContinuityLocked || state.ContinuityGroupID > 0 ||
		state.Attempt != 0 || state.TotalAttempts != 0 || state.CapacityRetries != 0 ||
		len(excluded) != 0 || len(state.ExhaustedGroups) != 0 || len(state.TriedGroups) != 0 ||
		len(state.FailedAccountGroups) != 0 || len(state.BillingRejectedGroups) != 0 || len(state.PermissionRejectedGroups) != 0 {
		return nil
	}
	state.RankedAccountMetrics = basis.RankedAccountMetrics
	// Carry forward recent health exclusions only when reusing the snapshot.
	for accountID, groupIDs := range basis.FailedAccountGroups {
		for groupID := range groupIDs {
			service.MarkSmartRoutingAccountFailed(ctx, accountID, groupID)
		}
	}
	return groups
}

func rankNativeFallback(ranked []Group, profile *Profile, primary *service.Group, endpoint string) {
	changed := false
	for i := range ranked {
		if ranked[i].GroupID == primary.ID || !ranked[i].Eligible || !requiresIngressDispatch(primary, ranked[i].Platform, endpoint) {
			continue
		}
		ranked[i].Eligible = false
		ranked[i].Reason = "candidate is only selectable before native dispatch"
		changed = true
	}
	if changed {
		scoreAndSortGroups(ranked, profile, primary.Platform == service.PlatformOpenAI)
	}
}

func compositeRankState(group *service.Group, groupID int64, endpoint, model string, stream bool) *service.SmartRoutingRequestState {
	state := &service.SmartRoutingRequestState{
		MainGroupID: groupID, CurrentGroupID: groupID,
		EndpointType: endpoint, RequestedModel: model, Stream: stream, SmartRoutingActive: true,
	}
	if group != nil && group.Platform == service.PlatformOpenAI {
		// All admitted requests are ordinary HTTP text. Compaction and image
		// requests have different capability checks and stay in the native path.
		state.RequiredOpenAICapability = service.OpenAIEndpointCapabilityChatCompletions
	}
	return state
}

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
			if m.codexWebSocketNeedsHTTP(c) {
				c.Header("Cache-Control", "no-store")
				c.AbortWithStatusJSON(http.StatusUpgradeRequired, gin.H{
					"error": gin.H{"type": "invalid_request_error", "message": "Use HTTP Responses for smart routing with a cross-platform group"},
				})
				return
			}
			m.selectIngressGroup(c, admission, cfg.RunMode == config.RunModeSimple)
		}
		c.Next()
	}
}

func (m *Module) selectIngressGroup(c *gin.Context, subscriptions compositeSubscriptionService, simpleMode bool) {
	endpoint := compositeDispatchEndpoint(c)
	if endpoint == "" {
		return
	}
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key == nil || key.User == nil || key.GroupID == nil ||
		!ingressPrimaryAllowed(key.Group, endpoint) {
		return
	}
	ctx := c.Request.Context()
	if service.GroupOpenAITextRouteApplies(ctx, key.Group.ID) {
		return
	}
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
	if !hasIngressCandidate(profile, key.Group, endpoint) {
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
	var previousGroupID int64
	var previousAccountID int64
	if endpoint == service.CompositeRouteEndpointResponses {
		if service.HasCompactionTriggerInInput(body) || gjson.GetBytes(body, "compaction_trigger").Exists() || gjson.GetBytes(body, "conversation").Exists() {
			return
		}
		previous = strings.TrimSpace(gjson.GetBytes(body, "previous_response_id").String())
		if previous != "" {
			groupID, accountID, err := m.lookupRoutingResponse(ctx, key, previous, true)
			if err != nil || groupID == key.Group.ID || accountID <= 0 || m.openAI == nil {
				return
			}
			// A smart route record is not proof of ownership in the native pool.
			if nativeAccount, err := m.openAI.RoutingResponseAccount(ctx, groupID, previous, key.UserID, key.ID); err != nil || nativeAccount != accountID {
				return
			}
			previousGroupID = groupID
			previousAccountID = accountID
		}
	}

	stream := gjson.GetBytes(body, "stream").Bool()
	rankState := compositeRankState(key.Group, state.MainGroupID, endpoint, model, stream)
	rankState.ContinuityAccountID = previousAccountID
	ctx = service.WithSmartRoutingRequestPricingAt(ctx, service.SmartRoutingPricingAtFromContext(ctx))
	rankCtx := service.WithSmartRoutingState(ctx, rankState)
	thinkingType := ""
	if endpoint == service.CompositeRouteEndpointMessages {
		thinkingType = gjson.GetBytes(body, "thinking.type").String()
	}
	candidates := make(map[int64]*service.Group)
	rankedAt := time.Now()
	ranked, err := m.rankWithIngress(rankCtx, key, profile, model, nil, func(primary, group *service.Group) string {
		if previousGroupID > 0 && group.ID != previousGroupID {
			return "response continuation belongs to another group"
		}
		if !service.SmartRoutingPrimaryContractMatches(key.Group, primary, state.MainGroupID) || !primary.ModelAllowlist.Allows(model) {
			return "primary group contract changed"
		}
		if reason := m.ingressCandidateReason(rankCtx, primary, group, model, endpoint, thinkingType); reason != "" {
			return reason
		}
		candidates[group.ID] = group
		return ""
	})
	if err != nil || len(ranked) == 0 {
		return
	}
	var candidate *service.Group
	var chosen Group
	var subscription *service.UserSubscription
	if m.apiKeys != nil {
		for _, group := range ranked {
			if !group.Eligible || (previousGroupID > 0 && group.GroupID != previousGroupID) {
				continue
			}
			target := candidates[group.GroupID]
			if target == nil {
				break // The native path owns the highest ranked remaining group.
			}
			if allowed, err := m.apiKeys.CheckSmartRoutingGroupPermission(ctx, key.UserID, target); err != nil || !allowed {
				continue
			}
			sub, allowed := compositeDispatchSubscription(ctx, subscriptions, simpleMode, key.UserID, target)
			if allowed {
				candidate, chosen, subscription = target, group, sub
				break
			}
		}
	}
	if candidate == nil {
		if previous == "" {
			rankNativeFallback(ranked, profile, key.Group, endpoint)
			ctx = context.WithValue(ctx, initialRoutingRankKey{}, &initialRoutingRank{
				state: rankState, groups: ranked, claudeCodeClient: service.IsClaudeCodeClient(ctx), rankedAt: rankedAt,
			})
		}
		c.Request = c.Request.WithContext(ctx)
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

func hasIngressCandidate(profile *Profile, primary *service.Group, endpoint string) bool {
	for _, candidate := range profile.Groups {
		if candidate.Enabled && requiresIngressDispatch(primary, candidate.Platform, endpoint) {
			return true
		}
	}
	return false
}

func requiresIngressDispatch(primary *service.Group, platform, endpoint string) bool {
	return primary.Platform != platform || !smartRoutingPrimaryPlatformAllowed(primary, endpoint)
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

func ingressGroupCompatible(primary, candidate *service.Group) bool {
	return primary != nil && candidate != nil && ingressTextPlatform(primary.Platform) &&
		(candidate.Platform == service.PlatformComposite || ingressTextPlatform(candidate.Platform)) &&
		candidate.IsActive() && !primary.ClaudeCodeOnly && !candidate.ClaudeCodeOnly &&
		(primary.SubscriptionType == service.SubscriptionTypeStandard || primary.SubscriptionType == service.SubscriptionTypeSubscription) &&
		primary.SubscriptionType == candidate.SubscriptionType
}

func ingressTextPlatform(platform string) bool {
	return domain.IsConcretePlatform(platform) && platform != service.PlatformTypeSafe
}

func ingressPrimaryAllowed(primary *service.Group, endpoint string) bool {
	return primary != nil && ingressTextPlatform(primary.Platform) && !primary.ClaudeCodeOnly &&
		(endpoint != service.CompositeRouteEndpointMessages || primary.Platform != service.PlatformOpenAI || primary.AllowMessagesDispatch)
}

func (m *Module) ingressCandidateReason(ctx context.Context, primary, candidate *service.Group, model, endpoint, thinkingType string) string {
	if !service.IsGroupContextValid(candidate) || !ingressPrimaryAllowed(primary, endpoint) {
		return "native text dispatch unavailable"
	}
	if service.NormalizeMaxReasoningEffort(primary.MaxReasoningEffort) != "" || len(primary.ReasoningEffortMappings) > 0 {
		return "primary reasoning effort policy requires its native group"
	}
	if candidate.Platform == service.PlatformComposite {
		return m.compositeCandidateReason(ctx, primary, candidate, model, endpoint, thinkingType)
	}
	decision := service.CompositeRouteDecision{
		GroupID: candidate.ID, Matched: true, TargetPlatform: candidate.Platform,
		PublicModel: model, UpstreamModel: model, Endpoint: endpoint,
	}
	return m.textCandidateAccountReason(ctx, primary, candidate, decision, thinkingType)
}

func (m *Module) compositeCandidateReason(ctx context.Context, primary, candidate *service.Group, model, endpoint, thinkingType string) string {
	if m.composite == nil {
		return "native composite dispatch unavailable"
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
	return m.textCandidateAccountReason(ctx, primary, candidate, decision, thinkingType)
}

func (m *Module) textCandidateAccountReason(ctx context.Context, primary, candidate *service.Group, decision service.CompositeRouteDecision, thinkingType string) string {
	// Leave final account selection to the native scheduler.
	if m.accounts == nil {
		return "account availability unavailable"
	}
	accounts, err := m.accounts.ListSchedulableByGroupID(ctx, candidate.ID)
	if err != nil {
		return "account availability unavailable"
	}
	if candidate.Platform != service.PlatformComposite {
		unavailable := m.unavailableRoutingAccounts(ctx, accounts, decision.PublicModel)
		eligible := make([]service.Account, 0, len(accounts))
		for _, account := range accounts {
			if unavailable[account.ID] || candidate.RequireOAuthOnly && !account.IsOAuth() {
				continue
			}
			eligible = append(eligible, account)
		}
		accounts = eligible
	}
	var ownerAccountID int64
	if state := service.SmartRoutingStateFromContext(ctx); state != nil {
		ownerAccountID = state.ContinuityAccountID
	}
	if !m.gateway.CompositeTextRouteHasAccount(ctx, candidate, decision, accounts, ownerAccountID, thinkingType) {
		return "no schedulable accounts for the route model"
	}
	// A composite group's ordinary pricing check cannot see the provider
	// selected by its model route.
	if candidate.Platform == service.PlatformComposite && !candidate.LongContextPricingEnabled {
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
