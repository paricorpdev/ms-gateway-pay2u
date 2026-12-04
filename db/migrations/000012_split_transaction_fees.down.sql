ALTER TABLE transactions
    DROP COLUMN bundling_details,
    DROP COLUMN amount_bundling_fee,
    DROP COLUMN amount_platform_fee;

ALTER TABLE transactions
    RENAME COLUMN amount_admin_provider TO amount_admin;
