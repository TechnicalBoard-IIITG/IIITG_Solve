BEGIN;
CREATE OR REPLACE VIEW approved_problem_pool AS
 SELECT DISTINCT ON (v.draft_id) v.* FROM problem_versions v JOIN problem_approvals a ON a.version_id=v.id
 ORDER BY v.draft_id,v.revision DESC;
DROP TABLE contest_slots,contests,contest_policies;
COMMIT;
