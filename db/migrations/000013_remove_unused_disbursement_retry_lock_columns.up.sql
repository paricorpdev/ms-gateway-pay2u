DROP INDEX IF EXISTS idx_disbursements_next_retry_at;
DROP INDEX IF EXISTS idx_disbursements_locked_until;

ALTER TABLE disbursements
    DROP COLUMN next_retry_at,
    DROP COLUMN locked_until,
    DROP COLUMN locked_by;
