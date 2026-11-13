ALTER TABLE custom_registration_risk_audit
    ADD COLUMN IF NOT EXISTS group_id TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS request_id TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS custom_registration_risk_audit_request_idx
    ON custom_registration_risk_audit (request_id)
    WHERE request_id <> '';

CREATE TABLE IF NOT EXISTS custom_registration_risk_group_requests (
    request_id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL,
    payload_hash TEXT NOT NULL,
    response JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
