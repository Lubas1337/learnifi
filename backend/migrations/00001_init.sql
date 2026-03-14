-- +goose Up
CREATE TABLE IF NOT EXISTS schema_version (
    id         SERIAL PRIMARY KEY,
    version    TEXT        NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS schema_version;
