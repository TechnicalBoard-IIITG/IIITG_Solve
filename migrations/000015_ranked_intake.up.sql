BEGIN;
ALTER TABLE daily_assignments ADD UNIQUE(event_id,version_id);
ALTER TABLE submission_sources ADD UNIQUE(id,owner_id);
CREATE TABLE submissions (
 id uuid PRIMARY KEY,
 owner_id uuid NOT NULL,
 membership_month date NOT NULL,
 event_id uuid NOT NULL,
 version_id uuid NOT NULL,
 language text NOT NULL CHECK(language IN ('cpp','python')),
 received_at timestamptz NOT NULL,
 idempotency_key uuid NOT NULL,
 request_digest bytea NOT NULL CHECK(octet_length(request_digest)=32),
 source_sha256 bytea NOT NULL CHECK(octet_length(source_sha256)=32),
 state text NOT NULL DEFAULT 'queued' CHECK(state='queued'),
 UNIQUE(owner_id,idempotency_key),
 FOREIGN KEY(id,owner_id) REFERENCES submission_sources(id,owner_id),
 FOREIGN KEY(owner_id,membership_month) REFERENCES memberships(user_id,month),
 FOREIGN KEY(event_id,version_id) REFERENCES daily_assignments(event_id,version_id)
);
CREATE TABLE submission_outbox (
 submission_id uuid PRIMARY KEY REFERENCES submissions,
 available_at timestamptz NOT NULL DEFAULT now()
);
COMMIT;
