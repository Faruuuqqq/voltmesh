-- +goose Up
CREATE TABLE auth_sessions(
 id text PRIMARY KEY,email text NOT NULL REFERENCES users(email) ON DELETE CASCADE,
 refresh_digest bytea NOT NULL UNIQUE, expires timestamptz NOT NULL, revoked timestamptz,
 created timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX auth_sessions_expiry ON auth_sessions(expires);
-- +goose Down
DROP TABLE auth_sessions;
