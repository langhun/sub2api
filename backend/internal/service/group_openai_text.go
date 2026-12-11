package service

import (
	"context"
	"sort"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
)

func canRouteGroupOpenAIText(model string) bool {
	id := strings.ToLower(strings.TrimSpace(model))
	switch {
	case id == "", strings.Contains(id, "*"),
		isOpenAIImageGenerationModel(id), strings.HasPrefix(id, "dall-e-"),
		strings.HasPrefix(id, "text-embedding-"), strings.HasPrefix(id, "text-moderation-"),
		strings.HasPrefix(id, "omni-moderation-"), strings.HasPrefix(id, "whisper-"),
		strings.HasPrefix(id, "tts-"), strings.Contains(id, "-audio-"),
		strings.Contains(id, "-realtime"), strings.Contains(id, "-transcribe"):
		return false
	default:
		return true
	}
}

// GroupOpenAITextModels supplements an ordinary group's OpenAI-compatible
// catalog with text models the same group can actually dispatch to OpenAI.
func (s *GatewayService) GroupOpenAITextModels(ctx context.Context, group *Group) []string {
	if s == nil || !s.compositeResolver.AllowsGroupOpenAIText(ctx, group) {
		return nil
	}
	accounts, err := s.listModelCatalogAccounts(ctx, &group.ID)
	if err != nil {
		return nil
	}
	var openAIAccounts []Account
	candidates := make(map[string]struct{})
	for i := range accounts {
		account := &accounts[i]
		if !account.IsOpenAI() || !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityChatCompletions) ||
			(group.RequirePrivacySet && !account.IsPrivacySet()) {
			continue
		}
		openAIAccounts = append(openAIAccounts, *account)
		if account.IsOpenAIPassthroughEnabled() && !account.IsOpenAIPassthroughModelFilterEnabled() {
			continue
		}
		for model := range account.GetModelMapping() {
			candidates[model] = struct{}{}
		}
	}
	if len(openAIAccounts) == 0 {
		return nil
	}
	for _, model := range openai.DefaultModelIDs() {
		candidates[model] = struct{}{}
	}

	// Use the same configured population as request dispatch for ownership.
	// A temporarily unavailable competing platform must not make a model
	// appear to have unique ownership.
	owners, err := s.accountRepo.ListModelAvailabilityCandidates(ctx, &group.ID, compositeOwnershipQueryPlatforms(), false)
	if err != nil {
		return nil
	}
	ctx = WithGroupOpenAITextRoute(ctx, group.ID)
	models := make([]string, 0, len(candidates))
	for model := range candidates {
		if !canRouteGroupOpenAIText(model) {
			continue
		}
		ownership := claimModelOwnership(owners, model)
		if !groupModelOwnedByOpenAI(ownership) {
			continue
		}
		for i := range openAIAccounts {
			account := &openAIAccounts[i]
			if CompositeAccountClaimStrength(account, model) != ownership.RequiredClaimStrength {
				continue
			}
			if s.canListGroupOpenAITextModel(ctx, &group.ID, account, model) {
				models = append(models, model)
				break
			}
		}
	}
	sort.Strings(models)
	return models
}

func (s *GatewayService) canListGroupOpenAITextModel(ctx context.Context, groupID *int64, account *Account, model string) bool {
	forwardModel := model
	mapping := s.ResolveChannelMapping(ctx, *groupID, model)
	if mapping.Mapped {
		forwardModel = mapping.MappedModel
	}
	upstreamModel := resolveOpenAIAccountUpstreamModelForRequest(account, forwardModel, false)
	if !canRouteGroupOpenAIText(upstreamModel) || !account.IsModelSupported(forwardModel) || isRetiredOpenAISubscriptionModel(account, upstreamModel) {
		return false
	}
	billingModel := billingModelForRestriction(mapping.BillingModelSource, model, forwardModel)
	if mapping.BillingModelSource == BillingModelSourceUpstream {
		billingModel = upstreamModel
	}
	return billingModel == "" || !s.IsModelRestricted(ctx, *groupID, billingModel)
}
