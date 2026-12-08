package service

import (
	"context"
	"slices"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

// CompositeTextRouteHasAccount checks the native text scheduler's account
// eligibility before committing to a composite group. The native scheduler
// still owns the final decision, including capacity and billing.
func (s *GatewayService) CompositeTextRouteHasAccount(ctx context.Context, group *Group, decision CompositeRouteDecision, accounts []Account, ownerAccountID int64, thinkingType string) bool {
	if group == nil || !decision.Matched || group.ID != decision.GroupID {
		return false
	}
	platform := decision.TargetPlatform
	openAIFamily := domain.UsesOpenAIGateway(platform)
	pool := isCompositePoolDecision(decision)
	if pool {
		if ownerAccountID > 0 {
			// Responses continuity narrows a native pool to the OpenAI family.
			decision.CandidatePlatforms = slices.DeleteFunc(slices.Clone(decision.CandidatePlatforms), func(platform string) bool {
				return !domain.UsesOpenAIGateway(platform)
			})
			if len(decision.CandidatePlatforms) == 0 {
				return false
			}
		}
		openAIFamily = !slices.ContainsFunc(decision.CandidatePlatforms, func(platform string) bool {
			return !domain.UsesOpenAIGateway(platform)
		})
	}
	if ownerAccountID > 0 && !openAIFamily {
		return false
	}
	model := decision.UpstreamModel
	if model == "" {
		model = decision.PublicModel
	}
	if model == "" {
		return false
	}
	// Composite dispatch uses the native account contract. In particular, it
	// does not apply the same-platform Overlay restriction on model mappings.
	ctx = WithCompositeRouteDecision(WithSmartRoutingState(ctx, nil), decision)
	messages := decision.Endpoint == CompositeRouteEndpointMessages
	if messages && openAIFamily && !group.AllowMessagesDispatch {
		if !pool && !messagesDispatchPlatformExempt(platform) ||
			slices.ContainsFunc(decision.CandidatePlatforms, func(platform string) bool { return !messagesDispatchPlatformExempt(platform) }) {
			return false
		}
	}
	if openAIFamily {
		if !pool {
			if messages {
				mapped := ""
				if !messagesDispatchPlatformExempt(platform) {
					mapped = strings.TrimSpace(group.ResolveMessagesDispatchModel(model))
				}
				if mapped != "" {
					model = mapped
				} else {
					model = s.compositeTextChannelModel(ctx, group.ID, model)
				}
				model = NormalizeOpenAICompatRequestedModel(model)
				ctx = WithOpenAIForwardModel(ctx, model, false)
			} else {
				var channels *ChannelService
				if s != nil {
					channels = s.channelService
				}
				var forwardModel string
				model, forwardModel = channels.compositeOpenAITextModels(ctx, &group.ID, model, NormalizeOpenAICompatRequestedModel(model))
				ctx = WithOpenAIForwardModel(ctx, forwardModel, false)
			}
		} else {
			model = NormalizeOpenAICompatRequestedModel(model)
		}
		if s != nil && s.settingService != nil {
			ctx = withOpenAIQuotaAutoPauseSettings(ctx, s.settingService.GetOpenAIQuotaAutoPauseSettings(ctx))
		}
	} else if messages {
		ctx = WithThinkingEnabled(ctx, gatewayRequestThinkingEnabled(model, thinkingType, domain.PlatformAnthropic), false)
	}
	if !openAIFamily && pool {
		ctx = s.withCompositePoolQuotaAutoPauseContext(ctx)
	}
	useMixed := platform == PlatformAnthropic || platform == PlatformGemini
	for i := range accounts {
		account := &accounts[i]
		if ownerAccountID > 0 && account.ID != ownerAccountID ||
			group.RequirePrivacySet && !account.IsPrivacySet() ||
			messages && pool && !group.AllowMessagesDispatch && account.Platform == PlatformOpenAI {
			continue
		}
		if openAIFamily {
			if isOpenAICompatibleAccountEligibleForRequestBeforeProfit(ctx, account, platform, model, false, OpenAIEndpointCapabilityChatCompletions) &&
				parentHealthyForShadow(account, s.gatewayParentAccountLookup(ctx)) {
				return true
			}
			continue
		}
		if s.gatewaySchedulingPlatformMatchesAccount(ctx, account, platform, useMixed) &&
			s.gatewaySchedulingModelSupported(ctx, account, model) &&
			s.isAccountSchedulableForModelSelection(ctx, account, model) {
			return true
		}
	}
	return false
}

// The text handlers resolve channel aliases using the exact routed body model.
// Keep the normalized capability lookup when there is no channel alias, while
// upstream model restrictions use the model the handler will actually forward.
func (s *ChannelService) compositeOpenAITextModels(ctx context.Context, groupID *int64, routedModel, normalizedModel string) (schedulingModel, forwardModel string) {
	if s != nil {
		mapping, _ := s.ResolveChannelMappingAndRestrict(ctx, groupID, routedModel)
		if mapped := strings.TrimSpace(mapping.MappedModel); mapping.Mapped && mapped != "" {
			return mapped, mapped
		}
	}
	return normalizedModel, routedModel
}

func (s *GatewayService) compositeTextChannelModel(ctx context.Context, groupID int64, model string) string {
	if s != nil {
		mapping, _ := s.ResolveChannelMappingAndRestrict(ctx, &groupID, model)
		if mapping.Mapped && strings.TrimSpace(mapping.MappedModel) != "" {
			return mapping.MappedModel
		}
	}
	return model
}

func messagesDispatchPlatformExempt(platform string) bool {
	return platform == PlatformGrok || IsMultiProtocolAPIKeyProvider(platform)
}
