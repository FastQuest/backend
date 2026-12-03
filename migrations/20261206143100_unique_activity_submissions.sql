-- +goose Up
-- +goose StatementBegin
ALTER TABLE submission
    ADD COLUMN activity_submission_locked BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX idx_submission_user_activity
    ON submission(user_id, activity_id)
    WHERE activity_id IS NOT NULL AND activity_submission_locked;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_submission_user_activity;
ALTER TABLE submission DROP COLUMN IF EXISTS activity_submission_locked;
-- +goose StatementEnd
