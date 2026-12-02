-- +goose Up
-- +goose StatementBegin
CREATE UNIQUE INDEX idx_submission_user_activity
    ON submission(user_id, activity_id)
    WHERE activity_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_submission_user_activity;
-- +goose StatementEnd
