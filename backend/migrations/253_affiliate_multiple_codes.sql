ALTER TABLE user_affiliates
    ADD COLUMN IF NOT EXISTS inviter_aff_code VARCHAR(32);

-- Existing referral relationships can only be attributed to the inviter's
-- current legacy code because the code used at signup was not stored before.
UPDATE user_affiliates invitee
SET inviter_aff_code = inviter.aff_code
FROM user_affiliates inviter
WHERE invitee.inviter_id = inviter.user_id
  AND invitee.inviter_aff_code IS NULL;

CREATE TABLE IF NOT EXISTS user_affiliate_codes (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label VARCHAR(40) NOT NULL,
    code VARCHAR(32) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT user_affiliate_codes_label_nonempty CHECK (length(btrim(label)) BETWEEN 1 AND 40)
);

CREATE INDEX IF NOT EXISTS idx_user_affiliate_codes_user_id
    ON user_affiliate_codes(user_id, created_at, id);

CREATE INDEX IF NOT EXISTS idx_user_affiliates_inviter_code
    ON user_affiliates(inviter_id, inviter_aff_code);
