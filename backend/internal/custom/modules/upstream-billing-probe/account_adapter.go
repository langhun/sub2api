package upstreambillingprobe

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// AccountAdapter is the restricted Overlay port for probe reads and atomic
// result commits.
const (
	upstreamBillingProbeListDuePageSize   = 256
	upstreamBillingProbeListDueMaxPages   = 4
	upstreamBillingProbeListDueScanBudget = upstreamBillingProbeListDuePageSize * upstreamBillingProbeListDueMaxPages
)

type AccountAdapter struct {
	repository service.AccountRepository
	listDueMu  sync.Mutex
	afterID    int64
}

func NewAccountAdapter(repository service.AccountRepository) *AccountAdapter {
	return &AccountAdapter{repository: repository}
}

func (a *AccountAdapter) GetByID(ctx context.Context, id int64) (*Account, error) {
	if a == nil || a.repository == nil {
		return nil, ErrUpstreamBillingProbeUnavailable
	}
	return a.repository.GetByID(ctx, id)
}

func (a *AccountAdapter) setProbeEnabled(ctx context.Context, id int64, enabled bool) error {
	if a == nil || a.repository == nil {
		return ErrUpstreamBillingProbeUnavailable
	}
	updates := map[string]any{UpstreamBillingProbeEnabledExtraKey: enabled}
	if !enabled {
		updates[UpstreamBillingRateSyncEnabledExtraKey] = false
	}
	return a.repository.UpdateExtra(ctx, id, updates)
}

func (a *AccountAdapter) ListDue(ctx context.Context, now time.Time, limit int) ([]Account, error) {
	if a == nil || a.repository == nil {
		return nil, ErrUpstreamBillingProbeUnavailable
	}
	if limit <= 0 || limit > UpstreamBillingProbeMaxBatchSize {
		limit = UpstreamBillingProbeMaxBatchSize
	}
	pager, ok := a.repository.(service.AccountExtraFieldPager)
	if !ok {
		return nil, ErrUpstreamBillingProbeUnavailable
	}
	a.listDueMu.Lock()
	defer a.listDueMu.Unlock()

	startAfterID := a.afterID
	afterID := startAfterID
	wrapped := false
	scanned := 0
	lastScannedID := startAfterID
	due := make([]Account, 0, limit)
	for scanned < upstreamBillingProbeListDueScanBudget {
		pageSize := upstreamBillingProbeListDuePageSize
		if remaining := upstreamBillingProbeListDueScanBudget - scanned; remaining < pageSize {
			pageSize = remaining
		}
		page, err := pager.ListByExtraFieldPage(ctx, UpstreamBillingProbeEnabledExtraKey, true, afterID, pageSize)
		if err != nil {
			return nil, err
		}
		if page == nil {
			return nil, ErrUpstreamBillingProbeUnavailable
		}
		if len(page.Accounts) > pageSize {
			return nil, fmt.Errorf("account extra page exceeded requested limit")
		}
		pageEndedAtStart := false
		for i := range page.Accounts {
			account := page.Accounts[i]
			if wrapped && account.ID >= startAfterID {
				pageEndedAtStart = true
				break
			}
			if account.ID <= afterID {
				return nil, fmt.Errorf("account extra page returned a non-advancing account ID")
			}
			scanned++
			lastScannedID = account.ID
			if !IsUpstreamBillingProbeIdentity(account.Platform, account.Type) || !account.IsActive() ||
				!upstreamBillingProbeEnabled(&account) {
				continue
			}
			snapshot := decodeUpstreamBillingProbeSnapshot(account.Extra)
			if snapshot != nil && !snapshot.NextProbeAt.IsZero() && now.Before(snapshot.NextProbeAt) {
				continue
			}
			due = append(due, account)
			if len(due) > limit {
				sortDueProbeAccounts(due)
				due = due[:limit]
			}
		}
		if pageEndedAtStart || scanned >= upstreamBillingProbeListDueScanBudget {
			break
		}
		if len(page.Accounts) == 0 || page.NextAfterID <= afterID {
			if !page.HasMore && !wrapped && startAfterID > 0 {
				wrapped = true
				afterID = 0
				continue
			}
			if !page.HasMore {
				break
			}
			return nil, fmt.Errorf("account extra page cursor did not advance")
		}
		afterID = page.NextAfterID
		if !page.HasMore {
			if !wrapped && startAfterID > 0 {
				wrapped = true
				afterID = 0
				continue
			}
			break
		}
	}
	if lastScannedID > 0 {
		a.afterID = lastScannedID
	} else if wrapped {
		a.afterID = 0
	}
	sortDueProbeAccounts(due)
	return due, nil
}

func sortDueProbeAccounts(accounts []Account) {
	sort.SliceStable(accounts, func(i, j int) bool {
		left := decodeUpstreamBillingProbeSnapshot(accounts[i].Extra)
		right := decodeUpstreamBillingProbeSnapshot(accounts[j].Extra)
		leftUnset := left == nil || left.NextProbeAt.IsZero()
		rightUnset := right == nil || right.NextProbeAt.IsZero()
		if leftUnset && rightUnset {
			return accounts[i].ID < accounts[j].ID
		}
		if leftUnset {
			return true
		}
		if rightUnset {
			return false
		}
		if left.NextProbeAt.Equal(right.NextProbeAt) {
			return accounts[i].ID < accounts[j].ID
		}
		return left.NextProbeAt.Before(right.NextProbeAt)
	})
}

func (a *AccountAdapter) CommitProbeResult(ctx context.Context, account *Account, snapshot *UpstreamBillingProbeSnapshot, rate *float64, audit *service.AuditLog) error {
	if a == nil || a.repository == nil {
		return ErrUpstreamBillingProbeUnavailable
	}
	if writer, ok := a.repository.(interface {
		CommitProbeResult(context.Context, *Account, *UpstreamBillingProbeSnapshot, *float64, *service.AuditLog) error
	}); ok {
		return writer.CommitProbeResult(ctx, account, snapshot, rate, audit)
	}
	if writer, ok := a.repository.(interface {
		CommitAccountObservation(context.Context, *service.Account, *service.UpstreamBillingProbeSnapshot, *float64, *service.AuditLog) error
	}); ok {
		encoded, err := json.Marshal(snapshot)
		if err != nil {
			return fmt.Errorf("encode upstream billing snapshot: %w", err)
		}
		var persistenceSnapshot service.UpstreamBillingProbeSnapshot
		if err := json.Unmarshal(encoded, &persistenceSnapshot); err != nil {
			return fmt.Errorf("decode upstream billing snapshot: %w", err)
		}
		return writer.CommitAccountObservation(ctx, account, &persistenceSnapshot, rate, audit)
	}
	writer, ok := a.repository.(interface {
		UpdateUpstreamBillingProbeSnapshot(context.Context, *service.Account, *service.UpstreamBillingProbeSnapshot, *float64) error
	})
	if !ok || audit != nil {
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
	release, acquired := service.AcquireSingletonLeaderLock(ctx, a.cache, a.db, key, owner, ttl)
	return release, acquired, nil
}
