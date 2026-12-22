CREATE TABLE custom_admin_balance_grants (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    actor TEXT NOT NULL,
    request_key TEXT NOT NULL,
    original_id BIGINT REFERENCES custom_admin_balance_grants(id),
    principal NUMERIC(38, 18) NOT NULL CHECK (principal >= 0),
    bonus NUMERIC(38, 18) NOT NULL CHECK (bonus >= 0),
    notes TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (actor, request_key),
    CHECK ((original_id IS NULL AND principal > 0) OR (original_id IS NOT NULL AND principal = 0 AND bonus > 0))
);

CREATE INDEX custom_admin_balance_grants_original_idx ON custom_admin_balance_grants (original_id) WHERE original_id IS NOT NULL;
CREATE INDEX custom_admin_balance_grants_user_date_idx ON custom_admin_balance_grants (user_id, created_at DESC) WHERE bonus > 0;

-- No historical balances are updated. One order is one gift, even when the
-- Overlay snapshot was copied into bonus_amount by migration 023.
CREATE VIEW custom_online_gift_orders AS
SELECT o.id, o.user_id, o.completed_at, o.refund_at, o.amount,
       COALESCE(NULLIF(o.bonus_amount, 0), p.bonus_credit) AS bonus,
       COALESCE(o.bonus_amount > 0 AND p.bonus_credit > 0 AND o.bonus_amount <> p.bonus_credit, false)
           OR COALESCE(NULLIF(o.bonus_amount, 0), p.bonus_credit) > o.amount AS disputed,
       p.refunded_credit, p.refunded_bonus_credit
FROM payment_orders o
LEFT JOIN custom_recharge_promotion_orders p ON p.payment_order_id = o.id
WHERE o.order_type = 'balance' AND o.completed_at IS NOT NULL
  AND (o.bonus_amount > 0 OR p.bonus_credit > 0);

CREATE FUNCTION custom_gift_audit_json(detail text) RETURNS jsonb
LANGUAGE plpgsql IMMUTABLE STRICT AS $$
BEGIN
    RETURN detail::jsonb;
EXCEPTION WHEN invalid_text_representation THEN
    RETURN NULL;
END;
$$;

-- REFUND_SUCCESS detail is produced by the payment service as JSON. Only
-- the latest successful finalization of the order describes its refund.
CREATE VIEW custom_online_gift_refunds AS
SELECT o.id, o.user_id, o.refund_at AS occurred_at, a.id AS audit_id,
       CASE
           WHEN o.disputed THEN NULL
           WHEN a.deducted = 0 AND EXISTS (
               SELECT 1 FROM payment_audit_logs failed
               WHERE failed.order_id = o.id::text AND failed.action = 'REFUND_ROLLBACK_FAILED'
           ) THEN NULL
           WHEN jsonb_typeof(a.detail -> 'giftBonusRecovered') = 'number'
               AND a.deducted >= 0
               AND (a.detail ->> 'giftBonusRecovered')::numeric BETWEEN 0 AND LEAST(o.bonus, a.deducted)
               THEN (a.detail ->> 'giftBonusRecovered')::numeric
           WHEN a.detail ? 'giftBonusRecovered' THEN NULL
           WHEN a.deducted = 0 THEN 0
           WHEN a.deducted >= o.amount THEN o.bonus
           WHEN o.refunded_credit > 0 AND o.refunded_credit = a.deducted
               AND o.refunded_bonus_credit BETWEEN 0 AND LEAST(o.bonus, a.deducted)
               THEN o.refunded_bonus_credit
       END AS recovered
FROM custom_online_gift_orders o
LEFT JOIN LATERAL (
    SELECT l.id, parsed.detail,
           CASE WHEN jsonb_typeof(parsed.detail -> 'balanceDeducted') = 'number'
                THEN (parsed.detail ->> 'balanceDeducted')::numeric END AS deducted
    FROM payment_audit_logs l
    CROSS JOIN LATERAL (SELECT custom_gift_audit_json(l.detail) AS detail) parsed
    WHERE l.order_id = o.id::text AND l.action = 'REFUND_SUCCESS' AND l.detail <> ''
    ORDER BY l.created_at DESC, l.id DESC LIMIT 1
) a ON TRUE
WHERE o.refund_at IS NOT NULL;

CREATE VIEW custom_balance_gift_events AS
SELECT c.user_id, 'C-' || c.id AS reference, NULL::bigint AS original_id,
       (CASE WHEN (c.created_at AT TIME ZONE 'Asia/Shanghai')::date = c.checkin_date
             THEN c.created_at ELSE c.checkin_date::timestamp AT TIME ZONE 'Asia/Shanghai' END) AS occurred_at,
       c.checkin_type AS source,
       CASE WHEN c.reward_amount < 0 THEN 'loss' ELSE 'grant' END AS kind,
       c.reward_amount AS amount, NULL::numeric AS principal, ''::text AS notes, NULL::numeric AS reversible
FROM checkins c
WHERE (c.checkin_type = 'normal' AND c.reward_amount > 0) OR (c.checkin_type = 'luck' AND c.reward_amount <> 0)
UNION ALL
SELECT c.user_id, 'B-' || c.id, NULL, c.created_at, 'blindbox', 'grant', c.reward_value, NULL, '', NULL
FROM checkin_blindbox_records c
WHERE c.reward_type = 'balance' AND c.reward_value > 0
UNION ALL
SELECT o.user_id, 'P-' || o.id, NULL, o.completed_at, 'online', 'grant', o.bonus, o.amount - o.bonus, '', NULL
FROM custom_online_gift_orders o WHERE NOT o.disputed
UNION ALL
SELECT r.user_id, 'R-' || r.audit_id, r.id, r.occurred_at, 'online', 'recovery', -r.recovered, NULL, '', NULL
FROM custom_online_gift_refunds r WHERE r.recovered > 0
UNION ALL
SELECT a.user_id, 'A-' || a.id, COALESCE(a.original_id, a.id), a.created_at, 'admin',
       CASE WHEN a.original_id IS NULL THEN 'grant' ELSE 'recovery' END,
       CASE WHEN a.original_id IS NULL THEN a.bonus ELSE -a.bonus END,
       CASE WHEN a.original_id IS NULL THEN a.principal END, a.notes,
       CASE WHEN a.original_id IS NULL THEN a.bonus - COALESCE(reversed.bonus, 0) END
FROM custom_admin_balance_grants a
LEFT JOIN LATERAL (
    SELECT SUM(r.bonus) AS bonus FROM custom_admin_balance_grants r WHERE r.original_id = a.id
) reversed ON a.original_id IS NULL
WHERE a.bonus > 0;
