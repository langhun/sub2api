package checkin

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestSuspiciousDailyCadenceRequiresFourPriorSamples(t *testing.T) {
	start := time.Date(2026, 10, 1, 8, 30, 0, 0, time.UTC)
	samples := []time.Time{
		start.Add(72 * time.Hour),
		start.Add(48 * time.Hour),
		start.Add(24 * time.Hour),
		start,
	}

	require.True(t, suspiciousDailyCadence(samples, start.Add(96*time.Hour)))
	require.False(t, suspiciousDailyCadence(samples[:3], start.Add(96*time.Hour)))
}

func newCadenceFixture(t *testing.T) (*sqlCadenceRiskStore, sqlmock.Sqlmock, *miniredis.Miniredis) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	r := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: r.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close(); _ = db.Close() })
	return &sqlCadenceRiskStore{db: db, redis: client}, mock, r
}

func expectCadence(t *testing.T, mock sqlmock.Sqlmock, userID int64, now time.Time, count int) {
	t.Helper()
	rows := sqlmock.NewRows([]string{"created_at"})
	for day := 1; day <= count; day++ {
		rows.AddRow(now.Add(-time.Duration(day) * 24 * time.Hour))
	}
	mock.ExpectQuery(regexp.QuoteMeta(cadenceSamplesQuery)).
		WithArgs(userID, now.Add(-cadenceLookback), now).WillReturnRows(rows).RowsWillBeClosed()
}

func TestCadenceRiskRequiresBothSignals(t *testing.T) {
	for _, tt := range []struct {
		name    string
		count   int
		probe   bool
		blocked bool
	}{
		{"insufficient_history", 3, false, false},
		{"regular_manual_habit", 4, false, false},
		{"cadence_and_probe_burst", 4, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store, mock, r := newCadenceFixture(t)
			now := time.Date(2026, 10, 14, 1, 18, 3, 0, time.UTC)
			expectCadence(t, mock, 42, now, tt.count)
			if tt.count >= cadenceRequiredSamples {
				mock.ExpectQuery(regexp.QuoteMeta(cadenceProbeQuery)).
					WithArgs(int64(42), now.Add(-cadenceLookback), now).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(tt.probe))
			}
			ttl, err := store.Check(context.Background(), 42, now)
			require.NoError(t, err)
			if tt.blocked {
				require.Equal(t, automationCooldown, ttl)
			} else {
				require.Zero(t, ttl)
				require.Empty(t, r.Keys())
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCadenceCooldownSurvivesDelayedRetriesAndExpires(t *testing.T) {
	store, mock, r := newCadenceFixture(t)
	now := time.Date(2026, 10, 14, 1, 18, 3, 0, time.UTC)
	ctx := context.Background()
	ttl, err := store.cooldown(ctx, 42, "start")
	require.NoError(t, err)
	require.Equal(t, automationCooldown, ttl)
	r.FastForward(2 * time.Minute)

	// No SQL expectation: persisted cooldown precedes a new cadence lookup.
	ttl, err = store.Check(ctx, 42, now.Add(2*time.Minute))
	require.NoError(t, err)
	require.Equal(t, automationCooldown-2*time.Minute, ttl)
	ttl, err = store.cooldown(ctx, 42, "start")
	require.NoError(t, err)
	require.Equal(t, automationCooldown-2*time.Minute, ttl, "retries must not extend the ban")

	// Account identity, not network identity, owns this temporary state.
	expectCadence(t, mock, 43, now, 0)
	ttl, err = store.Check(ctx, 43, now)
	require.NoError(t, err)
	require.Zero(t, ttl)

	r.FastForward(automationCooldown)
	later := now.Add(automationCooldown + 2*time.Minute)
	rows := sqlmock.NewRows([]string{"created_at"})
	for day := 1; day <= cadenceRequiredSamples; day++ {
		rows.AddRow(now.Add(-time.Duration(day) * 24 * time.Hour))
	}
	mock.ExpectQuery(regexp.QuoteMeta(cadenceSamplesQuery)).
		WithArgs(int64(42), later.Add(-cadenceLookback), later).WillReturnRows(rows)
	ttl, err = store.Check(ctx, 42, later)
	require.NoError(t, err)
	require.Zero(t, ttl)
	require.False(t, r.Exists("custom:checkin:automation:user:42"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCadenceRiskFailsClosedOnDependencies(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	store, mock, r := newCadenceFixture(t)
	cause := errors.New("database offline")
	mock.ExpectQuery(regexp.QuoteMeta(cadenceSamplesQuery)).WillReturnError(cause)
	_, err := store.Check(ctx, 42, now)
	require.ErrorIs(t, err, cause)
	require.NoError(t, mock.ExpectationsWereMet())
	r.SetError("redis offline")
	_, err = store.Check(ctx, 42, now)
	require.Error(t, err)
	_, err = NewSQLCadenceRiskStore(nil, nil).Check(ctx, 42, now)
	require.Error(t, err)
}

func TestCadenceCooldownRepairsMissingExpiry(t *testing.T) {
	store, mock, r := newCadenceFixture(t)
	const key = "custom:checkin:automation:user:42"
	require.NoError(t, r.Set(key, "1"))
	ttl, err := store.Check(context.Background(), 42, time.Now())
	require.NoError(t, err)
	require.Equal(t, automationCooldown, ttl)
	require.Equal(t, automationCooldown, r.TTL(key))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCadenceRiskRejectsProbeQueryFailureWithoutStartingCooldown(t *testing.T) {
	store, mock, r := newCadenceFixture(t)
	now := time.Now().UTC()
	expectCadence(t, mock, 42, now, 4)
	cause := errors.New("audit query timed out")
	mock.ExpectQuery(regexp.QuoteMeta(cadenceProbeQuery)).WillReturnError(cause)
	_, err := store.Check(context.Background(), 42, now)
	require.ErrorIs(t, err, cause)
	require.Empty(t, r.Keys())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSuspiciousDailyCadenceReplayWithSkippedDay(t *testing.T) {
	parse := func(value string) time.Time {
		result, err := time.Parse(time.RFC3339Nano, value)
		require.NoError(t, err)
		return result
	}
	samples := []time.Time{
		parse("2026-10-12T01:18:05.844150Z"),
		parse("2026-10-11T01:18:02.937236Z"),
		parse("2026-10-10T01:18:05.263274Z"),
		parse("2026-10-08T01:18:03.283066Z"),
	}
	require.False(t, suspiciousDailyCadence(samples, parse("2026-10-13T01:18:03Z")))
	samples = append([]time.Time{parse("2026-10-13T01:18:03.311902Z")}, samples[:3]...)
	require.True(t, suspiciousDailyCadence(samples, parse("2026-10-14T01:18:03Z")))
}

func TestNearDailyTolerance(t *testing.T) {
	for _, offset := range []time.Duration{-cadenceTolerance, cadenceTolerance, 0} {
		require.True(t, nearDaily(cadenceInterval+offset))
	}
	for _, value := range []time.Duration{0, -cadenceInterval, 2 * cadenceInterval, cadenceInterval - cadenceTolerance - time.Nanosecond, cadenceInterval + cadenceTolerance + time.Nanosecond} {
		require.False(t, nearDaily(value))
	}
}

func TestSuspiciousDailyCadenceRejectsIrregularIntervals(t *testing.T) {
	start := time.Date(2026, 10, 1, 8, 30, 0, 0, time.UTC)
	samples := []time.Time{
		start.Add(72*time.Hour + 2*time.Minute),
		start.Add(48*time.Hour + 2*time.Minute),
		start.Add(24 * time.Hour),
		start,
	}

	require.False(t, suspiciousDailyCadence(samples, start.Add(96*time.Hour+2*time.Minute)))
}

func TestSuspiciousDailyCadenceRequiresNextRequestNearExpectedTime(t *testing.T) {
	start := time.Date(2026, 10, 1, 8, 30, 0, 0, time.UTC)
	samples := []time.Time{
		start.Add(72 * time.Hour),
		start.Add(48 * time.Hour),
		start.Add(24 * time.Hour),
		start,
	}

	require.False(t, suspiciousDailyCadence(samples, start.Add(96*time.Hour+31*time.Second)))
}
