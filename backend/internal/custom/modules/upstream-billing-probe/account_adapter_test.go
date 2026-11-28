package upstreambillingprobe

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

var _ interface {
	GetByID(context.Context, int64) (*Account, error)
	ListDue(context.Context, time.Time, int) ([]Account, error)
	CommitProbeResult(context.Context, *Account, *UpstreamBillingProbeSnapshot, *float64, *service.AuditLog) error
} = (*AccountAdapter)(nil)

type accountAdapterRepositoryStub struct {
	service.AccountRepository
	t         *testing.T
	pages     map[int64]*service.AccountExtraFieldPage
	pageSize  int
	extraKey  string
	extraVal  any
	expected  *service.Account
	snapshot  *service.UpstreamBillingProbeSnapshot
	rate      *float64
	pageCalls []int64
}

func (r *accountAdapterRepositoryStub) GetByID(context.Context, int64) (*service.Account, error) {
	return &service.Account{ID: 41}, nil
}

func (r *accountAdapterRepositoryStub) ListByExtraFieldPage(
	_ context.Context,
	key string,
	value any,
	afterID int64,
	limit int,
) (*service.AccountExtraFieldPage, error) {
	r.pageCalls = append(r.pageCalls, afterID)
	require.Equal(r.t, r.extraKey, key)
	require.Equal(r.t, r.extraVal, value)
	require.Equal(r.t, r.pageSize, limit)
	return r.pages[afterID], nil
}

type rotatingAccountAdapterRepositoryStub struct {
	service.AccountRepository
	t        *testing.T
	total    int64
	pageSize int
	mu       sync.Mutex
	calls    []int64
}

type hydrationAccountAdapterRepositoryStub struct {
	service.AccountRepository
	t        *testing.T
	mu       sync.Mutex
	calls    []int64
	hydrate  func(afterID int64) []service.Account
	pageSize int
}

func (r *hydrationAccountAdapterRepositoryStub) ListByExtraFieldPage(
	_ context.Context,
	key string,
	value any,
	afterID int64,
	limit int,
) (*service.AccountExtraFieldPage, error) {
	require.Equal(r.t, UpstreamBillingProbeEnabledExtraKey, key)
	require.Equal(r.t, true, value)
	require.LessOrEqual(r.t, limit, r.pageSize)
	require.Positive(r.t, limit)
	r.mu.Lock()
	r.calls = append(r.calls, afterID)
	r.mu.Unlock()
	return &service.AccountExtraFieldPage{
		Accounts:    r.hydrate(afterID),
		NextAfterID: afterID + int64(limit),
		HasMore:     true,
	}, nil
}

func (r *hydrationAccountAdapterRepositoryStub) snapshotCalls() []int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]int64(nil), r.calls...)
}

func probeAccountAt(id int64) service.Account {
	return service.Account{
		ID: id, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Status: service.StatusActive,
		Extra:  map[string]any{UpstreamBillingProbeEnabledExtraKey: true},
	}
}

func TestAccountAdapterListDueContinuesAfterEmptyHydratedPage(t *testing.T) {
	repository := &hydrationAccountAdapterRepositoryStub{
		t:        t,
		pageSize: upstreamBillingProbeListDuePageSize,
		hydrate: func(afterID int64) []service.Account {
			if afterID == 256 {
				return []service.Account{probeAccountAt(257)}
			}
			return nil
		},
	}
	adapter := NewAccountAdapter(repository)

	due, err := adapter.ListDue(context.Background(), time.Now(), UpstreamBillingProbeMaxBatchSize)
	require.NoError(t, err)
	require.Equal(t, []int64{257}, accountIDs(due))
	require.Equal(t, []int64{0, 256, 512, 768}, repository.snapshotCalls())

	_, err = adapter.ListDue(context.Background(), time.Now(), UpstreamBillingProbeMaxBatchSize)
	require.NoError(t, err)
	calls := repository.snapshotCalls()
	require.Len(t, calls, 8)
	require.Equal(t, int64(1024), calls[4], "the next call must continue from the raw-page cursor, including empty hydration pages")
}

func TestAccountAdapterListDueBoundsSparseHydrationByRawPageRequests(t *testing.T) {
	repository := &hydrationAccountAdapterRepositoryStub{
		t:        t,
		pageSize: upstreamBillingProbeListDuePageSize,
		hydrate: func(afterID int64) []service.Account {
			return []service.Account{probeAccountAt(afterID + 1)}
		},
	}
	adapter := NewAccountAdapter(repository)

	due, err := adapter.ListDue(context.Background(), time.Now(), 1)
	require.NoError(t, err)
	require.Len(t, due, 1)
	require.Equal(t, []int64{0, 256, 512, 768}, repository.snapshotCalls())

	_, err = adapter.ListDue(context.Background(), time.Now(), 1)
	require.NoError(t, err)
	calls := repository.snapshotCalls()
	require.Len(t, calls, 8, "hydrated rows must not expand the raw-row scan budget")
	require.Equal(t, int64(1024), calls[4], "cursor must advance by raw repository pages, not the last hydrated account ID")
}

func (r *rotatingAccountAdapterRepositoryStub) ListByExtraFieldPage(
	_ context.Context,
	key string,
	value any,
	afterID int64,
	limit int,
) (*service.AccountExtraFieldPage, error) {
	require.Equal(r.t, UpstreamBillingProbeEnabledExtraKey, key)
	require.Equal(r.t, true, value)
	require.Equal(r.t, r.pageSize, limit)
	r.mu.Lock()
	r.calls = append(r.calls, afterID)
	r.mu.Unlock()

	page := &service.AccountExtraFieldPage{}
	end := afterID + int64(limit)
	if end > r.total {
		end = r.total
	}
	for id := afterID + 1; id <= end; id++ {
		page.Accounts = append(page.Accounts, service.Account{
			ID: id, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Extra: map[string]any{UpstreamBillingProbeEnabledExtraKey: true},
		})
	}
	page.NextAfterID = end
	page.HasMore = end < r.total
	return page, nil
}

func accountIDs(accounts []Account) []int64 {
	ids := make([]int64, len(accounts))
	for i := range accounts {
		ids[i] = accounts[i].ID
	}
	return ids
}

func TestAccountAdapterListDueBoundsScanAndRotatesFairly(t *testing.T) {
	total := int64(upstreamBillingProbeListDueScanBudget*3 + 17)
	repository := &rotatingAccountAdapterRepositoryStub{t: t, total: total, pageSize: upstreamBillingProbeListDuePageSize}
	adapter := NewAccountAdapter(repository)

	for cycle := 0; cycle < 2; cycle++ {
		due, err := adapter.ListDue(context.Background(), time.Now(), UpstreamBillingProbeMaxBatchSize)
		require.NoError(t, err)
		require.Len(t, due, UpstreamBillingProbeMaxBatchSize)
		require.Equal(t, int64(cycle*upstreamBillingProbeListDueScanBudget+1), due[0].ID)
		repository.mu.Lock()
		calls := append([]int64(nil), repository.calls...)
		repository.mu.Unlock()
		require.Len(t, calls, (cycle+1)*(upstreamBillingProbeListDueScanBudget/upstreamBillingProbeListDuePageSize))
	}

	repository.mu.Lock()
	defer repository.mu.Unlock()
	require.Equal(t, []int64{
		0,
		int64(upstreamBillingProbeListDuePageSize),
		int64(upstreamBillingProbeListDuePageSize * 2),
		int64(upstreamBillingProbeListDuePageSize * 3),
		int64(upstreamBillingProbeListDueScanBudget),
		int64(upstreamBillingProbeListDueScanBudget + upstreamBillingProbeListDuePageSize),
		int64(upstreamBillingProbeListDueScanBudget + upstreamBillingProbeListDuePageSize*2),
		int64(upstreamBillingProbeListDueScanBudget + upstreamBillingProbeListDuePageSize*3),
	}, repository.calls)
}

func (r *accountAdapterRepositoryStub) UpdateUpstreamBillingProbeSnapshot(
	_ context.Context,
	expected *service.Account,
	snapshot *service.UpstreamBillingProbeSnapshot,
	rate *float64,
) error {
	r.expected, r.snapshot, r.rate = expected, snapshot, rate
	return nil
}

func TestAccountAdapterPagesGenericEnabledAccountsAndCommitsAtomically(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	future := map[string]any{
		"status":        UpstreamBillingProbeStatusOK,
		"next_probe_at": now.Add(time.Hour).Format(time.RFC3339Nano),
	}
	dueSnapshot := map[string]any{
		"status":        UpstreamBillingProbeStatusOK,
		"next_probe_at": now.Add(-time.Minute).Format(time.RFC3339Nano),
	}
	repository := &accountAdapterRepositoryStub{
		t:        t,
		pageSize: 256,
		extraKey: UpstreamBillingProbeEnabledExtraKey,
		extraVal: true,
		pages: map[int64]*service.AccountExtraFieldPage{
			0: {
				Accounts: []service.Account{
					{ID: 2, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive,
						Extra: map[string]any{UpstreamBillingProbeEnabledExtraKey: true, UpstreamBillingProbeExtraKey: future}},
				},
				NextAfterID: 2,
				HasMore:     true,
			},
			2: {
				Accounts: []service.Account{
					{ID: 4, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive,
						Extra: map[string]any{UpstreamBillingProbeEnabledExtraKey: true, UpstreamBillingProbeExtraKey: dueSnapshot}},
				},
				NextAfterID: 4,
			},
		},
	}
	adapter := NewAccountAdapter(repository)

	dueAccounts, err := adapter.ListDue(context.Background(), now, UpstreamBillingProbeMaxBatchSize+1)
	require.NoError(t, err)
	require.Len(t, dueAccounts, 1)
	require.Equal(t, int64(4), dueAccounts[0].ID)

	account := &Account{ID: 41, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	rate := 0.73
	snapshot := &UpstreamBillingProbeSnapshot{Status: UpstreamBillingProbeStatusOK}
	require.NoError(t, adapter.CommitProbeResult(context.Background(), account, snapshot, &rate, nil))
	require.Equal(t, account, repository.expected)
	require.Equal(t, snapshot.Status, repository.snapshot.Status)
	require.Equal(t, rate, *repository.rate)
}

func TestAccountAdapterSelectsDueSnapshotsAcrossMalformedAndNanosecondTimes(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	probeAccount := func(id int64, snapshot any) service.Account {
		extra := map[string]any{UpstreamBillingProbeEnabledExtraKey: true}
		if snapshot != nil {
			extra[UpstreamBillingProbeExtraKey] = snapshot
		}
		return service.Account{
			ID: id, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Extra: extra,
		}
	}
	repository := &accountAdapterRepositoryStub{
		t:        t,
		pageSize: 256,
		extraKey: UpstreamBillingProbeEnabledExtraKey,
		extraVal: true,
		pages: map[int64]*service.AccountExtraFieldPage{
			0: {
				Accounts: []service.Account{
					probeAccount(1, map[string]any{
						"status": UpstreamBillingProbeStatusOK, "next_probe_at": "2026-99-99T12:00:00Z",
					}),
					probeAccount(2, map[string]any{
						"status": UpstreamBillingProbeStatusOK,
						"next_probe_at": time.Date(2026, 11, 28, 11, 59, 59, 999999999, time.UTC).
							Format(time.RFC3339Nano),
					}),
					probeAccount(3, map[string]any{
						"status": UpstreamBillingProbeStatusOK, "next_probe_at": now.Add(time.Second).Format(time.RFC3339Nano),
					}),
					probeAccount(4, nil),
				},
			},
		},
	}

	due, err := NewAccountAdapter(repository).ListDue(context.Background(), now, 3)
	require.NoError(t, err)
	require.Equal(t, []int64{1, 4, 2}, []int64{due[0].ID, due[1].ID, due[2].ID})
}
