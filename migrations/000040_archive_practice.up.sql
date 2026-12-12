BEGIN;
CREATE VIEW archived_targets AS
 SELECT x.target_id,x.active_version,e.kind,e.division,e.local_date,e.opens_at,e.closes_at,x.position,v.title,v.digest
 FROM active_event_targets x JOIN event_operations e ON e.id=x.event_id
 JOIN problem_versions v ON v.id=x.active_version
 WHERE e.state='closed' AND e.closes_at<=now();

CREATE TABLE practice_submissions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),owner_id uuid NOT NULL REFERENCES users,
 target_id uuid NOT NULL,version_id uuid NOT NULL REFERENCES problem_approvals(version_id),
 language text NOT NULL CHECK(language IN ('cpp','python')), source_code text NOT NULL,
 received_at timestamptz NOT NULL DEFAULT now(),idempotency_key uuid NOT NULL,
 state text NOT NULL DEFAULT 'queued' CHECK(state IN ('queued','AC','WA','CE','RE','TLE','MLE','OLE','IE')),
 UNIQUE(owner_id,idempotency_key)
);
-- Keep the worker's durable lease and retry protocol for both kinds of work.
ALTER TABLE submission_outbox DROP CONSTRAINT submission_outbox_submission_id_fkey,
 ADD COLUMN practice_id uuid REFERENCES practice_submissions(id),
 ADD CHECK(practice_id IS NULL OR practice_id=submission_id),
 ADD COLUMN ranked_id uuid GENERATED ALWAYS AS
 (CASE WHEN practice_id IS NULL THEN submission_id END) STORED REFERENCES submissions(id);
CREATE INDEX judge_queue_priority ON submission_outbox((practice_id IS NOT NULL),available_at,submission_id);
CREATE INDEX practice_history ON practice_submissions(owner_id,received_at);
COMMIT;
