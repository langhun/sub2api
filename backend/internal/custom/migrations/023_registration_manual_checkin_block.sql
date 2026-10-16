ALTER TABLE custom_registration_risk_profiles
    ADD COLUMN IF NOT EXISTS manual_checkin_blocked BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS manual_checkin_reason TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS custom_registration_risk_profiles_manual_checkin_idx
    ON custom_registration_risk_profiles (manual_checkin_blocked, updated_at DESC)
    WHERE manual_checkin_blocked = TRUE;
