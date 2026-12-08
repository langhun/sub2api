package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCompositeTextAdmissionUsesNativeOpenAIChannelModel(t *testing.T) {
	const groupID int64 = 172
	group := &Group{ID: groupID, Platform: PlatformComposite}
	channel := Channel{
		ID: 1, Status: StatusActive, GroupIDs: []int64{groupID},
		ModelMapping: map[string]map[string]string{PlatformOpenAI: {
			"gpt-5": "gpt-5.2", "gpt-5.4-high": "gpt-5.2", "gpt-5.4": "gpt-5.3",
		}},
	}
	channels := &ChannelService{}
	channels.cache.Store(populateChannelCache([]Channel{channel}, map[int64]string{groupID: PlatformComposite}))
	gateway := &GatewayService{channelService: channels}
	decision := CompositeRouteDecision{Matched: true, GroupID: groupID, PublicModel: "alias", TargetPlatform: PlatformOpenAI, UpstreamModel: "gpt-5"}
	account := Account{
		ID: 5, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"model_mapping": map[string]any{"gpt-5.2": "gpt-5.2"}},
	}
	baseModelAccount := account
	baseModelAccount.ID = 6
	baseModelAccount.Credentials = map[string]any{"model_mapping": map[string]any{"gpt-5.3": "gpt-5.3"}}
	for _, endpoint := range []string{CompositeRouteEndpointChatCompletions, CompositeRouteEndpointResponses} {
		t.Run(endpoint, func(t *testing.T) {
			decision := decision
			decision.Endpoint = endpoint
			require.True(t, gateway.CompositeTextRouteHasAccount(context.Background(), group, decision, []Account{account}, 0, ""))

			decision.UpstreamModel = "gpt-5.4-high"
			require.True(t, gateway.CompositeTextRouteHasAccount(context.Background(), group, decision, []Account{account}, 0, ""),
				"native scheduling looks up the exact routed model in the channel")
			require.False(t, gateway.CompositeTextRouteHasAccount(context.Background(), group, decision, []Account{baseModelAccount}, 0, ""),
				"a base model mapping cannot make an account eligible for the exact route")
		})
	}
}

func TestCompositeTextSchedulerUsesForwardedChannelModel(t *testing.T) {
	resetOpenAIAdvancedSchedulerSettingCacheForTest()

	const compositeID, ordinaryID int64 = 172, 173
	const baseModel, routedModel, exactMapped, baseMapped = "gpt-5.4", "gpt-5.4-high", "gpt-5.2", "gpt-5.3"
	channels := &ChannelService{}
	channels.cache.Store(populateChannelCache([]Channel{{
		ID: 1, Status: StatusActive, GroupIDs: []int64{compositeID, ordinaryID},
		ModelMapping: map[string]map[string]string{PlatformOpenAI: {routedModel: exactMapped, baseModel: baseMapped}},
	}}, map[int64]string{compositeID: PlatformComposite, ordinaryID: PlatformOpenAI}))

	var accounts []Account
	for i, model := range []string{exactMapped, baseMapped, baseModel} {
		account := structuredInputRetryTestAccount()
		account.ID = int64(i + 1)
		account.Status, account.Schedulable = StatusActive, true
		account.Credentials["model_mapping"] = map[string]any{model: model}
		accounts = append(accounts, *account)
	}

	for _, tc := range []struct {
		name      string
		group     Group
		endpoint  string
		model     string
		accountID int64
		outbound  string
	}{
		{"composite chat", Group{ID: compositeID, Platform: PlatformComposite}, CompositeRouteEndpointChatCompletions, routedModel, 1, exactMapped},
		{"composite responses", Group{ID: compositeID, Platform: PlatformComposite}, CompositeRouteEndpointResponses, routedModel, 1, exactMapped},
		{"composite without exact mapping", Group{ID: compositeID, Platform: PlatformComposite}, CompositeRouteEndpointChatCompletions, "gpt-5.4-low", 3, ""},
		{"ordinary group", Group{ID: ordinaryID, Platform: PlatformOpenAI}, CompositeRouteEndpointChatCompletions, routedModel, 2, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := WithAPIKeyContext(context.Background(), &APIKey{GroupID: &tc.group.ID, Group: &tc.group})
			if tc.group.Platform == PlatformComposite {
				ctx = WithCompositeRouteDecision(ctx, CompositeRouteDecision{
					Matched: true, GroupID: tc.group.ID, Source: CompositeRouteSourceExplicit,
					TargetPlatform: PlatformOpenAI, PublicModel: "alias", UpstreamModel: tc.model, Endpoint: tc.endpoint,
				})
			}
			svc := &OpenAIGatewayService{
				accountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
				cache:              &schedulerTestGatewayCache{},
				cfg:                structuredInputRetryTestConfig(),
				concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{}),
				channelService:     channels,
			}
			selection, _, err := svc.SelectAccountWithSchedulerForCapability(
				WithOpenAIPublicSchedulingModel(ctx), &tc.group.ID, "", "", tc.model, nil,
				OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityChatCompletions, false, false, true,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			if selection.ReleaseFunc != nil {
				defer selection.ReleaseFunc()
			}
			require.NotNil(t, selection.Account)
			require.Equal(t, tc.accountID, selection.Account.ID)
			if tc.outbound == "" {
				return
			}

			path, payload := "/v1/chat/completions", `{"model":"alias","messages":[{"role":"user","content":"hello"}]}`
			if tc.endpoint == CompositeRouteEndpointResponses {
				path, payload = "/v1/responses", `{"model":"alias","input":"hello"}`
			}
			body := RewriteCompositeRequestModel([]byte(payload), "model", tc.model)
			// The HTTP handler maps the routed body model before forwarding.
			mapping, _ := svc.ResolveChannelMappingAndRestrict(ctx, &tc.group.ID, gjson.GetBytes(body, "model").String())
			require.True(t, mapping.Mapped)
			body = ReplaceModelInBody(body, mapping.MappedModel)
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body: io.NopCloser(strings.NewReader(
					`data: {"type":"response.completed","response":{"id":"resp_route","model":"gpt-5.2","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}]}}` + "\n\n",
				)),
			}}
			svc.httpUpstream = upstream
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, path, nil).WithContext(ctx)
			if tc.endpoint == CompositeRouteEndpointChatCompletions {
				_, err = svc.ForwardAsChatCompletions(ctx, c, selection.Account, body, "", "")
			} else {
				_, err = svc.Forward(ctx, c, selection.Account, body)
			}
			require.NoError(t, err)
			require.Len(t, upstream.bodies, 1)
			require.Equal(t, tc.outbound, gjson.GetBytes(upstream.lastBody, "model").String())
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
