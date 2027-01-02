BEGIN;

ALTER TABLE merchants
    DROP CONSTRAINT IF EXISTS merchants_email_key;

CREATE UNIQUE INDEX idx_unique_active_merchant_email
    ON merchants(email)
    WHERE status = 'active';

COMMIT;
