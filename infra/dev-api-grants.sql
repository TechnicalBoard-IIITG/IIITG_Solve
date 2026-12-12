-- For deployment use beta/grants.sql, which skips all development logins and prize grants.
BEGIN;
\if :{?closed_beta}
\else
DO $$ BEGIN
 IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='iiitgsolve_api') THEN
  CREATE ROLE iiitgsolve_api LOGIN PASSWORD 'api-development-only';
 END IF;
END $$;
\endif
GRANT USAGE ON SCHEMA public TO iiitgsolve_api;
GRANT SELECT ON users, student_roster, roster_years, divisions, memberships, sessions,
 roles, role_permissions, permissions, user_roles, problem_drafts, draft_reviews, submission_sources TO iiitgsolve_api;
GRANT INSERT ON users, memberships, sessions, problem_drafts, draft_reviews TO iiitgsolve_api;
GRANT UPDATE(verified_at) ON users, student_roster TO iiitgsolve_api;
GRANT SELECT, INSERT, UPDATE, DELETE ON otp_challenges TO iiitgsolve_api;
GRANT DELETE, UPDATE(expires_at) ON sessions TO iiitgsolve_api;
GRANT SELECT, INSERT ON audit_logs TO iiitgsolve_api;
GRANT SELECT, INSERT, UPDATE(state,reviewer_id) ON role_changes TO iiitgsolve_api;
GRANT INSERT, DELETE ON user_roles TO iiitgsolve_api;
GRANT SELECT ON draft_conflicts TO iiitgsolve_api;
GRANT SELECT, INSERT ON problem_versions, problem_validations, problem_approvals TO iiitgsolve_api;
GRANT SELECT ON approved_problem_pool TO iiitgsolve_api;
\if :{?closed_beta}
\else
DO $$ BEGIN
 IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='iiitgsolve_scheduler') THEN
  CREATE ROLE iiitgsolve_scheduler LOGIN PASSWORD 'scheduler-development-only';
 END IF;
END $$;
\endif
GRANT EXECUTE ON FUNCTION daily_plan(),daily_release() TO iiitgsolve_scheduler;
GRANT SELECT ON daily_events,daily_policies,daily_assignments,daily_alerts,daily_reserves TO iiitgsolve_api;
GRANT INSERT ON daily_assignments,daily_reserves TO iiitgsolve_api;
GRANT UPDATE(state) ON daily_events TO iiitgsolve_api;
GRANT UPDATE(resolved_at) ON daily_alerts TO iiitgsolve_api;
GRANT SELECT, INSERT ON submissions TO iiitgsolve_api;
GRANT INSERT ON submission_sources, submission_outbox TO iiitgsolve_api;
\if :{?closed_beta}
\else
DO $$ BEGIN
 IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='iiitgsolve_worker') THEN
  CREATE ROLE iiitgsolve_worker LOGIN PASSWORD 'worker-development-only';
 END IF;
END $$;
\endif
GRANT USAGE ON SCHEMA public TO iiitgsolve_worker;
GRANT SELECT,DELETE,UPDATE ON submission_outbox TO iiitgsolve_worker;
GRANT SELECT(id,version_id,language),UPDATE(state) ON submissions TO iiitgsolve_worker;
GRANT SELECT(id,source_code) ON submission_sources TO iiitgsolve_worker;
GRANT SELECT(id,digest) ON problem_versions TO iiitgsolve_worker;
GRANT SELECT ON score_ledger TO iiitgsolve_api;
GRANT SELECT ON contest_policies,contests,contest_slots TO iiitgsolve_api;
GRANT INSERT ON contests,contest_slots TO iiitgsolve_api;
GRANT SELECT,INSERT ON contest_registrations TO iiitgsolve_api;
GRANT UPDATE(closes_at) ON contests TO iiitgsolve_api;
GRANT SELECT,INSERT,UPDATE(answer,answered_by) ON contest_questions TO iiitgsolve_api;
GRANT SELECT ON contest_standings,contest_solve_scores TO iiitgsolve_api;
GRANT SELECT ON event_operations,event_targets,event_incidents TO iiitgsolve_api;
GRANT INSERT ON event_incidents TO iiitgsolve_api;
GRANT UPDATE(incident_state,revision,closes_at) ON daily_events,contests TO iiitgsolve_api;
GRANT SELECT ON daily_net_scores TO iiitgsolve_api;
GRANT EXECUTE ON FUNCTION cancel_event_awards(uuid) TO iiitgsolve_api;
GRANT EXECUTE ON FUNCTION lock_judging_event(uuid) TO iiitgsolve_worker;
GRANT SELECT ON target_corrections,active_event_targets TO iiitgsolve_api;
GRANT INSERT ON target_corrections TO iiitgsolve_api;
GRANT SELECT(evaluation_version) ON submissions TO iiitgsolve_worker;
GRANT SELECT(generation) ON submissions TO iiitgsolve_worker;
GRANT EXECUTE ON FUNCTION queue_event_rejudge(uuid,uuid) TO iiitgsolve_api;
GRANT INSERT ON daily_policies,contest_policies TO iiitgsolve_api;
GRANT SELECT,INSERT ON replay_sessions TO iiitgsolve_api;
GRANT SELECT,INSERT ON replay_batches,replay_markers TO iiitgsolve_api;
GRANT UPDATE(last_seq,models,incomplete,stored_bytes) ON replay_sessions TO iiitgsolve_api;
GRANT INSERT ON submission_replays TO iiitgsolve_api;
GRANT SELECT ON replay_checks TO iiitgsolve_api;
GRANT SELECT, INSERT ON replay_checkpoints TO iiitgsolve_api;
GRANT SELECT, INSERT, DELETE ON replay_holds TO iiitgsolve_api;
GRANT SELECT ON replay_sessions, replay_holds, event_targets, event_operations TO iiitgsolve_scheduler;
GRANT UPDATE(purge_started_at,purged_at,models,stored_bytes) ON replay_sessions TO iiitgsolve_scheduler;
GRANT SELECT(session_id), DELETE ON replay_batches,replay_markers,replay_checkpoints TO iiitgsolve_scheduler;
GRANT INSERT ON audit_logs TO iiitgsolve_scheduler;
GRANT SELECT,INSERT,UPDATE(state) ON integrity_cases TO iiitgsolve_api;
GRANT SELECT,INSERT ON integrity_entries TO iiitgsolve_api;
GRANT SELECT ON championship_net,championship_awards TO iiitgsolve_api;
GRANT SELECT,INSERT ON championship_snapshots TO iiitgsolve_api;
GRANT EXECUTE ON FUNCTION lock_championship_inputs() TO iiitgsolve_api;
\if :{?closed_beta}
REVOKE ALL ON rehearsal_allocations,finalist_reviews,rehearsal_approvals,rehearsal_payouts FROM iiitgsolve_api;
REVOKE EXECUTE ON FUNCTION lock_rehearsal_policy() FROM iiitgsolve_api;
\else
GRANT SELECT ON rehearsal_allocations TO iiitgsolve_api;
GRANT SELECT,INSERT ON finalist_reviews,rehearsal_approvals,rehearsal_payouts TO iiitgsolve_api;
GRANT EXECUTE ON FUNCTION lock_rehearsal_policy() TO iiitgsolve_api;
\endif
GRANT SELECT,INSERT ON announcements TO iiitgsolve_api;
GRANT SELECT ON archived_targets TO iiitgsolve_api;
GRANT SELECT,INSERT ON practice_submissions TO iiitgsolve_api;
GRANT SELECT(submission_id,practice_id,available_at,lease_until,attempts) ON submission_outbox TO iiitgsolve_api;
GRANT SELECT(id,version_id,language,source_code),UPDATE(state) ON practice_submissions TO iiitgsolve_worker;
GRANT SELECT,UPDATE(replay_failures,last_replay_failure) ON operational_health TO iiitgsolve_api;
GRANT UPDATE(worker_seen,worker_mode) ON operational_health TO iiitgsolve_worker;
GRANT UPDATE(scheduler_seen,scheduler_ok) ON operational_health TO iiitgsolve_scheduler;
GRANT SELECT ON judge_queue_wait TO iiitgsolve_api;
COMMIT;
