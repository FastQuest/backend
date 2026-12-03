-- +goose Up
-- +goose StatementBegin
CREATE TABLE classroom_invitation (
    id SERIAL PRIMARY KEY,
    classroom_id INT NOT NULL REFERENCES classroom(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id),
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    revoked_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_classroom_invitation_user_expiry
    ON classroom_invitation(user_id, expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_classroom_invitation_user_expiry;
DROP TABLE IF EXISTS classroom_invitation;
-- +goose StatementEnd
