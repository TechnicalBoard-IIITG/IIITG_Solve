CREATE TABLE replay_sessions (
 id uuid PRIMARY KEY, owner_id uuid NOT NULL REFERENCES users, target_id uuid NOT NULL,
 version_id uuid NOT NULL REFERENCES problem_approvals(version_id),
 notice_version integer NOT NULL CHECK(notice_version=1),
 started_at timestamptz NOT NULL DEFAULT now(), last_seq bigint NOT NULL DEFAULT 0,
 incomplete boolean NOT NULL DEFAULT false, models bytea NOT NULL DEFAULT convert_to('{}','UTF8'),
 UNIQUE(id,owner_id,target_id)
);
