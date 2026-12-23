package service

import (
	"context"
	"strings"
	"time"
)

type GiftStatisticsFilter struct {
	From, Before   *time.Time
	Source, Search string
	Offset, Limit  int
}

// A single statement keeps the cards, rows and pagination on the same
// snapshot even if a new credit lands while the report is being requested.
const giftStatisticsSQL = `
WITH period AS MATERIALIZED (
    SELECT user_id, source, kind, amount FROM custom_balance_gift_events
    WHERE ($1::timestamptz IS NULL OR occurred_at >= $1) AND ($2::timestamptz IS NULL OR occurred_at < $2)
), picked AS MATERIALIZED (
    SELECT * FROM period WHERE ($3 = '' OR source = $3)
), user_totals AS (
    SELECT user_id, COALESCE(SUM(amount) FILTER (WHERE kind = 'grant'), 0) AS granted,
           -COALESCE(SUM(amount) FILTER (WHERE kind = 'recovery'), 0) AS recovered,
           COALESCE(SUM(amount) FILTER (WHERE kind IN ('grant', 'recovery')), 0) AS net
    FROM picked GROUP BY user_id
), matched AS MATERIALIZED (
    SELECT t.*, COALESCE(u.username, '') AS username, COALESCE(u.email, '') AS email, u.id IS NULL AS deleted
    FROM user_totals t LEFT JOIN users u ON u.id = t.user_id AND u.deleted_at IS NULL
    WHERE $4 = '' OR t.user_id::text = $4 OR strpos(lower(u.email), lower($4)) > 0 OR strpos(lower(u.username), lower($4)) > 0
), result_page AS (
    SELECT * FROM matched ORDER BY net DESC, user_id LIMIT $5 OFFSET $6
), source_totals AS (
    SELECT source, COALESCE(SUM(amount) FILTER (WHERE kind = 'grant'), 0) AS granted
    FROM period GROUP BY source
)
SELECT jsonb_build_object(
    'totals', (SELECT jsonb_build_object(
        'granted', trim_scale(COALESCE(SUM(amount) FILTER (WHERE kind = 'grant'), 0))::text,
        'recovered', trim_scale(-COALESCE(SUM(amount) FILTER (WHERE kind = 'recovery'), 0))::text,
        'net', trim_scale(COALESCE(SUM(amount) FILTER (WHERE kind IN ('grant', 'recovery')), 0))::text,
        'users', COUNT(DISTINCT user_id) FILTER (WHERE kind = 'grant')) FROM picked),
    'sources', COALESCE((SELECT jsonb_object_agg(source, trim_scale(granted)::text) FROM source_totals), '{}'::jsonb),
    'luck_loss', (SELECT trim_scale(COALESCE(SUM(amount) FILTER (WHERE kind = 'loss'), 0))::text FROM period),
    'users', COALESCE((SELECT jsonb_agg(jsonb_build_object(
        'id', user_id, 'username', username, 'email', email, 'deleted', deleted,
        'granted', trim_scale(granted)::text, 'recovered', trim_scale(recovered)::text,
        'net', trim_scale(net)::text) ORDER BY net DESC, user_id) FROM result_page), '[]'::jsonb),
    'user_count', (SELECT COUNT(*) FROM matched),
    'coverage', jsonb_build_object(
        'normal_from', (SELECT MIN(checkin_date) FROM checkins WHERE checkin_type = 'normal'),
        'luck_from', (SELECT MIN(checkin_date) FROM checkins WHERE checkin_type = 'luck'),
        'online_from', (SELECT MIN((completed_at AT TIME ZONE 'Asia/Shanghai')::date) FROM custom_online_gift_orders WHERE NOT disputed),
        'admin_from', (SELECT MIN((created_at AT TIME ZONE 'Asia/Shanghai')::date) FROM custom_admin_balance_grants WHERE original_id IS NULL AND bonus > 0),
        'disputed_orders', (SELECT COUNT(*) FROM custom_online_gift_orders WHERE disputed
            AND ($1::timestamptz IS NULL OR completed_at >= $1) AND ($2::timestamptz IS NULL OR completed_at < $2)),
        'unknown_refunds', (SELECT COUNT(*) FROM custom_online_gift_refunds WHERE recovered IS NULL
            AND ($1::timestamptz IS NULL OR occurred_at >= $1) AND ($2::timestamptz IS NULL OR occurred_at < $2))))`

func (s *adminServiceImpl) GetGiftStatistics(ctx context.Context, filter GiftStatisticsFilter) ([]byte, error) {
	var report []byte
	search := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(filter.Search), "#"))
	err := scanGiftRow(ctx, s.entClient, giftStatisticsSQL, []any{filter.From, filter.Before, filter.Source, search, filter.Limit, filter.Offset}, &report)
	return report, err
}

const userGiftStatisticsSQL = `
WITH picked AS MATERIALIZED (
    SELECT * FROM custom_balance_gift_events WHERE user_id = $1
    AND ($2::timestamptz IS NULL OR occurred_at >= $2) AND ($3::timestamptz IS NULL OR occurred_at < $3)
    AND ($4 = '' OR source = $4)
), result_page AS (
    SELECT * FROM picked ORDER BY occurred_at DESC, reference DESC LIMIT $5 OFFSET $6
)
SELECT jsonb_build_object(
    'totals', (SELECT jsonb_build_object(
        'granted', trim_scale(COALESCE(SUM(amount) FILTER (WHERE kind = 'grant'), 0))::text,
        'recovered', trim_scale(-COALESCE(SUM(amount) FILTER (WHERE kind = 'recovery'), 0))::text,
        'net', trim_scale(COALESCE(SUM(amount) FILTER (WHERE kind IN ('grant', 'recovery')), 0))::text,
        'luck_loss', trim_scale(COALESCE(SUM(amount) FILTER (WHERE kind = 'loss'), 0))::text) FROM picked),
    'items', COALESCE((SELECT jsonb_agg(jsonb_build_object(
        'reference', reference, 'original_id', original_id, 'occurred_at', occurred_at,
        'source', source, 'kind', kind, 'amount', trim_scale(amount)::text, 'notes', notes,
        'principal', trim_scale(principal)::text, 'reversible', trim_scale(reversible)::text)
        ORDER BY occurred_at DESC, reference DESC) FROM result_page), '[]'::jsonb),
    'count', (SELECT COUNT(*) FROM picked))`

func (s *adminServiceImpl) GetUserGiftStatistics(ctx context.Context, userID int64, filter GiftStatisticsFilter) ([]byte, error) {
	var report []byte
	err := scanGiftRow(ctx, s.entClient, userGiftStatisticsSQL, []any{userID, filter.From, filter.Before, filter.Source, filter.Limit, filter.Offset}, &report)
	return report, err
}
