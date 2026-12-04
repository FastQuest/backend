-- +goose Up
-- +goose StatementBegin
ALTER TABLE classroom_invitation
    ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE classroom_invitation
    ADD COLUMN email TEXT;

ALTER TABLE classroom_invitation
    ADD COLUMN token_hash TEXT;

CREATE UNIQUE INDEX idx_classroom_invitation_token_hash
    ON classroom_invitation(token_hash);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_classroom_invitation_token_hash;

ALTER TABLE classroom_invitation
    ALTER COLUMN user_id SET NOT NULL;

ALTER TABLE classroom_invitation
    DROP COLUMN email,
    DROP COLUMN token_hash;
-- +goose StatementEnd
