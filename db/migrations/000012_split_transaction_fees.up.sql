ALTER TABLE transactions
    RENAME COLUMN amount_admin TO amount_admin_provider;

ALTER TABLE transactions
    ADD COLUMN amount_platform_fee BIGINT NOT NULL DEFAULT 0 CHECK (amount_platform_fee >= 0),
    ADD COLUMN amount_bundling_fee BIGINT NOT NULL DEFAULT 0 CHECK (amount_bundling_fee >= 0),
    ADD COLUMN bundling_details JSONB NOT NULL DEFAULT '[]'::jsonb
        CHECK (jsonb_typeof(bundling_details) = 'array');
