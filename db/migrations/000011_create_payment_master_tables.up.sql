CREATE TABLE IF NOT EXISTS payment_method_masters (
    code                 VARCHAR(50) PRIMARY KEY,
    display_name         VARCHAR(100) NOT NULL,
    provider             VARCHAR(50) NOT NULL,
    method_type          VARCHAR(20) NOT NULL CHECK (method_type IN ('QRIS', 'CC', 'VA', 'TRANSFER')),
    provider_method_code VARCHAR(100) NOT NULL,
    fee_type             VARCHAR(20) NOT NULL CHECK (fee_type IN ('FIXED', 'RATE')),
    fee_value            NUMERIC(18, 6) NOT NULL DEFAULT 0 CHECK (fee_value >= 0),
    min_amount           BIGINT NOT NULL DEFAULT 1 CHECK (min_amount >= 1),
    max_amount           BIGINT CHECK (max_amount IS NULL OR max_amount > 0),
    is_active            BOOLEAN NOT NULL DEFAULT true,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_payment_method_amount_range
        CHECK (max_amount IS NULL OR min_amount <= max_amount)
);

CREATE INDEX IF NOT EXISTS idx_payment_method_masters_active_provider
    ON payment_method_masters(is_active, provider);

INSERT INTO payment_method_masters
    (code, display_name, provider, method_type, provider_method_code, fee_type, fee_value, min_amount, max_amount, is_active)
VALUES
    ('QRIS', 'QRIS', 'pay2u', 'QRIS', 'QRIS-MITRA', 'RATE', 0.007, 1, 50000000, true),
    ('CC', 'Credit Card', 'pay2u', 'CC', 'CC-MITRA', 'FIXED', 0, 1, NULL, true),
    ('VA', 'Virtual Account', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_BNI', 'Virtual Account BNI', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_BRI', 'Virtual Account BRI', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_BSI', 'Virtual Account BSI', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_BTN', 'Virtual Account BTN', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_CIMB', 'Virtual Account CIMB', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_DANAMON', 'Virtual Account Danamon', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_MANDIRI', 'Virtual Account Mandiri', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('VA_PERMATA', 'Virtual Account Permata', 'pay2u', 'VA', 'VA-MITRA', 'FIXED', 3500, 1, 200000000, true),
    ('TRANSFER_TF', 'Bank Transfer', 'pay2u', 'TRANSFER', 'TF-MITRA', 'FIXED', 2500, 1, NULL, true)
ON CONFLICT (code) DO NOTHING;
