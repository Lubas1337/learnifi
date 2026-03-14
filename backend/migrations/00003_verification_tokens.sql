-- +goose Up
CREATE TABLE IF NOT EXISTS verification_tokens (
    id         UUID PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token      TEXT NOT NULL UNIQUE,
    type       VARCHAR(30) NOT NULL,
    used       BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_verification_tokens_token_type ON verification_tokens (token, type) WHERE used = FALSE;
CREATE INDEX idx_verification_tokens_expires ON verification_tokens (expires_at);

-- +goose Down
DROP TABLE IF EXISTS verification_tokens;
