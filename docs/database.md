# IIITGSolve — Database Design

Version: 1.0 draft | PostgreSQL | Companion: requirements.md, architecture.md, roadmap.md

## 1. Conventions
This is a logical schema and migration specification, not an executable migration. UUID primary keys unless noted; all instants use timestamptz, local competition dates use date, months use first day of month (date). Monetary amounts use integer paise (INR), scores use integer points. Use explicit foreign keys, NOT NULL for required fields, CHECK constraints for enums and nonnegative values, and unique constraints for idempotency. Use generated UUIDs and database receipt timestamps. Sensitive data must not be exposed through generic serializers. Tables below omit ordinary created_at/updated_at where obvious.

## 2. Entity relationships
```mermaid
erDiagram
 USERS ||--o{ MEMBERSHIPS : has
 DIVISIONS ||--o{ MEMBERSHIPS : assigns
 CHAMPIONSHIPS ||--o{ MEMBERSHIPS : locks
 PROBLEMS ||--o{ PROBLEM_VERSIONS : versions
 PROBLEM_VERSIONS ||--o{ TEST_CASES : owns
 CHAMPIONSHIPS ||--o{ EVENTS : contains
 EVENTS ||--o{ EVENT_PROBLEMS : includes
 PROBLEM_VERSIONS ||--o{ EVENT_PROBLEMS : assigned
 EVENTS ||--o{ PARTICIPANTS : registers
 USERS ||--o{ PARTICIPANTS : joins
 PARTICIPANTS ||--o{ SUBMISSIONS : submits
 EVENT_PROBLEMS ||--o{ SUBMISSIONS : targets
 SUBMISSIONS ||--o{ EVALUATIONS : judged
 PARTICIPANTS ||--o{ SOLVES : earns
 EVENT_PROBLEMS ||--o{ SOLVES : solved
 SOLVES ||--o{ SCORE_EVENTS : changes
 PARTICIPANTS ||--o{ REPLAY_SESSIONS : records
 REPLAY_SESSIONS ||--o{ REPLAY_CHUNKS : contains
 SUBMISSIONS ||--o{ INTEGRITY_FLAGS : flags
 CHAMPIONSHIPS ||--o{ PRIZES : awards
```

## 3. Identity and access
Migrations 000001–000004 implement divisions, verified email identities, OTP challenges, hashed sessions, the operator-managed roster, effective-month study years and monthly memberships. A successful verification deletes its challenge. Logout or roster deactivation deletes sessions. Memberships currently use a Kolkata month date as their competition key until championship records are introduced. The tables below describe the broader design.

| Table | Columns and key constraints |
|---|---|
| users | id PK, email UNIQUE (normalised), display_name, status, verified_at, last_login_at; exact institutional domain enforced at authentication |
| identities | id PK, user_id FK, issuer, subject, UNIQUE(issuer,subject); do not automatically merge unverified identities |
| student_roster | id PK, email UNIQUE, roll_number UNIQUE, admission_year, active, verified_by FK users, verified_at; restricted visibility |
| divisions | id PK, code UNIQUE (`junior`, `senior`), name |
| roles | id PK, name UNIQUE |
| permissions | id PK, code UNIQUE |
| role_permissions | role_id FK, permission_id FK, composite PK |
| user_roles | user_id FK, role_id FK, granted_by FK, granted_at, composite PK |
| sessions | id PK, user_id FK, token_digest UNIQUE, expires_at, revoked_at; store digest not raw token |
| otp_challenges | id PK, email, code_digest, expires_at, consumed_at, attempts; purge expired records |
| memberships | id PK, championship_id FK, user_id FK, division_id FK, eligibility_status, roster_id FK, UNIQUE(championship_id,user_id); lock division for the month |

## 4. Policies and competition schedule
Migrations 000010–000014 implement versioned daily policies, division/date slots, weighted candidate selection, pinned assignments, emergency inventory, shortage alerts and publication transitions. An active policy or one pinned to a slot cannot be edited in place. The assignment table is unique by event and by stable problem draft, including across revisions and divisions. A dedicated scheduler login can invoke only the current-clock planning and release entry points. The broader championship and contest model below is planned.

| Table | Columns and constraints |
|---|---|
| policy_versions | id PK, version UNIQUE, scoring_json, integrity_json, schedule_json, effective_from, approved_by FK, checksum; immutable after activation |
| championships | id PK, month UNIQUE, policy_id FK, state, starts_at, ends_at, closed_at; month is first day in IST, ends_at > starts_at |
| events | id PK, championship_id FK, division_id FK, policy_id FK, kind (`potd`,`contest`), local_date, slot_no default 1, title, opens_at, closes_at, state, published_at, UNIQUE(division_id,kind,local_date,slot_no); POTD slot_no=1; close > open |
| event_problems | id PK, event_id FK, problem_version_id FK, ordinal, max_points, UNIQUE(event_id,ordinal), UNIQUE(event_id,problem_version_id); max_points > 0 |
| selection_records | id PK, event_id FK, event_problem_id FK UNIQUE, selection_method, candidate_count, algorithm_version, selected_at, actor_id nullable FK, reason; protect future selection details |
| participants | id PK, event_id FK, user_id FK, membership_id FK, rules_accepted_at, registration_at, status, UNIQUE(event_id,user_id); service/DB trigger validates matching membership month and division |
| event_actions | id PK, event_id FK, action, prior_state_json, next_state_json, reason, actor_id FK, occurred_at |
| clarifications | id PK, event_id FK, author_id FK, body, published_at |

Store schedule versions and exact event deadlines, never derive an old deadline from current configuration. Cancelling a published event preserves its row and records reversals. Scheduling uses advisory locks plus unique indexes. Event/problem rows may be reserved ahead of release; candidate selection excludes exposed versions and relevant reservations in one transaction. Allow explicit approved reuse only under published policy; use problem ID (not version ID) when checking prior exposure.

## 5. Private problem bank
Migration 000009 uses the existing draft ID as the stable problem identity. Each revision stores its metadata, number and package digest in PostgreSQL. The immutable object holds the statement, templates, wrappers, limits, cases, reference and oracle sources and binaries, and editorial. A passing validation and a distinct reviewer are database prerequisites for approval. The scheduler's `approved_problem_pool` view returns the highest approved revision per draft. API grants permit inserts and reads. Corrections create a new revision.

| Table | Columns and constraints |
|---|---|
| problems | id PK, slug UNIQUE, author_id FK, origin/provenance, retired_at |
| problem_versions | id PK, problem_id FK, version_no, title, statement_md, constraints_md, difficulty, interface_kind, signature_json, time_limit_ms, memory_limit_kb, output_limit_bytes, state, created_by FK, approved_at, UNIQUE(problem_id,version_no) |
| topics | id PK, slug UNIQUE, name |
| version_topics | version_id FK, topic_id FK, composite PK |
| division_topics | division_id FK, topic_id FK, policy_id FK, composite PK |
| version_divisions | version_id FK, division_id FK, composite PK |
| test_cases | id PK, version_id FK, ordinal, visibility, input_object_key, expected_object_key, digest, weight, UNIQUE(version_id,ordinal) |
| language_templates | id PK, version_id FK, language, starter_code, private_wrapper_key, UNIQUE(version_id,language) |
| reference_solutions | id PK, version_id FK, language, kind (reference/brute_force), private_object_key, digest |
| problem_validations | id PK, version_id FK, seed, checks_json, status, report_key, finished_at |
| problem_reviews | id PK, version_id FK, reviewer_id FK, decision, notes, decided_at |
| editorials | id PK, version_id FK UNIQUE, body_md, author_id FK; exposure authorised only after relevant event deadline |

Published versions, tests and wrappers cannot mutate in place. For correction create new version, record explicit event revision and rejudge; preserve original version referenced by each evaluation. Require independent approval and successful validation before publication. Keep hidden test paths and signed access restricted to judge/setter roles.

## 6. Submission and judge schema

Migration 000015 implements daily ranked intake. Each submission references the authenticated owner?s source and monthly membership, and the exact event/version assignment. One transaction creates the source, receipt and unique submission_outbox row. The database transaction start time determines eligibility within the half-open event window. The API can insert receipts and queue entries. Migration 000016 adds fenced leases, attempt counts, case checkpoints and remote execution tokens. The worker removes the queue entry and writes the final verdict in one transaction. Versioned rejudging and historical evaluation records below are planned.
| Table | Columns and constraints |
|---|---|
| submissions | id PK, participant_id FK, event_problem_id FK, submitted_version_id FK, language, source_code (bounded), source_sha256, received_at, idempotency_key, request_digest, replay_session_id nullable FK, replay_last_seq nullable, state, active_evaluation_id nullable FK; UNIQUE(participant_id,idempotency_key) |
| evaluations | id PK, submission_id FK, version_id FK, generation, verdict, runtime_ms, memory_kb, bounded_public_result_json, private_result_key, started_at, completed_at, UNIQUE(submission_id,generation) |
| judge_jobs | id PK, evaluation_id FK UNIQUE, status, attempts, lease_until, next_attempt_at, provider_job_id, last_error_code |
| runs | id PK, participant_id FK, event_problem_id FK, language, source_code, bounded_custom_input, result_json, created_at, expires_at; no score |
| outbox | id PK, event_type, aggregate_id, payload_json, available_at, lease_until, attempts, processed_at, dedupe_key UNIQUE |

Submission participant and event problem must belong to same event, verified via composite FKs or constraint triggers. Server receipt instant must be within effective event window and event open; validate in the accepting transaction using event row lock. Rejudge evaluations may complete after deadline. Active evaluation belongs to the same submission; enforce composite FK. Rejudge job generations immutable; only current requested generation may replace active result. Use bounded retry/backoff for internal errors; no wrong-attempt penalty for IE/CE. Never return hidden test input/output or private compiler wrapper to student.

Migrations 000019 through 000024 add Sunday contest policies, four pinned slots, rule acknowledgements, questions and contest awards. Ranked receipts reference exactly one daily assignment or contest slot. A contest award is unique per student and slot. Penalty uses the earliest accepted receipt and the wrong attempts submitted before it, even when verdicts arrive in a different order. Compilation and judge errors contribute zero. Monthly totals union daily and contest awards. Future schedule views forecast division without freezing next month's membership.

Migrations 000025 through 000028 retain event incident revisions, score adjustments, approved target corrections and verdict history. The receipt preserves the version the student saw. Each rejudge advances its generation and clears the preceding lease and remote token. The worker finalizes against both generation and lease. The original award and its compensating entries remain available after reversal or restoration.

Migrations 000029 through 000031 store notice acceptance, target ownership, sequence boundaries, private gzip object references, and bounded reconstruction state for each language. Batch metadata and submit markers commit together before acknowledgement. A sequence gap clears the model baseline until a snapshot restores it. The replay check view joins by session and submission attempt key and reports pending, incomplete, match, mismatch or version change. The session gap flag remains visible even when a later snapshot matches.

Migration 000032 adds periodic reconstruction checkpoints and one active evidence hold per session. Hold changes and purge claims serialize on the replay session row. Expiry marks the replay unavailable before removing all object versions under its prefix. After deletion, one transaction clears cached models, removes batch, checkpoint and marker rows, and records the purge. A tombstone preserves the submission link, and the check view reports expired evidence.

## 7. Scores, standings and prizes

Migrations 000017?000018 implement the daily scoring portion. A verdict transition to AC updates the earliest accepted receipt in `daily_solves` and inserts a single `score_ledger` entry for the student and event in the worker transaction. Concurrent ACs share the same unique keys. An earlier receipt judged later can replace the first-solve reference. The award retains the event?s division, scheduled month and pinned policy points. Migration 000018 also scores existing accepted submissions from open or closed events. Only the scoring function writes the ledger under the runtime grants. Standings sum the ledger and assign shared ranks before applying the display order. The broader contest, adjustment and finalization schema is planned.

| Table | Columns and constraints |
|---|---|
| solves | id PK, participant_id FK, event_problem_id FK, first_accepted_submission_id FK nullable, awarded_points, penalty_minutes, status, revision, UNIQUE(participant_id,event_problem_id) |
| score_events | id PK, solve_id FK, evaluation_id nullable FK, delta_points, reason, revision, actor_id nullable FK, occurred_at, UNIQUE(solve_id,revision); append-only |
| standings_snapshots | id PK, championship_id FK, division_id FK, version, status, created_at, UNIQUE(championship_id,division_id,version) |
| standings_rows | snapshot_id FK, user_id FK, rank, points, contest_points, solved_count, penalty_minutes, eligibility_status, composite PK(snapshot_id,user_id) |
| prize_policies | id PK, championship_id FK, division_id FK, rank_from, rank_to, amount_paise, currency default INR, funding_status, UNIQUE(championship_id,division_id,rank_from); validate nonoverlapping ranges |
| prizes | id PK, championship_id FK, division_id FK, user_id FK, snapshot_id FK, amount_paise, status, payout_reference nullable, paid_at nullable; UNIQUE(championship_id,division_id,user_id) |
| prize_approvals | id PK, prize_id FK, approver_id FK, decision, reason, decided_at, UNIQUE(prize_id,approver_id) |
| competition_conflicts | id PK, user_id FK, event_id FK, conflict_type, recorded_by FK, UNIQUE(user_id,event_id,conflict_type) |

Canonical score = sum ledger deltas joined to eligible membership. On first accepted evaluation lock solve row (upsert if absent), recompute earliest valid accepted submission and penalties from current evaluations, update projection and append delta in same transaction. Rejudging or disqualification produces compensating entries, not arbitrary point edits. Finalise only after pending evaluations and review cases resolved. Preserve original standings versions; rank ties using RANK() over points DESC, contest_points DESC, penalty_minutes ASC. A deterministic display order may use user ID only AFTER computing shared ranks, never to decide prize. Verify prize approvals by distinct nonconflicted authorised people and snapshot membership. Payment handled externally; retain only reference and status.

Illustrative canonical monthly standings query (provisional):
```sql
WITH totals AS (
  SELECT p.user_id, e.division_id,
         COALESCE(SUM(s.awarded_points),0) AS points,
         COALESCE(SUM(s.awarded_points) FILTER (WHERE e.kind='contest'),0) AS contest_points,
         COUNT(s.id) FILTER (WHERE s.status='valid') AS solved_count,
         COALESCE(SUM(s.penalty_minutes) FILTER (WHERE e.kind='contest' AND s.status='valid'),0) AS penalty
  FROM participants p JOIN events e ON e.id=p.event_id
  JOIN memberships m ON m.id=p.membership_id
  LEFT JOIN solves s ON s.participant_id=p.id
  WHERE e.championship_id=$1 AND m.eligibility_status='eligible'
    AND e.state <> 'cancelled' AND p.status='eligible'
  GROUP BY p.user_id,e.division_id
)
SELECT *, RANK() OVER (PARTITION BY division_id
  ORDER BY points DESC,contest_points DESC,penalty ASC) AS rank
FROM totals;
```
This uses transactional solve projections, which must reconcile to the ledger. Nonparticipants are omitted intentionally; adjust product policy if zero-participation users should appear.

## 8. Replay and integrity
| Table | Columns and constraints |
|---|---|
| replay_sessions | id PK, participant_id FK, event_problem_id FK, started_at, closed_at, policy_id FK, last_contiguous_seq, state, retention_until |
| replay_chunks | id PK, session_id FK, first_seq, last_seq, object_key, sha256, previous_digest, received_at, UNIQUE(session_id,first_seq), CHECK(last_seq >= first_seq); reject overlapping ranges via exclusion constraint or session lock |
| replay_snapshots | id PK, session_id FK, seq, object_key, source_sha256, language, UNIQUE(session_id,seq,language) |
| replay_checks | id PK, submission_id FK, session_id FK, status, reconstructed_sha256, detail_json, checked_at |
| integrity_flags | id PK, submission_id FK, kind, severity, evidence_json, algorithm_version, created_at, status |
| similarity_pairs | id PK, submission_a FK, submission_b FK, algorithm_version, similarity_score, evidence_key, CHECK(submission_a < submission_b), UNIQUE(submission_a,submission_b,algorithm_version) |
| integrity_cases | id PK, championship_id FK, user_id FK, status, opened_by FK, assigned_reviewer_id FK, reason, closed_at |
| case_flags | case_id FK, flag_id FK, composite PK |
| case_decisions | id PK, case_id FK, reviewer_id FK, decision, rationale, decided_at |
| appeals | id PK, case_id FK, user_id FK, statement, state, submitted_at, decided_at, reviewer_id FK nullable, decision_reason |
| evidence_holds | id PK, case_id FK, session_id FK, placed_at, released_at, reason |

Replay source is private. Verify ownership of sessions and submissions and matching event/problem. Use bounded chunks and asynchronous reconstruction; retain explicit gaps. Upload object under unique immutable key, verify digest and commit metadata before ack; reconcile orphan objects after failed transaction. Retention worker locks session and checks active holds before deleting; audit access, deletion and hold actions. Do not store unrelated browser/system contents. Flags do not change eligibility directly; a reviewed decision and authorised score adjustment do.

## 9. Admin, notification and audit
Migrations 000005–000008 implement role grants, private draft and source ownership, role-change decisions, and append-only audit access for the API login. The draft conflict view derives distinct users from committed access records. When events acquire problem versions in later steps, their assignments must retain the draft relationship for prize checks. Submission intake will supply the owner of each source from the authenticated session.

| Table | Columns and constraints |
|---|---|
| announcements | id PK, author_id FK, division_id nullable FK, title, body, publish_at, expires_at |
| notifications | id PK, user_id FK, kind, payload_json, created_at, read_at, dedupe_key UNIQUE |
| audit_logs | id PK, actor_id nullable FK, action, target_type, target_id, before_json, after_json, reason, request_id, occurred_at; append-only restricted role |
| admin_change_requests | id PK, proposer_id FK, action, target_type, target_id, payload_json, reason, state, created_at |
| admin_change_approvals | request_id FK, approver_id FK, decision, decided_at, composite PK; approver must differ from proposer |

Audit JSON must be redacted (no secrets, raw code, OTPs or hidden test contents). Critical role changes, disqualification and prize approvals enforce two-person policy. Database owner/break-glass access separately monitored; application append-only permissions do not protect against a privileged database operator.

## 10. Index plan and migrations
Indexes: submissions(participant_id,received_at DESC), submissions(event_problem_id,received_at), evaluations(submission_id,generation DESC), judge_jobs(status,next_attempt_at), outbox(processed_at,available_at), events(division_id,opens_at), participants(user_id,event_id), score_events(solve_id,revision), replay_chunks(session_id,first_seq), replay_sessions(retention_until), integrity_cases(status,championship_id), audit_logs(target_type,target_id,occurred_at DESC). Use partial indexes for pending jobs and unresolved cases. Measure query plans before adding unnecessary indexes.

Migration order: 001 identity/roles; 002 policies/championships/memberships; 003 problems/validation; 004 events/participants; 005 replay sessions; 006 submissions/evaluations/jobs; 007 scores/prizes; 008 replay chunks/integrity; 009 announcements/audit/approvals; 010 indexes/triggers/seed. Add cyclic FK (active evaluation) after both tables exist. Seed junior/senior, initial permissions and approved policy only; do not seed real credentials or prize funding.

## 11. Verification
Test exact institutional identity uniqueness; same-day scheduler race; immutable approved version; wrong-event submission and replay rejection; concurrent accepted submissions award once; duplicate job delivery; older evaluation cannot override newer generation; cancellation and rejudge reverse points; equal ranks share prize eligibility; month boundary IST; two-person approval; chunk overlap and Unicode reconstruction; evidence hold and deletion; role access and audit redaction; backup and restore. Use PostgreSQL integration tests, not only mocks. Retention, eligibility, and funding policies need institutional approval before launch.
