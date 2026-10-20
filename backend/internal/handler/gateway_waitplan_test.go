package handler

import (
	"context"
	"errors"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type gatewayWaitPlanCache struct {
	service.ConcurrencyCache
	waitAllowed atomic.Bool
	increments  atomic.Int64
	decrements  atomic.Int64
	attempts    atomic.Int64
	releases    atomic.Int64
	onAcquire   func()
	waitErr     error
}

func (c *gatewayWaitPlanCache) IncrementAccountWaitCount(context.Context, int64, int) (bool, error) {
	c.increments.Add(1)
	return c.waitAllowed.Load(), c.waitErr
}

func (c *gatewayWaitPlanCache) DecrementAccountWaitCount(context.Context, int64) error {
	c.decrements.Add(1)
	return nil
}

func (c *gatewayWaitPlanCache) ReleaseAccountSlot(context.Context, int64, string) error {
	c.releases.Add(1)
	return nil
}

func (c *gatewayWaitPlanCache) AcquireAccountSlot(context.Context, int64, int, string) (bool, error) {
	if c.attempts.Add(1) < 2 {
		return false, nil
	}
	if c.onAcquire != nil {
		c.onAcquire()
	}
	return true, nil
}

type gatewayWaitPlanRepo struct {
	service.AccountRepository
	account *service.Account
}

func (r *gatewayWaitPlanRepo) GetByID(context.Context, int64) (*service.Account, error) {
	copy := *r.account
	return &copy, nil
}

func newGatewayWaitPlanTestHandler(repo service.AccountRepository, cache *gatewayWaitPlanCache) *GatewayHandler {
	concurrency := service.NewConcurrencyService(cache)
	return &GatewayHandler{
		gatewayService: service.NewGatewayService(
			repo,
			nil, nil, nil, nil, nil, nil, nil, nil, nil,
			concurrency,
			nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		),
		concurrencyHelper: NewConcurrencyHelper(concurrency, SSEPingFormatNone, time.Millisecond),
	}
}

func TestGatewayWaitPlanRejectsFullQueue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := &gatewayWaitPlanCache{}
	cache.waitAllowed.Store(false)
	account := &service.Account{ID: 45, Platform: service.PlatformAnthropic, Status: service.StatusActive, Schedulable: true}
	h := newGatewayWaitPlanTestHandler(&gatewayWaitPlanRepo{account: account}, cache)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	selection := &service.AccountSelectionResult{Account: account, WaitPlan: &service.AccountWaitPlan{AccountID: account.ID, MaxConcurrency: 1, MaxWaiting: 2, Timeout: time.Second}}

	_, _, _, err := h.acquireGatewayAccountSlotWithWait(c, selection, false, new(bool), "model")

	var full *WaitQueueFullError
	require.ErrorAs(t, err, &full)
	require.Equal(t, "account", full.SlotType)
	require.Equal(t, int64(1), cache.increments.Load())
	require.Zero(t, cache.decrements.Load(), "a rejected queue entry must not decrement an unregistered waiter")
}

func TestGatewayWaitPlanDoesNotWaitWhenQueueCounterFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := &gatewayWaitPlanCache{waitErr: errors.New("queue store unavailable")}
	cache.waitAllowed.Store(true)
	account := &service.Account{ID: 47, Platform: service.PlatformAnthropic, Status: service.StatusActive, Schedulable: true}
	h := newGatewayWaitPlanTestHandler(&gatewayWaitPlanRepo{account: account}, cache)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	selection := &service.AccountSelectionResult{Account: account, WaitPlan: &service.AccountWaitPlan{AccountID: account.ID, MaxConcurrency: 1, MaxWaiting: 2, Timeout: time.Second}}

	_, _, _, err := h.acquireGatewayAccountSlotWithWait(c, selection, false, new(bool), "model")

	require.EqualError(t, err, "queue store unavailable")
	require.Equal(t, int64(1), cache.increments.Load())
	require.Zero(t, cache.attempts.Load(), "slot acquisition must not start without a successful queue reservation")
	require.Zero(t, cache.decrements.Load(), "a failed queue reservation must not decrement")
}

func TestGatewayWaitPlanRechecksSchedulabilityAfterWait(t *testing.T) {
	gin.SetMode(gin.TestMode)
	account := &service.Account{ID: 46, Platform: service.PlatformAnthropic, Status: service.StatusActive, Schedulable: true}
	repo := &gatewayWaitPlanRepo{account: account}
	cache := &gatewayWaitPlanCache{}
	cache.waitAllowed.Store(true)
	cache.onAcquire = func() {
		until := time.Now().Add(time.Minute)
		repo.account.TempUnschedulableUntil = &until
	}
	h := newGatewayWaitPlanTestHandler(repo, cache)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/responses", nil)
	selection := &service.AccountSelectionResult{Account: account, WaitPlan: &service.AccountWaitPlan{AccountID: account.ID, MaxConcurrency: 1, MaxWaiting: 2, Timeout: time.Second}}

	release, latest, schedulable, err := h.acquireGatewayAccountSlotWithWait(c, selection, false, new(bool), "model")

	require.NoError(t, err)
	require.False(t, schedulable, "cooldown introduced while waiting must veto admission")
	require.NotNil(t, latest)
	require.Nil(t, release, "the helper owns the failed admission release")
	require.Equal(t, int64(1), cache.increments.Load())
	require.Equal(t, int64(1), cache.decrements.Load(), "wait count must be decremented after wait completion")
	require.Equal(t, int64(1), cache.releases.Load(), "a rejected admission must release the slot exactly once")
}
