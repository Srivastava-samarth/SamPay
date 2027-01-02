BEGIN;

DROP INDEX IF EXISTS idx_unique_active_merchant_email;

ALTER TABLE merchants
    ADD CONSTRAINT merchants_email_key UNIQUE (email);

COMMIT;
