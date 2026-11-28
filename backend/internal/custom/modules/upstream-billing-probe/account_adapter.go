package upstreambillingprobe

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// AccountAdapter is the temporary Overlay bridge to the existing account
// repository. Snapshot conversion stays here until Task 3 installs the generic
// atomic account snapshot extension.
type AccountAdapter struct{ repository service.AccountRepository }

func NewAccountAdapter(repository service.AccountRepository) *AccountAdapter {
	return &AccountAdapter{repository: repository}
}

func (a *AccountAdapter) GetByID(ctx context.Context, id int64) (*Account, error) {
	if a == nil || a.repository == nil {
		return nil, ErrUpstreamBillingProbeUnavailable
	}
	return a.repository.GetByID(ctx, id)
}

func (a *AccountAdapter) UpdateExtra(ctx context.Context, id int64, updates map[string]any) error {
	if a == nil || a.repository == nil {
		return ErrUpstreamBillingProbeUnavailable
	}
	return a.repository.UpdateExtra(ctx, id, updates)
}

func (a *AccountAdapter) FindByExtraField(ctx context.Context, key string, value any) ([]Account, error) {
	if a == nil || a.repository == nil {
		return nil, ErrUpstreamBillingProbeUnavailable
	}
	return a.repository.FindByExtraField(ctx, key, value)
}

func (a *AccountAdapter) ListDueUpstreamBillingProbeAccounts(ctx context.Context, now time.Time, limit int) ([]Account, error) {
	if lister, ok := a.repository.(interface {
		ListDueUpstreamBillingProbeAccounts(context.Context, time.Time, int) ([]service.Account, error)
	}); ok {
		return lister.ListDueUpstreamBillingProbeAccounts(ctx, now, limit)
	}
	return a.FindByExtraField(ctx, UpstreamBillingProbeEnabledExtraKey, true)
}

func (a *AccountAdapter) PersistSnapshot(ctx context.Context, account *Account, snapshot *UpstreamBillingProbeSnapshot, rate *float64) error {
	if writer, ok := a.repository.(interface {
		PersistSnapshot(context.Context, *Account, *UpstreamBillingProbeSnapshot, *float64) error
	}); ok {
		return writer.PersistSnapshot(ctx, account, snapshot, rate)
	}
	writer, ok := a.repository.(interface {
		UpdateUpstreamBillingProbeSnapshot(context.Context, *service.Account, *service.UpstreamBillingProbeSnapshot, *float64) error
	})
	if !ok {
		return ErrUpstreamBillingProbeUnavailable
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("encode upstream billing snapshot: %w", err)
	}
	var persistenceSnapshot service.UpstreamBillingProbeSnapshot
	if err := json.Unmarshal(encoded, &persistenceSnapshot); err != nil {
		return fmt.Errorf("decode upstream billing snapshot: %w", err)
	}
	return writer.UpdateUpstreamBillingProbeSnapshot(ctx, account, &persistenceSnapshot, rate)
}

type accountTestTransport struct{ service *service.AccountTestService }

func NewAccountTestTransport(s *service.AccountTestService) ProbeTransport {
	return accountTestTransport{service: s}
}
func (t accountTestTransport) ValidateBaseURL(raw string) (string, error) {
	return t.service.ValidateRemoteBaseURL(raw)
}
func (t accountTestTransport) DoWithTLS(req *http.Request, proxy string, id int64, concurrency int, profile *tlsfingerprint.Profile) (*http.Response, error) {
	return t.service.DispatchHTTPWithTLS(req, proxy, id, concurrency, profile)
}
func (t accountTestTransport) ResolveTLSProfile(account *Account) *tlsfingerprint.Profile {
	return t.service.ResolveAccountTLSProfile(account)
}

type settingsAdapter struct{ service *service.SettingService }

func NewSettingsAdapter(s *service.SettingService) *SettingsService {
	return NewSettingsService(settingsAdapter{service: s})
}
func (a settingsAdapter) Get(ctx context.Context) (string, error) {
	if a.service == nil {
		return "", service.ErrSettingNotFound
	}
	values, err := a.service.GetMultiple(ctx, []string{settingKey})
	if err != nil {
		return "", err
	}
	value, ok := values[settingKey]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return value, nil
}
func (a settingsAdapter) Set(ctx context.Context, value string) error {
	if a.service == nil {
		return fmt.Errorf("setting repository is unavailable")
	}
	return a.service.SetMultiple(ctx, map[string]string{settingKey: value})
}

type leaderLockAdapter struct {
	cache service.LeaderLockCache
	db    *sql.DB
}

func NewLeaderLockAdapter(cache service.LeaderLockCache, db *sql.DB) LeaderLock {
	return leaderLockAdapter{cache: cache, db: db}
}
func (a leaderLockAdapter) Acquire(ctx context.Context, key, owner string, ttl time.Duration) (func(), bool, error) {
	if a.cache != nil {
		acquired, err := a.cache.TryAcquireLeaderLock(ctx, key, owner, ttl)
		if err != nil {
			return nil, false, err
		}
		if !acquired {
			return nil, false, nil
		}
		return func() {
			releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = a.cache.ReleaseLeaderLock(releaseCtx, key, owner)
		}, true, nil
	}
	if a.db != nil {
		return service.AcquireDBAdvisoryLock(ctx, a.db, key)
	}
	return func() {}, true, nil
}
