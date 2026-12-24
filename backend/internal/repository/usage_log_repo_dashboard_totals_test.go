package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func TestDashboardTotalsScopesAndWindows(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	repo := &usageLogRepository{sql: db}
	_, err = db.ExecContext(ctx, `
        CREATE TABLE usage_logs(user_id INTEGER, api_key_id INTEGER, created_at TEXT,
            input_tokens INTEGER, output_tokens INTEGER, cache_creation_tokens INTEGER,
            cache_read_tokens INTEGER, total_cost REAL, actual_cost REAL, duration_ms INTEGER,
            group_id INTEGER, account_id INTEGER);
        CREATE TABLE api_keys(user_id INTEGER, status TEXT, deleted_at INTEGER);
        CREATE TABLE groups(id INTEGER, platform TEXT);
        CREATE TABLE accounts(id INTEGER, platform TEXT);
        INSERT INTO groups VALUES (1, 'composite');
        INSERT INTO accounts VALUES (1, 'openai');`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO api_keys VALUES (7, ?, NULL), (7,'disabled', NULL), (7, ?, 1), (8, ?, NULL)", service.StatusActive, service.StatusActive, service.StatusActive)
	require.NoError(t, err)
	day := time.Date(2024, 5, 7, 0, 0, 0, 0, time.UTC)
	recent := day.Add(-2 * time.Minute)
	for _, row := range []struct {
		user, key int
		stamp     time.Time
		cost      int
	}{
		{7, 10, recent.Add(-time.Second), 1}, {7, 10, recent, 2}, {7, 10, day, 0}, {7, 11, day, 3}, {8, 12, day, 4},
	} {
		_, err = db.ExecContext(ctx, "INSERT INTO usage_logs VALUES (?, ?, ?, 5, 10, 15, 20, 4, ?, 120, 1, 1)", row.user, row.key, row.stamp, row.cost)
		require.NoError(t, err)
	}
	for _, tc := range []struct {
		key                   bool
		id, total, today, tpm int64
	}{
		{false, 7, 4, 2, 9}, {true, 10, 3, 1, 20}, {true, 99, 0, 0, 0},
	} {
		var stats UserDashboardStats
		require.NoError(t, repo.fillDashboardTotals(ctx, &stats, tc.id, tc.key, day, recent))
		require.Equal(t, tc.total, stats.TotalRequests)
		require.Equal(t, tc.total*50, stats.TotalTokens)
		require.Equal(t, tc.today, stats.TodayRequests)
		require.Equal(t, tc.today*50, stats.TodayTokens)
		require.Equal(t, tc.tpm, stats.Tpm)
		require.Equal(t, float64(tc.total*4), stats.TotalCost)
		require.Equal(t, float64(tc.today*4), stats.TodayCost)
	}

	// 固定窗口覆盖跨午夜、缓存计数和整除取整，避免依赖机器当前时区。
	for i := 0; i < 5; i++ {
		_, err = db.ExecContext(ctx, "INSERT INTO usage_logs VALUES (7, 10, ?, 5, 10, 15, 20, 4, 1, 120, 1, 1)", day.Add(time.Minute))
		require.NoError(t, err)
	}
	var fixed UserDashboardStats
	require.NoError(t, repo.fillDashboardTotals(ctx, &fixed, 10, true, day, recent))
	require.Equal(t, int64(1), fixed.Rpm)
	require.Equal(t, int64(70), fixed.Tpm)
	require.Equal(t, int64(6), fixed.TodayRequests)
	require.Equal(t, 5.0, fixed.TodayActualCost)
	user, err := repo.GetUserDashboardStats(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, int64(2), user.TotalAPIKeys)
	require.Equal(t, int64(1), user.ActiveAPIKeys)
	require.Equal(t, int64(9), user.TotalRequests)
	require.Equal(t, 11.0, user.TotalActualCost)
	require.Equal(t, 120.0, user.AverageDurationMs)
	require.Len(t, user.ByPlatform, 1)
	require.Equal(t, "openai", user.ByPlatform[0].Platform)
	require.Equal(t, int64(8), user.ByPlatform[0].TotalRequests)
	key, err := repo.GetAPIKeyDashboardStats(ctx, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), key.TotalAPIKeys)
	require.Equal(t, int64(8), key.TotalRequests)
	require.Empty(t, key.ByPlatform)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = repo.GetAPIKeyDashboardStats(canceled, 10)
	require.ErrorIs(t, err, context.Canceled)
	_, err = repo.GetUserDashboardStats(canceled, 7)
	require.ErrorIs(t, err, context.Canceled)
}
