//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/internal/testutil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type grokVoiceUnschedulableRepo struct {
	service.AccountRepository
	mu       sync.Mutex
	accounts []service.Account
}

func (r *grokVoiceUnschedulableRepo) GetByID(_ context.Context, id int64) (*service.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			account := r.accounts[i]
			return &account, nil
		}
	}
	return nil, service.ErrNoAvailableAccounts
}

func (r *grokVoiceUnschedulableRepo) ListSchedulableByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	accounts := make([]service.Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		if account.Platform == platform {
			accounts = append(accounts, account)
		}
	}
	return accounts, nil
}

func (r *grokVoiceUnschedulableRepo) coolDownAccount(id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	until := time.Now().Add(time.Minute)
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			r.accounts[i].TempUnschedulableUntil = &until
			return
		}
	}
}

type grokVoiceUnschedulableCache struct {
	testutil.StubConcurrencyCache
	repo     *grokVoiceUnschedulableRepo
	mu       sync.Mutex
	attempts map[int64]int
	releases int
}

func (c *grokVoiceUnschedulableCache) AcquireAccountSlot(_ context.Context, accountID int64, _ int, _ string) (bool, error) {
	c.mu.Lock()
	c.attempts[accountID]++
	attempt := c.attempts[accountID]
	c.mu.Unlock()
	if attempt < 3 {
		return false, nil
	}
	c.repo.coolDownAccount(accountID)
	return true, nil
}

func (c *grokVoiceUnschedulableCache) ReleaseAccountSlot(context.Context, int64, string) error {
	c.mu.Lock()
	c.releases++
	c.mu.Unlock()
	return nil
}

func TestGrokVoiceUnschedulableCandidatesExhaustWithResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const groupID = int64(240)
	accounts := make([]service.Account, 4)
	for i := range accounts {
		accounts[i] = service.Account{
			ID:          int64(i + 1),
			Platform:    service.PlatformGrok,
			Type:        service.AccountTypeAPIKey,
			Status:      service.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"api_key": "test-key"},
		}
	}
	repo := &grokVoiceUnschedulableRepo{accounts: accounts}
	slots := &grokVoiceUnschedulableCache{repo: repo, attempts: make(map[int64]int)}
	concurrency := service.NewConcurrencyService(slots)
	cfg := &config.Config{RunMode: config.RunModeSimple}
	gateway := service.NewOpenAIGatewayService(
		repo, nil, nil, nil, nil, nil, nil, cfg, nil, concurrency, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	h := NewOpenAIGatewayHandler(
		gateway,
		concurrency,
		billing,
		service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg),
		nil, nil, nil, nil, cfg,
	)

	body := `{"input":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/audio/speech", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	groupIDValue := groupID
	c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
		ID:      20,
		UserID:  10,
		GroupID: &groupIDValue,
		Group:   &service.Group{ID: groupID, Platform: service.PlatformGrok},
		User:    &service.User{ID: 10},
	})

	h.GrokVoice(c, "tts")

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code, "exhausting cooled-down candidates must not return an empty success")
	require.NotEmpty(t, recorder.Body.String())
	require.Equal(t, int64(4), int64(slots.releases), "every acquired slot must be released before exhaustion")
}
