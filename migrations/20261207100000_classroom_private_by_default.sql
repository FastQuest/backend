-- +goose Up
-- +goose StatementBegin
ALTER TABLE classroom
    ADD COLUMN is_private BOOLEAN NOT NULL DEFAULT TRUE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE classroom DROP COLUMN IF EXISTS is_private;
-- +goose StatementEnd
