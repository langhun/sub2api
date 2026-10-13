package checkin

import (
	"context"
	"database/sql"
	"time"
)

const (
	// Four prior successes plus the current request gives three historical
	// intervals and one predicted interval. A thirty-second tolerance targets
	// cron-like renewal while avoiding ordinary human daily habits.
	cadenceRequiredSamples = 4
	cadenceInterval        = 24 * time.Hour
	cadenceTolerance       = 30 * time.Second
)

type sqlCadenceRiskStore struct {
	db *sql.DB
}

func NewSQLCadenceRiskStore(db *sql.DB) CadenceRiskStore {
	if db == nil {
		return nil
	}
	return &sqlCadenceRiskStore{db: db}
}

func (s *sqlCadenceRiskStore) Suspicious(ctx context.Context, userID int64, now time.Time) (bool, error) {
	if s == nil || s.db == nil || userID <= 0 {
		return false, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT created_at
		FROM checkins
		WHERE user_id = $1 AND created_at < $2
		ORDER BY created_at DESC
		LIMIT 4`, userID, now)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	samples := make([]time.Time, 0, cadenceRequiredSamples)
	for rows.Next() {
		var createdAt time.Time
		if err := rows.Scan(&createdAt); err != nil {
			return false, err
		}
		samples = append(samples, createdAt)
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return suspiciousDailyCadence(samples, now), nil
}

func suspiciousDailyCadence(samples []time.Time, now time.Time) bool {
	if len(samples) < cadenceRequiredSamples {
		return false
	}
	// Query order is newest-first. Walk from oldest to newest so each gap is
	// measured in the same direction, then compare the next expected request.
	for index := len(samples) - 1; index > 0; index-- {
		if !nearDaily(samples[index-1].Sub(samples[index])) {
			return false
		}
	}
	return nearDaily(now.Sub(samples[0]))
}

func nearDaily(value time.Duration) bool {
	return value >= cadenceInterval-cadenceTolerance && value <= cadenceInterval+cadenceTolerance
}
