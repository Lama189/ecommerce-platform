-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS payments (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id           UUID        NOT NULL UNIQUE,
    amount             BIGINT      NOT NULL,
    currency           VARCHAR(3)  NOT NULL,
    status             VARCHAR(32) NOT NULL,
    provider_reference VARCHAR(255) NOT NULL DEFAULT '',
    failure_reason     VARCHAR(500) NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_payments_amount_positive CHECK (amount > 0),
    CONSTRAINT chk_payments_status CHECK (status IN ('COMPLETED', 'FAILED', 'REFUNDED'))
);

CREATE TABLE IF NOT EXISTS ledger_entries (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID        NOT NULL,
    payment_id     UUID        NOT NULL REFERENCES payments(id) ON DELETE RESTRICT,
    account        VARCHAR(32) NOT NULL,
    entry_type     VARCHAR(16) NOT NULL,
    amount         BIGINT      NOT NULL,
    currency       VARCHAR(3)  NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_ledger_entries_amount_positive CHECK (amount > 0),
    CONSTRAINT chk_ledger_entries_account CHECK (account IN ('GATEWAY_CLEARING', 'MERCHANT_REVENUE')),
    CONSTRAINT chk_ledger_entries_type CHECK (entry_type IN ('DEBIT', 'CREDIT'))
);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_transaction_id ON ledger_entries(transaction_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_payment_id ON ledger_entries(payment_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_account ON ledger_entries(account);

CREATE TABLE IF NOT EXISTS outbox_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type VARCHAR(64) NOT NULL,
    aggregate_id   UUID        NOT NULL,
    event_type     VARCHAR(64) NOT NULL,
    payload        JSONB       NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at   TIMESTAMPTZ,
    locked_until   TIMESTAMPTZ,
    locked_by      VARCHAR(64),
    retry_count    INT         NOT NULL DEFAULT 0,
    last_error     TEXT
);

CREATE INDEX IF NOT EXISTS idx_payment_outbox_unprocessed
    ON outbox_events(created_at ASC) INCLUDE (locked_until) WHERE processed_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_payment_outbox_processed
    ON outbox_events(processed_at ASC) WHERE processed_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS processed_commands (
    command_id   UUID PRIMARY KEY,
    saga_id      UUID        NOT NULL,
    command_name VARCHAR(64) NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_processed_commands_saga ON processed_commands(saga_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS processed_commands;
DROP TABLE IF EXISTS outbox_events;
DROP TABLE IF EXISTS ledger_entries;
DROP TABLE IF EXISTS payments;
-- +goose StatementEnd
