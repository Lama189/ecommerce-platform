-- +goose Up
-- +goose StatementBegin
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS ikpu VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS package_code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS vat_percent INT NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE products
    DROP COLUMN IF EXISTS vat_percent,
    DROP COLUMN IF EXISTS package_code,
    DROP COLUMN IF EXISTS ikpu;
-- +goose StatementEnd
