-- +goose Up
-- +goose StatementBegin
ALTER TABLE payments
    DROP CONSTRAINT IF EXISTS chk_payments_status;

ALTER TABLE payments
    ADD CONSTRAINT chk_payments_status CHECK (status IN ('PENDING', 'COMPLETED', 'FAILED', 'REFUNDED', 'CANCELLED')),
    ADD COLUMN IF NOT EXISTS provider VARCHAR(16) NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS payment_transactions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID         NOT NULL,
    provider        VARCHAR(16)  NOT NULL,
    external_id     VARCHAR(255) NOT NULL,
    paydoc_id       BIGINT,
    amount_tiyin    BIGINT       NOT NULL,
    state           INTEGER      NOT NULL,
    create_time_ms  BIGINT       NOT NULL DEFAULT 0,
    perform_time_ms BIGINT       NOT NULL DEFAULT 0,
    cancel_time_ms  BIGINT       NOT NULL DEFAULT 0,
    cancel_reason   INTEGER,
    fiscal_data     JSONB,
    raw_account     JSONB,
    note            VARCHAR(255),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_payment_tx_amount_positive CHECK (amount_tiyin > 0),
    CONSTRAINT uq_payment_tx_provider_external_id UNIQUE (provider, external_id)
);

CREATE INDEX IF NOT EXISTS idx_payment_tx_order_state
    ON payment_transactions (order_id, state);

CREATE INDEX IF NOT EXISTS idx_payment_tx_provider_create_time
    ON payment_transactions (provider, create_time_ms);

CREATE TABLE IF NOT EXISTS payme_keys (
    id              INTEGER PRIMARY KEY DEFAULT 1,
    key_value       TEXT        NOT NULL,
    env_fingerprint VARCHAR(64) NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS payme_keys;
DROP TABLE IF EXISTS payment_transactions;

ALTER TABLE payments
    DROP COLUMN IF EXISTS provider,
    DROP CONSTRAINT IF EXISTS chk_payments_status;

ALTER TABLE payments
    ADD CONSTRAINT chk_payments_status CHECK (status IN ('COMPLETED', 'FAILED', 'REFUNDED'));
-- +goose StatementEnd
