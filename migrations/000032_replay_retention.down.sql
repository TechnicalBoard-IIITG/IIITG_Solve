BEGIN;

CREATE OR REPLACE VIEW replay_checks AS SELECT l.submission_id,l.session_id,l.last_ack,m.seq AS marker_seq,
 rs.incomplete,s.source_sha256,m.source_digest AS reconstructed_sha256,
 CASE WHEN rs.version_id<>coalesce(s.submitted_version,s.version_id) THEN 'version_changed'
 WHEN m.seq IS NULL THEN 'pending' WHEN m.source_digest IS NULL THEN 'incomplete'
 WHEN m.model=s.language AND m.source_digest=s.source_sha256 THEN 'match' ELSE 'mismatch' END AS status
 FROM submission_replays l JOIN submissions s ON s.id=l.submission_id JOIN replay_sessions rs ON rs.id=l.session_id
 LEFT JOIN replay_markers m ON m.session_id=l.session_id AND m.attempt=s.idempotency_key;

DROP TABLE replay_checkpoints,replay_holds;
DROP INDEX replay_sessions_expiry_queue,replay_sessions_review_order;
ALTER TABLE replay_sessions DROP COLUMN purged_at, DROP COLUMN purge_started_at;

COMMIT;
