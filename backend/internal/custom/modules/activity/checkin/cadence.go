package checkin

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// Cadence is only a signal; enforcement also requires a rejected probe burst.
	cadenceRequiredSamples = 4
	cadenceInterval        = 24 * time.Hour
	cadenceTolerance       = 30 * time.Second
	cadenceLookback        = 30 * 24 * time.Hour
	automationCooldown     = 24 * time.Hour
)

const cadenceSamplesQuery = `
	SELECT created_at FROM checkins
	WHERE user_id = $1 AND created_at >= $2 AND created_at < $3
	ORDER BY checkin_date DESC LIMIT 4`

const cadenceProbeQuery = `
	SELECT EXISTS (
		SELECT 1 FROM (
			SELECT COUNT(*) OVER (
				ORDER BY created_at RANGE BETWEEN INTERVAL '10 seconds' PRECEDING AND CURRENT ROW
			) AS attempts
			FROM audit_logs
			WHERE actor_user_id = $1 AND created_at >= $2 AND created_at < $3
				AND method = 'POST' AND path IN ('/api/v1/checkin', '/api/v1/checkin/luck')
				AND status_code IN (400, 429) AND BTRIM(request_body) IN ('', '{}')
		) AS bursts WHERE attempts >= 10
	)`

// Inspect and start share one atomic operation. Retries never extend the TTL.
var cadenceCooldownScript = redis.NewScript(`
local ttl = redis.call('PTTL', KEYS[1])
if ttl == -2 and ARGV[2] == 'start' then
  redis.call('SET', KEYS[1], '1', 'PX', ARGV[1])
  return tonumber(ARGV[1])
end
if ttl == -1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
  return tonumber(ARGV[1])
end
if ttl < 0 then return 0 end
return ttl
`)

type sqlCadenceRiskStore struct {
	db    *sql.DB
	redis *redis.Client
}

func NewSQLCadenceRiskStore(db *sql.DB, client *redis.Client) CadenceRiskStore {
	return &sqlCadenceRiskStore{db: db, redis: client}
}

func (s *sqlCadenceRiskStore) Check(ctx context.Context, userID int64, now time.Time) (time.Duration, error) {
	if s == nil || s.db == nil || s.redis == nil || userID <= 0 {
		return 0, fmt.Errorf("check-in risk dependencies or identity unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if ttl, err := s.cooldown(ctx, userID, "inspect"); err != nil || ttl > 0 {
		return ttl, err
	}
	rows, err := s.db.QueryContext(ctx, cadenceSamplesQuery, userID, now.Add(-cadenceLookback), now)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()

	samples := make([]time.Time, 0, cadenceRequiredSamples)
	for rows.Next() {
		var createdAt time.Time
		if err := rows.Scan(&createdAt); err != nil {
			return 0, err
		}
		samples = append(samples, createdAt)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if !suspiciousDailyCadence(samples, now) {
		return 0, nil
	}
	var probed bool
	if err := s.db.QueryRowContext(ctx, cadenceProbeQuery, userID, now.Add(-cadenceLookback), now).Scan(&probed); err != nil {
		return 0, err
	}
	if !probed {
		return 0, nil
	}
	return s.cooldown(ctx, userID, "start")
}

func (s *sqlCadenceRiskStore) cooldown(ctx context.Context, userID int64, mode string) (time.Duration, error) {
	key := "custom:checkin:automation:user:" + strconv.FormatInt(userID, 10)
	ms, err := cadenceCooldownScript.Run(ctx, s.redis, []string{key}, automationCooldown.Milliseconds(), mode).Int64()
	return time.Duration(ms) * time.Millisecond, err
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
