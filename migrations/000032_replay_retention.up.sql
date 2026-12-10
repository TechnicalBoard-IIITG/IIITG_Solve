BEGIN;

ALTER TABLE replay_sessions
 ADD COLUMN purge_started_at timestamptz,
 ADD COLUMN purged_at timestamptz,
 ADD CHECK (purged_at IS NULL OR purge_started_at IS NOT NULL);

CREATE INDEX replay_sessions_review_order ON replay_sessions(started_at DESC, id DESC)
 WHERE purge_started_at IS NULL;
CREATE INDEX replay_sessions_expiry_queue ON replay_sessions(purge_started_at, started_at, id)
 WHERE purged_at IS NULL;

CREATE TABLE replay_holds (
 session_id uuid PRIMARY KEY REFERENCES replay_sessions,
 placed_by uuid NOT NULL REFERENCES users,
 reason text NOT NULL CHECK (reason IN ('integrity_review', 'appeal', 'legal')),
 placed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE replay_checkpoints (
 session_id uuid NOT NULL REFERENCES replay_sessions,
 seq bigint NOT NULL CHECK(seq > 0),
 models bytea NOT NULL,
 recorded_bytes bigint NOT NULL CHECK(recorded_bytes > 0),
 incomplete boolean NOT NULL,
 PRIMARY KEY(session_id,seq)
);

CREATE OR REPLACE VIEW replay_checks AS SELECT l.submission_id,l.session_id,l.last_ack,m.seq AS marker_seq,
 rs.incomplete,s.source_sha256,m.source_digest AS reconstructed_sha256,
 CASE WHEN rs.purge_started_at IS NOT NULL THEN 'expired'
 WHEN rs.version_id<>coalesce(s.submitted_version,s.version_id) THEN 'version_changed'
 WHEN m.seq IS NULL THEN 'pending' WHEN m.source_digest IS NULL THEN 'incomplete'
 WHEN m.model=s.language AND m.source_digest=s.source_sha256 THEN 'match' ELSE 'mismatch' END AS status
 FROM submission_replays l JOIN submissions s ON s.id=l.submission_id JOIN replay_sessions rs ON rs.id=l.session_id
 LEFT JOIN replay_markers m ON m.session_id=l.session_id AND m.attempt=s.idempotency_key;

COMMIT;
