CREATE TABLE replay_batches (
 session_id uuid NOT NULL REFERENCES replay_sessions,first_seq bigint NOT NULL,last_seq bigint NOT NULL,
 previous_seq bigint NOT NULL, digest bytea NOT NULL CHECK(octet_length(digest)=32),
 object_key text NOT NULL, received_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(session_id,first_seq),CHECK(previous_seq<first_seq AND first_seq<=last_seq)
);
CREATE TABLE replay_markers (
 session_id uuid NOT NULL REFERENCES replay_sessions,attempt uuid NOT NULL,seq bigint NOT NULL,model text NOT NULL,
 source_digest bytea,PRIMARY KEY(session_id,attempt)
);
ALTER TABLE replay_sessions ADD COLUMN stored_bytes bigint NOT NULL DEFAULT 0;
