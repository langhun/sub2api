package registrationprotection

import (
	"time"
)

// checkinCorrelation is a review lead based on repeated shared network and
// browser evidence; it does not prove that the related accounts belong to one person.
type checkinCorrelation struct {
	UserID         int64      `json:"user_id"`
	Email          string     `json:"email"`
	Relation       string     `json:"relation"`
	SharedDays     int        `json:"shared_days"`
	LatestSharedAt *time.Time `json:"latest_shared_at"`
}

const checkinCorrelationCTE = `successful_checkins AS (
	SELECT DISTINCT ON (c.user_id, c.checkin_date)
		c.user_id,
		c.checkin_date,
		c.created_at AS checkin_created_at,
		a.created_at AS audit_created_at,
		a.client_ip,
		a.user_agent
	FROM checkins c
	JOIN users active_user
		ON active_user.id = c.user_id
		AND active_user.deleted_at IS NULL
	JOIN audit_logs a
		ON a.actor_user_id = c.user_id
		AND a.path IN ('/api/v1/checkin', '/api/v1/checkin/luck')
		AND a.method = 'POST'
		AND a.status_code >= 200
		AND a.status_code < 300
		-- Audit middleware writes after the handler and may cross local midnight.
		AND a.created_at >= c.created_at - INTERVAL '2 minutes'
		AND a.created_at <= c.created_at + INTERVAL '2 minutes'
	WHERE c.created_at >= NOW() - INTERVAL '90 days'
	  AND NULLIF(a.client_ip, '') IS NOT NULL
	  AND NULLIF(a.user_agent, '') IS NOT NULL
	ORDER BY c.user_id, c.checkin_date,
		ABS(EXTRACT(EPOCH FROM (a.created_at - c.created_at))), a.id
)`
