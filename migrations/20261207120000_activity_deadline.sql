-- +goose Up
-- +goose StatementBegin
ALTER TABLE classroom_activity
    ADD COLUMN deadline_at TIMESTAMP;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE classroom_activity
    DROP COLUMN IF EXISTS deadline_at;
-- +goose StatementEnd
