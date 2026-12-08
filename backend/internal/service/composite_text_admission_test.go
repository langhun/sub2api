package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/stretchr/testify/require"
)

func TestCompositeTextAdmissionUsesNativeOpenAIChannelModel(t *testing.T) {
	const groupID int64 = 172
	group := &Group{ID: groupID, Platform: PlatformComposite}
	channel := Channel{
		ID: 1, Status: StatusActive, GroupIDs: []int64{groupID},
		ModelMapping: map[string]map[string]string{PlatformOpenAI: {"gpt-5": "gpt-5.2"}},
	}
	channels := &ChannelService{}
	channels.cache.Store(populateChannelCache([]Channel{channel}, map[int64]string{groupID: PlatformComposite}))
	gateway := &GatewayService{channelService: channels}
	decision := CompositeRouteDecision{Matched: true, GroupID: groupID, PublicModel: "alias", TargetPlatform: PlatformOpenAI, UpstreamModel: "gpt-5"}
	account := Account{
		ID: 5, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"model_mapping": map[string]any{"gpt-5.2": "gpt-5.2"}},
	}
	for _, endpoint := range []string{CompositeRouteEndpointChatCompletions, CompositeRouteEndpointResponses} {
		t.Run(endpoint, func(t *testing.T) {
			decision.Endpoint = endpoint
			require.True(t, gateway.CompositeTextRouteHasAccount(context.Background(), group, decision, []Account{account}, 0, ""))
		})
	}
}

func TestCompositeRoutingAndNativeBillingSharePricingAtPeakBoundary(t *testing.T) {
	group := &Group{SubscriptionType: SubscriptionTypeSubscription, PeakRateEnabled: true, PeakStart: "12:00", PeakEnd: "13:00", PeakRateMultiplier: 2}
	beforePeak := time.Date(2026, time.December, 8, 11, 59, 59, 0, timezone.Location())
	afterPeak := beforePeak.Add(time.Second)
	ctx := WithSmartRoutingRequestPricingAt(context.Background(), beforePeak)
	require.Equal(t, beforePeak, SmartRoutingPricingAtFromContext(ctx))
	require.Equal(t, 2.0, group.PeakMultiplierAt(afterPeak))

	genericCtx, genericAt := WithGatewayTokenRequestPricing(ctx)
	openAICtx, openAIAt := (&OpenAIGatewayService{}).WithOpenAIRequestPricingContext(ctx, nil)
	for _, billingAt := range []time.Time{genericAt, openAIAt, RequestPricingAtFromContext(genericCtx), RequestPricingAtFromContext(openAICtx)} {
		require.Equal(t, beforePeak, billingAt)
		require.Equal(t, 1.0, group.PeakMultiplierAt(billingAt))
	}
}
