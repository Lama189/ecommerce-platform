-- +goose Up
-- +goose StatementBegin
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS trace_context JSONB;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE outbox_events DROP COLUMN IF EXISTS trace_context;
-- +goose StatementEnd
