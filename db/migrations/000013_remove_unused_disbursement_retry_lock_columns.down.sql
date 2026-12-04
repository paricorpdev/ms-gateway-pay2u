ALTER TABLE disbursements
    ADD COLUMN next_retry_at TIMESTAMPTZ,
    ADD COLUMN locked_until TIMESTAMPTZ,
    ADD COLUMN locked_by VARCHAR(100);

CREATE INDEX IF NOT EXISTS idx_disbursements_next_retry_at
    ON disbursements (next_retry_at);
CREATE INDEX IF NOT EXISTS idx_disbursements_locked_until
    ON disbursements (locked_until);
