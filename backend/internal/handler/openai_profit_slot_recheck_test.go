//go:build unit

package handler

// 槽位终检与生图跳门回归（handler 半程）：
//   - 槽位获取成功后的利润终检：越线账号释放槽位并要求调用方排除重选，
//     不写响应、不绑定粘连；
//   - openAIResponsesRequiredCapability 的请求能力映射覆盖生图与原生远程压缩。

import (
	"context"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type profitCountingConcurrencyCache struct {
	fakeConcurrencyCache
	accountReleases atomic.Int64
}

type waitPlanCooldownConcurrencyCache struct {
	fakeConcurrencyCache
	accountAttempts atomic.Int64
	accountReleases atomic.Int64
	onAcquire       func()
}

func (c *waitPlanCooldownConcurrencyCache) AcquireAccountSlot(_ context.Context, _ int64, _ int, _ string) (bool, error) {
	acquired := c.accountAttempts.Add(1) >= 3
	if acquired && c.onAcquire != nil {
		c.onAcquire()
	}
	return acquired, nil
}

func (c *waitPlanCooldownConcurrencyCache) ReleaseAccountSlot(context.Context, int64, string) error {
	c.accountReleases.Add(1)
	return nil
}

type waitPlanCooldownAccountRepo struct {
	service.AccountRepository
	account *service.Account
	err     error
	gets    atomic.Int64
}

func (r *waitPlanCooldownAccountRepo) GetByID(context.Context, int64) (*service.Account, error) {
	r.gets.Add(1)
	return r.account, r.err
}

func (c *profitCountingConcurrencyCache) ReleaseAccountSlot(context.Context, int64, string) error {
	c.accountReleases.Add(1)
	return nil
}

func profitSlotTestAccount(id int64, rate float64) *service.Account {
	now := time.Now()
	return &service.Account{
		ID:             id,
		Platform:       service.PlatformOpenAI,
		Type:           service.AccountTypeAPIKey,
		Status:         service.StatusActive,
		Schedulable:    true,
		Concurrency:    2,
		GroupIDs:       []int64{50, 51, 52},
		RateMultiplier: &rate,
		Extra: map[string]any{
			"upstream_billing_probe": map[string]any{
				"status":      service.UpstreamBillingProbeStatusOK,
				"received_at": now.Add(-time.Minute),
				"fresh_until": now.Add(30 * time.Minute),
				"data": map[string]any{
					"billing_scope":            "token",
					"resolved_rate_multiplier": rate,
					"peak_rate_enabled":        false,
				},
			},
		},
	}
}

func profitSlotTestContext(t *testing.T, gw *service.OpenAIGatewayService, groupID int64, suppress bool) context.Context {
	t.Helper()
	group := &service.Group{
		ID:                   groupID,
		Platform:             service.PlatformOpenAI,
		Status:               service.StatusActive,
		Hydrated:             true,
		RateMultiplier:       1.0,
		SubscriptionType:     service.SubscriptionTypeStandard,
		ProfitControlEnabled: true,
		ProfitMinMargin:      0.5,
	}
	base := context.WithValue(context.Background(), ctxkey.Group, group)
	if suppress {
		base = service.WithOpenAIProfitControlSuppressed(base)
	}
	ctx, pricingAt := gw.WithOpenAIRequestPricingContext(base, &groupID)
	require.False(t, pricingAt.IsZero())
	return ctx
}

func TestAcquireResponsesAccountSlotProfitRecheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &service.OpenAIGatewayService{}
	groupID := int64(50)

	newHandler := func(cache *profitCountingConcurrencyCache) *OpenAIGatewayHandler {
		return &OpenAIGatewayHandler{
			gatewayService:    gw,
			concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(cache), SSEPingFormatClaude, 0),
		}
	}
	newSelection := func(account *service.Account) *service.AccountSelectionResult {
		return &service.AccountSelectionResult{
			Account:  account,
			Acquired: false,
			WaitPlan: &service.AccountWaitPlan{AccountID: account.ID, MaxConcurrency: 2, Timeout: time.Second, MaxWaiting: 2},
		}
	}

	t.Run("veto releases slot and requests reschedule without writing response", func(t *testing.T) {
		cache := &profitCountingConcurrencyCache{}
		h := newHandler(cache)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/v1/responses", nil).WithContext(profitSlotTestContext(t, gw, groupID, false))
		streamStarted := false

		release, result := h.acquireResponsesAccountSlot(c, &groupID, "", newSelection(profitSlotTestAccount(1, 0.8)), false, &streamStarted, zap.NewNop())
		require.Equal(t, openAISlotAcquireProfitVetoed, result)
		require.Nil(t, release)
		require.Zero(t, w.Body.Len(), "利润终检否决不得写出任何响应")
		require.Equal(t, int64(1), cache.accountReleases.Load(), "否决后必须立即释放已获取的槽位")
	})

	t.Run("qualifying account acquires normally", func(t *testing.T) {
		cache := &profitCountingConcurrencyCache{}
		h := newHandler(cache)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/v1/responses", nil).WithContext(profitSlotTestContext(t, gw, groupID, false))
		streamStarted := false

		release, result := h.acquireResponsesAccountSlot(c, &groupID, "", newSelection(profitSlotTestAccount(2, 0.3)), false, &streamStarted, zap.NewNop())
		require.Equal(t, openAISlotAcquireOK, result)
		require.NotNil(t, release)
		release()
	})

	t.Run("image intent suppression keeps official behavior", func(t *testing.T) {
		cache := &profitCountingConcurrencyCache{}
		h := newHandler(cache)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/v1/responses", nil).WithContext(profitSlotTestContext(t, gw, groupID, true))
		streamStarted := false

		release, result := h.acquireResponsesAccountSlot(c, &groupID, "", newSelection(profitSlotTestAccount(3, 0.8)), false, &streamStarted, zap.NewNop())
		require.Equal(t, openAISlotAcquireOK, result, "生图意图跳门：过贵账号照常获取（图片边界不装门）")
		require.NotNil(t, release)
		release()
	})
}

func TestAcquireResponsesAccountSlotRechecksSchedulabilityAfterWait(t *testing.T) {
	gin.SetMode(gin.TestMode)
	account := profitSlotTestAccount(11, 0.3)
	freshAccount := profitSlotTestAccount(11, 0.3)
	cooldownUntil := time.Now().Add(time.Minute)
	repo := &waitPlanCooldownAccountRepo{account: freshAccount}
	gw := service.NewOpenAIGatewayService(
		repo,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	cache := &waitPlanCooldownConcurrencyCache{}
	cache.onAcquire = func() {
		repo.account.TempUnschedulableUntil = &cooldownUntil
	}
	h := &OpenAIGatewayHandler{
		gatewayService:    gw,
		concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(cache), SSEPingFormatClaude, 0),
	}
	groupID := int64(51)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil).
		WithContext(profitSlotTestContext(t, gw, groupID, true))
	streamStarted := false
	selection := &service.AccountSelectionResult{
		Account: account,
		WaitPlan: &service.AccountWaitPlan{
			AccountID: account.ID, MaxConcurrency: 2, Timeout: time.Second, MaxWaiting: 2,
		},
	}

	release, result := h.acquireResponsesAccountSlot(
		c, &groupID, "", selection, false, &streamStarted, zap.NewNop(),
	)
	require.NotEqual(t, openAISlotAcquireOK, result, "冷却账号不得在等待槽位后获准转发")
	require.Nil(t, release)
	require.Equal(t, int64(1), repo.gets.Load(), "等待结束后必须从账号仓库重新读取调度状态")
	require.Equal(t, int64(1), cache.accountReleases.Load(), "不可调度账号获取到的槽位必须释放")
	require.Zero(t, w.Body.Len(), "调度状态变化应交给调用方重选，而不是写响应")
}

func TestAcquireResponsesAccountSlotRechecksSchedulabilityForDirectSlot(t *testing.T) {
	gin.SetMode(gin.TestMode)
	account := profitSlotTestAccount(19, 0.3)
	cooldownUntil := time.Now().Add(time.Minute)
	fresh := *account
	fresh.TempUnschedulableUntil = &cooldownUntil
	repo := &waitPlanCooldownAccountRepo{account: &fresh}
	gw := service.NewOpenAIGatewayService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	cache := &profitCountingConcurrencyCache{}
	h := &OpenAIGatewayHandler{gatewayService: gw, concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(cache), SSEPingFormatClaude, 0)}
	groupID := int64(51)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil).WithContext(profitSlotTestContext(t, gw, groupID, true))
	streamStarted := false
	selection := &service.AccountSelectionResult{Account: account, Acquired: true, ReleaseFunc: func() { cache.accountReleases.Add(1) }}

	release, result := h.acquireResponsesAccountSlot(c, &groupID, "", selection, false, &streamStarted, zap.NewNop())
	require.Equal(t, openAISlotAcquireUnschedulable, result, "directly acquired slots must receive the same latest-account check")
	require.Nil(t, release)
	require.Equal(t, int64(1), repo.gets.Load())
	require.Equal(t, int64(1), cache.accountReleases.Load())
}

func TestAcquireResponsesAccountSlotUsesExplicitSchedulerModelForWaitRecheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	account := profitSlotTestAccount(12, 0.3)
	resetAt := time.Now().Add(time.Minute).UTC().Format(time.RFC3339)
	account.Extra = map[string]any{
		"model_rate_limits": map[string]any{
			"gpt-5": map[string]any{
				"rate_limit_reset_at": resetAt,
			},
		},
	}
	repo := &waitPlanCooldownAccountRepo{account: account}
	gw := service.NewOpenAIGatewayService(
		repo,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	cache := &waitPlanCooldownConcurrencyCache{}
	h := &OpenAIGatewayHandler{
		gatewayService:    gw,
		concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(cache), SSEPingFormatClaude, 0),
	}
	groupID := int64(52)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/v1/embeddings", nil).
		WithContext(profitSlotTestContext(t, gw, groupID, true))
	streamStarted := false
	selection := &service.AccountSelectionResult{
		Account: account,
		WaitPlan: &service.AccountWaitPlan{
			AccountID: account.ID, MaxConcurrency: 2, Timeout: time.Second, MaxWaiting: 2,
		},
	}

	release, result := h.acquireResponsesAccountSlot(
		c, &groupID, "", selection, false, &streamStarted, zap.NewNop(), "gpt-5",
	)
	require.Equal(t, openAISlotAcquireUnschedulable, result, "model cooldown must be rechecked using the endpoint scheduler model")
	require.Nil(t, release)
	require.Equal(t, int64(1), repo.gets.Load(), "wait completion must reload the latest account")
	require.Equal(t, int64(1), cache.accountReleases.Load(), "model-cooldown account slot must be released")
	require.Zero(t, w.Body.Len(), "model cooldown must be returned to the caller for reselection")
}

func TestOpenAIResponsesRequiredCapabilityForRequest(t *testing.T) {
	require.Equal(t, service.OpenAIEndpointCapabilityResponses, openAIResponsesRequiredCapability(true, service.PlatformOpenAI))
	require.Equal(t, service.OpenAIEndpointCapabilityChatCompletions, openAIResponsesRequiredCapability(false, service.PlatformOpenAI))
	require.Equal(t, service.OpenAIEndpointCapabilityChatCompletions, openAIResponsesRequiredCapability(true, service.PlatformGrok))
	require.Equal(t, service.OpenAIEndpointCapabilityResponses, openAIResponsesRequiredCapabilityForRequest(false, true, service.PlatformOpenAI))
	require.Equal(t, service.OpenAIEndpointCapabilityChatCompletions, openAIResponsesRequiredCapabilityForRequest(false, true, service.PlatformGrok))
}
