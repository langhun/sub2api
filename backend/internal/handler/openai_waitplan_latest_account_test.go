//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type waitPlanLatestAccountRepo struct {
	service.AccountRepository
	mu       sync.Mutex
	accounts []service.Account
}

func (r *waitPlanLatestAccountRepo) GetByID(_ context.Context, id int64) (*service.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			account := r.accounts[i]
			account.Credentials = cloneCredentialMap(account.Credentials)
			return &account, nil
		}
	}
	return nil, service.ErrNoAvailableAccounts
}

func (r *waitPlanLatestAccountRepo) ListSchedulableByGroupIDAndPlatform(_ context.Context, _ int64, platform string) ([]service.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.schedulableAccounts(platform), nil
}

func (r *waitPlanLatestAccountRepo) ListSchedulableByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.schedulableAccounts(platform), nil
}

func (r *waitPlanLatestAccountRepo) ListSchedulableUngroupedByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	return r.ListSchedulableByPlatform(context.Background(), platform)
}

func (r *waitPlanLatestAccountRepo) schedulableAccounts(platform string) []service.Account {
	accounts := make([]service.Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		if account.Platform == platform && account.IsSchedulable() {
			copy := account
			copy.Credentials = cloneCredentialMap(account.Credentials)
			accounts = append(accounts, copy)
		}
	}
	return accounts
}

func (r *waitPlanLatestAccountRepo) mutateAccount(id int64, mutate func(*service.Account)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			mutate(&r.accounts[i])
			return
		}
	}
}

type waitPlanLatestAccountCache struct {
	fakeConcurrencyCache
	accountOneAttempts atomic.Int64
	onAccountOneReady  func()
}

func (c *waitPlanLatestAccountCache) AcquireAccountSlot(_ context.Context, accountID int64, _ int, _ string) (bool, error) {
	if accountID != 1 {
		return true, nil
	}
	if c.accountOneAttempts.Add(1) < 4 {
		return false, nil
	}
	if c.onAccountOneReady != nil {
		c.onAccountOneReady()
	}
	return true, nil
}

type waitPlanLatestAccountUpstream struct {
	service.HTTPUpstream
	mu             sync.Mutex
	accountIDs     []int64
	authorizations []string
}

func (u *waitPlanLatestAccountUpstream) Do(req *http.Request, _ string, accountID int64, _ int) (*http.Response, error) {
	u.mu.Lock()
	u.accountIDs = append(u.accountIDs, accountID)
	u.authorizations = append(u.authorizations, req.Header.Get("Authorization"))
	u.mu.Unlock()
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body: io.NopCloser(strings.NewReader(
			"data: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_waitplan\",\"status\":\"completed\",\"model\":\"gpt-4o\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"ok\"}]}],\"usage\":{\"input_tokens\":1,\"output_tokens\":1,\"total_tokens\":2}}}\n\n",
		)),
	}, nil
}

func (u *waitPlanLatestAccountUpstream) calls() ([]int64, []string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]int64(nil), u.accountIDs...), append([]string(nil), u.authorizations...)
}

func newWaitPlanLatestAccountHandler(t *testing.T, mutateOnAcquire func(*waitPlanLatestAccountRepo)) (*OpenAIGatewayHandler, *waitPlanLatestAccountUpstream, *waitPlanLatestAccountRepo, *waitPlanLatestAccountCache) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	groupID := int64(8123)
	repo := &waitPlanLatestAccountRepo{accounts: []service.Account{
		{
			ID: 1, Name: "wait-account", Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
			Status: service.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
			GroupIDs: []int64{groupID}, Credentials: map[string]any{"access_token": "old-token"},
		},
		{
			ID: 2, Name: "healthy-account", Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
			Status: service.StatusActive, Schedulable: false, Concurrency: 0, Priority: 1,
			GroupIDs: []int64{groupID}, Credentials: map[string]any{"access_token": "healthy-token"},
		},
	}}
	upstream := &waitPlanLatestAccountUpstream{}
	cfg := &config.Config{RunMode: config.RunModeSimple}
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	cache := &waitPlanLatestAccountCache{}
	concurrency := service.NewConcurrencyService(cache)
	gateway := service.NewOpenAIGatewayService(
		repo, nil, nil, nil, nil, nil, nil, cfg, nil, concurrency, nil, nil, nil,
		upstream, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	cache.onAccountOneReady = func() {
		if mutateOnAcquire != nil {
			mutateOnAcquire(repo)
		}
	}
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	handler := NewOpenAIGatewayHandler(
		gateway, concurrency, billing,
		service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg),
		nil, nil, nil, nil, cfg,
	)
	handler.maxAccountSwitches = 5
	return handler, upstream, repo, cache
}

func newWaitPlanChatContext(t *testing.T) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	groupID := int64(8123)
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
		strings.NewReader(`{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}]}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = request
	c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
		ID: 88, GroupID: &groupID,
		Group: &service.Group{ID: groupID, Platform: service.PlatformOpenAI},
		User:  &service.User{ID: 99},
	})
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 99, Concurrency: 0})
	return c, recorder
}

func TestChatCompletionsUnschedulableWaitAccountReselectsHealthyAccount(t *testing.T) {
	handler, upstream, repo, cache := newWaitPlanLatestAccountHandler(t, func(repo *waitPlanLatestAccountRepo) {
		repo.mutateAccount(1, func(account *service.Account) {
			until := time.Now().Add(time.Minute)
			account.TempUnschedulableUntil = &until
		})
		repo.mutateAccount(2, func(account *service.Account) {
			account.Schedulable = true
		})
	})
	c, recorder := newWaitPlanChatContext(t)

	handler.ChatCompletions(c)

	require.GreaterOrEqual(t, cache.accountOneAttempts.Load(), int64(4), "selection, quick acquire, and wait acquire must hit the same concurrency cache")
	accountIDs, _ := upstream.calls()
	require.Equal(t, []int64{2}, accountIDs, "the cooled account must be excluded and the next account forwarded")
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "ok", gjson.GetBytes(recorder.Body.Bytes(), "choices.0.message.content").String())
	latest, err := repo.GetByID(context.Background(), 1)
	require.NoError(t, err)
	require.False(t, latest.IsSchedulable())
}

func TestChatCompletionsUsesLatestAccountSnapshotAfterWait(t *testing.T) {
	handler, upstream, repo, cache := newWaitPlanLatestAccountHandler(t, func(repo *waitPlanLatestAccountRepo) {
		repo.mutateAccount(1, func(account *service.Account) {
			account.Credentials["access_token"] = "fresh-token"
		})
	})
	c, recorder := newWaitPlanChatContext(t)

	handler.ChatCompletions(c)

	require.GreaterOrEqual(t, cache.accountOneAttempts.Load(), int64(4), "selection, quick acquire, and wait acquire must hit the same concurrency cache")
	accountIDs, authorizations := upstream.calls()
	require.Equal(t, []int64{1}, accountIDs)
	require.Equal(t, []string{"Bearer fresh-token"}, authorizations,
		"forwarding must use the refreshed credentials loaded after the slot wait")
	require.Equal(t, http.StatusOK, recorder.Code)
	latest, err := repo.GetByID(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, "fresh-token", latest.Credentials["access_token"])
}
