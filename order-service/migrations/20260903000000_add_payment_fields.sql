-- +goose Up
-- +goose StatementBegin
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS payment_method   VARCHAR(20)  NOT NULL DEFAULT 'CASH',
    ADD COLUMN IF NOT EXISTS payment_status   VARCHAR(20)  NOT NULL DEFAULT 'UNPAID',
    ADD COLUMN IF NOT EXISTS payment_provider VARCHAR(16)  NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS payment_ref      VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS paid_at          TIMESTAMPTZ;

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS ikpu         VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS package_code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS vat_percent  INT         NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE order_items
    DROP COLUMN IF EXISTS vat_percent,
    DROP COLUMN IF EXISTS package_code,
    DROP COLUMN IF EXISTS ikpu;

ALTER TABLE orders
    DROP COLUMN IF EXISTS paid_at,
    DROP COLUMN IF EXISTS payment_ref,
    DROP COLUMN IF EXISTS payment_provider,
    DROP COLUMN IF EXISTS payment_status,
    DROP COLUMN IF EXISTS payment_method;
-- +goose StatementEnd
