package smartrouting

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func groupStatsRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"group_id", "samples", "success", "speed_samples", "speed", "speed_p90",
		"fallback_samples", "fallback_success", "fallback_speed_samples", "fallback_speed", "fallback_speed_p90",
	})
}

func addGroupStatsRow(rows *sqlmock.Rows, groupID, samples, success, speedSamples, speed int64) *sqlmock.Rows {
	speedValue := sql.NullInt64{Int64: speed, Valid: speed > 0}
	return rows.AddRow(groupID, samples, success, speedSamples, speedValue, speedValue, samples, success, speedSamples, speedValue, speedValue)
}

func expectGroupStats(mock sqlmock.Sqlmock, groupIDs []int64, model, endpoint string, stream bool) *sqlmock.ExpectedQuery {
	return expectGroupStatsWithCache(mock, groupIDs, model, endpoint, stream, cacheHitStatsRows())
}

func expectGroupStatsWithCache(mock sqlmock.Sqlmock, groupIDs []int64, model, endpoint string, stream bool, cacheRows *sqlmock.Rows) *sqlmock.ExpectedQuery {
	expected := mock.ExpectQuery("GROUP BY group_id$").WithArgs(pq.Array(groupIDs), model, endpoint, stream)
	expectCacheHitStats(mock, groupIDs, model).WillReturnRows(cacheRows)
	return expected
}

func cacheHitStatsRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"group_id", "cache_read_tokens", "cache_total_tokens"})
}

func expectCacheHitStats(mock sqlmock.Sqlmock, groupIDs []int64, model string) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery("FROM usage_logs").WithArgs(pq.Array(groupIDs), model)
}

func accountMetricsRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"group_id", "account_id", "recent_samples", "recent_speed_samples", "recent_speed", "recent_speed_p90", "recent_error",
		"fallback_samples", "fallback_speed_samples", "fallback_speed", "fallback_speed_p90", "fallback_error",
	})
}

func expectAccountMetrics(mock sqlmock.Sqlmock, groupIDs []int64, model, endpoint string, stream bool) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery("GROUP BY group_id, account_id$").WithArgs(pq.Array(groupIDs), model, endpoint, stream)
}

func TestRankBatchesGroupAndAccountMetrics(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	const mainID, candidateID, deniedID int64 = 10, 11, 12
	newGroup := func(id int64) *service.Group {
		return &service.Group{ID: id, Platform: service.PlatformOpenAI, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard, RateMultiplier: 1}
	}
	main := newGroup(mainID)
	account := service.Account{ID: 20, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}
	m := &Module{
		repo: NewRepository(db), availableGroups: allowRoutingGroups(mainID, candidateID),
		groups:   &routingGroupRepoStub{groups: map[int64]*service.Group{mainID: main, candidateID: newGroup(candidateID), deniedID: newGroup(deniedID)}},
		accounts: &routingAccountRepoStub{groups: map[int64][]service.Account{mainID: {account}, candidateID: {account}, deniedID: {account}}},
	}
	ctx := service.WithSmartRoutingState(context.Background(), &service.SmartRoutingRequestState{MainGroupID: mainID, RequestedModel: "gpt-5", EndpointType: "responses", Stream: true})
	profile := &Profile{Strategy: "speed", Groups: []Group{{GroupID: candidateID, Enabled: true}, {GroupID: deniedID, Enabled: true}}}
	mock.ExpectQuery("GROUP BY group_id$").WithArgs("{10,11}", "gpt-5", "responses", true).WillReturnRows(sqlmock.NewRows([]string{
		"group_id", "samples", "success", "speed_samples", "speed", "speed_p90", "fallback_samples", "fallback_success", "fallback_speed_samples", "fallback_speed", "fallback_speed_p90",
	}).AddRow(candidateID, 30, 30, 30, 300, 300, 30, 30, 30, 300, 300).
		AddRow(mainID, 30, 30, 30, 200, 200, 30, 30, 30, 200, 200))
	expectCacheHitStats(mock, []int64{10, 11}, "gpt-5").WillReturnRows(cacheHitStatsRows())
	mock.ExpectQuery("GROUP BY group_id, account_id$").WithArgs("{10,11}", "gpt-5", "responses", true).WillReturnRows(sqlmock.NewRows([]string{
		"group_id", "account_id", "recent_samples", "recent_speed_samples", "recent_speed", "recent_speed_p90", "recent_error", "fallback_samples", "fallback_speed_samples", "fallback_speed", "fallback_speed_p90", "fallback_error",
	}).AddRow(candidateID, account.ID, 30, 30, 100, 100, 0, 30, 30, 100, 100, 0).
		AddRow(mainID, account.ID, 30, 30, 250, 250, 0, 30, 30, 250, 250, 0))

	ranked, err := m.rank(ctx, &service.APIKey{GroupID: &main.ID, Group: main}, profile, "mapped-group-model", nil)
	require.NoError(t, err)
	require.Len(t, ranked, 3)
	require.Equal(t, candidateID, ranked[0].GroupID, "the faster account lane should beat the group aggregate")
	require.Equal(t, 100.0, ranked[0].UpstreamSpeedMs)
	require.Equal(t, 250.0, ranked[1].UpstreamSpeedMs, "metrics for an account shared across two groups must stay separate")
	require.False(t, ranked[2].Eligible)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestResolveReusesAccountMetricsForFirstSelection(t *testing.T) {
	const mainID, backupID, accountID int64 = 10, 11, 20
	const model, endpoint = "gpt-5", "responses"
	for _, tc := range []struct {
		name        string
		rows        *sqlmock.Rows
		want        float64
		interrupted bool
	}{
		{name: "same account belongs to two groups", rows: accountMetricsRows().
			AddRow(mainID, accountID, 30, 30, 300, 300, 0, 30, 30, 300, 300, 0).
			AddRow(backupID, accountID, 30, 30, 600, 600, 0, 30, 30, 600, 600, 0),
			want: 300},
		{name: "successful batch with no observations", rows: accountMetricsRows()},
		{name: "interrupted batch falls back to one group", rows: accountMetricsRows().
			AddRow(mainID, accountID, 30, 30, 300, 300, 0, 30, 30, 300, 300, 0).
			AddRow(backupID, accountID, 30, 30, 600, 600, 0, 30, 30, 600, 600, 0).
			RowError(1, errors.New("batch interrupted")), want: 900, interrupted: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })
			newGroup := func(id int64) *service.Group {
				return &service.Group{ID: id, Platform: service.PlatformOpenAI, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard, RateMultiplier: 1}
			}
			mainGroupID := mainID
			main := newGroup(mainID)
			account := service.Account{ID: accountID, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true}
			m := &Module{
				repo: NewRepository(db), availableGroups: allowRoutingGroups(mainID, backupID),
				groups:   &routingGroupRepoStub{groups: map[int64]*service.Group{mainID: main, backupID: newGroup(backupID)}},
				accounts: &routingAccountRepoStub{groups: map[int64][]service.Account{mainID: {account}, backupID: {account}}},
			}
			key := &service.APIKey{ID: 9, GroupID: &mainGroupID, Group: main}
			profile := &Profile{APIKeyID: key.ID, Enabled: true, Mode: "smart", Strategy: "speed", PriceWeight: 15, SpeedWeight: 70, SuccessWeight: 15,
				Groups: []Group{{GroupID: backupID, Enabled: true}}}
			state := &service.SmartRoutingRequestState{MainGroupID: mainID, CurrentGroupID: mainID, RequestedModel: model, EndpointType: endpoint, Stream: true}
			ctx := service.WithSmartRoutingState(context.Background(), state)
			ctx = context.WithValue(ctx, requestProfileKey{}, profile)
			ids := []int64{mainID, backupID}
			expectGroupStats(mock, ids, model, endpoint, true).WillReturnRows(groupStatsRows())
			expectAccountMetrics(mock, ids, model, endpoint, true).WillReturnRows(tc.rows)
			expectAccountMetrics(mock, []int64{mainID}, model, endpoint, true).WillReturnRows(
				accountMetricsRows().AddRow(mainID, accountID, 30, 30, 900, 900, 0, 30, 30, 900, 900, 0))

			decision, err := m.Resolve(ctx, key, model, "", nil)
			require.NoError(t, err)
			require.NotNil(t, decision)
			require.Equal(t, mainID, decision.GroupID)
			service.LoadSmartRoutingAccountMetrics(ctx, m, &decision.GroupID)
			require.Equal(t, tc.want, state.AccountMetrics[accountID].SpeedMs)
			if tc.interrupted {
				require.NoError(t, mock.ExpectationsWereMet())
				return
			}

			// The handoff is only for the scheduler call immediately following
			// ranking. A later selection must still pick up fresh observations.
			service.LoadSmartRoutingAccountMetrics(ctx, m, &decision.GroupID)
			require.Equal(t, 900.0, state.AccountMetrics[accountID].SpeedMs)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGroupStatsDoesNotUsePartialBatch(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	m := &Module{repo: NewRepository(db)}
	ids := []int64{10, 11}
	rows := groupStatsRows()
	addGroupStatsRow(rows, 10, 30, 30, 30, 100)
	addGroupStatsRow(rows, 11, 30, 30, 30, 200)
	mock.ExpectQuery("GROUP BY group_id$").WithArgs(pq.Array(ids), "gpt-5", "", false).
		WillReturnRows(rows.RowError(1, errors.New("query interrupted after first row"))).
		RowsWillBeClosed()
	require.Empty(t, m.loadStats(context.Background(), ids, "gpt-5"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCacheStatsFailureKeepsAttemptStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	m := &Module{repo: NewRepository(db)}
	ids := []int64{10}
	mock.ExpectQuery("GROUP BY group_id$").
		WithArgs(pq.Array(ids), "gpt-5", "", false).
		WillReturnRows(addGroupStatsRow(groupStatsRows(), 10, 25, 20, 20, 300))
	expectCacheHitStats(mock, ids, "gpt-5").WillReturnError(errors.New("usage log query unavailable"))

	stats := m.loadStats(context.Background(), ids, "gpt-5")[10]

	require.Equal(t, int64(25), stats.Samples)
	require.Equal(t, int64(20), stats.Success)
	require.Zero(t, stats.CacheTotalTokens)
	require.NoError(t, mock.ExpectationsWereMet())
}
