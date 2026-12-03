-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS products (
    id             UUID PRIMARY KEY      DEFAULT gen_random_uuid(),
    sku            VARCHAR(64)  NOT NULL UNIQUE,
    name           VARCHAR(255) NOT NULL,
    description    TEXT         NOT NULL DEFAULT '',
    price          BIGINT       NOT NULL,
    currency       VARCHAR(3)   NOT NULL DEFAULT 'USD',
    stock_quantity INT          NOT NULL DEFAULT 0,
    active         BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_products_price CHECK (price >= 0),
    CONSTRAINT chk_products_stock CHECK (stock_quantity >= 0)
);

CREATE TABLE IF NOT EXISTS stock_reservations (
    id         UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    order_id   UUID        NOT NULL,
    product_id UUID        NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    quantity   INT         NOT NULL,
    status     VARCHAR(16) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_stock_reservations_qty CHECK (quantity > 0),
    CONSTRAINT chk_stock_reservations_status CHECK (status IN ('RESERVED', 'CONFIRMED', 'RELEASED')),
    CONSTRAINT uq_stock_reservations_order_product UNIQUE (order_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_stock_reservations_order_id ON stock_reservations(order_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS stock_reservations;
DROP TABLE IF EXISTS products;
-- +goose StatementEnd
