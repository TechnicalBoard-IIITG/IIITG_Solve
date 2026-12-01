BEGIN;
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL UNIQUE CHECK (email = lower(email) AND email ~ '^[^@[:space:]]+@iiitg[.]ac[.]in$'),
    verified_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE otp_challenges (
    email text PRIMARY KEY,
    browser_digest bytea NOT NULL,
    code_digest bytea NOT NULL,
    issued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0)
);
CREATE INDEX otp_expiry ON otp_challenges(expires_at);
CREATE TABLE sessions (
    token_digest bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users,
    expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user ON sessions(user_id);
COMMIT;
