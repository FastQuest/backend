-- +goose Up
-- +goose StatementBegin
CREATE TABLE classroom_collaborator (
    id SERIAL PRIMARY KEY,
    classroom_id INT NOT NULL REFERENCES classroom(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (classroom_id, user_id)
);

CREATE INDEX idx_classroom_collaborator_user_status
    ON classroom_collaborator(user_id, status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_classroom_collaborator_user_status;
DROP TABLE IF EXISTS classroom_collaborator;
-- +goose StatementEnd
