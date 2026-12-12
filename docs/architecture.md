# IIITGSolve — System Architecture

Version: 1.0 draft | Companion: requirements.md, database.md, roadmap.md

## 1. Decisions
Use a Go modular monolith and a separately isolated judging service. Next.js/TypeScript with Monaco Editor for UI, PostgreSQL as authoritative storage, Redis for disposable cache and optional Streams job transport, Judge0 as initial execution adapter, S3-compatible private object storage for compressed replay chunks and test artifacts. Docker Compose for development and initial deployment; separate judge host in production. Chi for HTTP routing; SSE for rankings/verdicts; authenticated HTTP batches for replay (WebSocket optional). These are proposed choices, not installed or tested components.

```mermaid
flowchart TD
 S[Student portal] --> P[TLS reverse proxy]
 A[Admin portal] --> P
 P --> API[Go API / modular monolith]
 API --> DB[(PostgreSQL)]
 API --> R[(Redis cache)]
 API --> O[(Private object storage)]
 DB --> W[Outbox dispatcher / worker]
 W --> Q[Redis Streams optional]
 Q --> J[Judge adapter]
 W --> J
 J --> I[Isolated judge host]
 J --> DB
 T[Scheduler] --> DB
 DB --> E[Replay and integrity workers]
 E --> O
 API --> SSE[Authenticated SSE]
 SSE --> S
```
The direct worker-to-judge path is used if Streams is not enabled; do not dispatch the same logical job through both paths. Keep database transactions short; no network calls inside them.

## 2. Repository layout
```text
IIITGSolve/
  frontend/          # student and admin routes
  backend/
    cmd/{api,worker,scheduler}/
    internal/
      auth/ users/ divisions/ problems/
      potd/ contests/ submissions/ judge/
      leaderboard/ championship/ prizes/
      replay/ integrity/ notifications/ admin/
      audit/ platform/ outbox/
  problem-generator/ # optional AI assistance, validation tools
  migrations/
  infra/             # compose, proxy, monitoring
  tests/             # integration, e2e, load
  docs/
```
Each Go module owns domain logic and repository interfaces; cross-module coordination uses explicit service calls or durable events. Avoid circular imports. Keep HTTP handlers thin and enforce authorisation in service methods.

## 3. Module contracts
| Module | Responsibility | Important invariant |
|---|---|---|
| auth/users/divisions | Verify identity, roles, roster, eligibility | Domain and eligibility verified server-side |
| problems | Versioned private problem bank and approvals | Only approved immutable versions published |
| potd/contests | Scheduling, registration, deadlines, clarifications | Unique event per division/window |
| submissions/judge | Queue, compile/run, verdicts, retry and rejudge | Server receipt time; sandbox isolation |
| leaderboard/championship | Score ledger, rankings, month closure | Database authoritative; no duplicate award |
| replay | Session capture, chunk validation, reconstruction | Ordered content edits; gaps explicit |
| integrity | Similarity reports, flags, review and appeal | Human decision; flags not verdicts |
| prizes | Eligibility review, dual approvals, payout references | No payout before final approval |
| admin/audit | Settings, permissions and changes | Reasoned append-only audit |
| notifications | Announcements, delivery jobs | Never leak unpublished questions |
| outbox | Reliable async dispatch | At-least-once, idempotent consumers |

## 4. Authentication and authorisation
The student flow uses institutional email OTP. The frontend proxies same-origin API requests, the API binds each code to the requesting browser, and each verified session checks the active roster. The local environment delivers email to Mailpit. Staff API operations check live grants inside their database transaction. Role changes take an exclusive advisory lock, revoke the recipient's sessions and append audit metadata at commit. Institutional OIDC and admin MFA remain open.

Institutional OIDC if supported: authorisation code + PKCE, state and nonce; validate tokens, issuer/audience/expiry, verified exact-domain email and hosted-domain claim where applicable. Match active student roster and bind stable issuer/subject. OTP fallback: short expiry, hashed code, single use, rate limits and generic responses. Use server-side session with Secure, HttpOnly, SameSite cookie, CSRF token for mutations and rotation on login/privilege change. Admin MFA and least privilege; check ownership and permission for every resource. Never rely on UI hiding controls.

## 5. Scheduling and problem lifecycle
The staff problem bank stores each immutable revision as a SHA-256-addressed object in private S3-compatible storage. PostgreSQL links that digest to a draft, validation report and independent approval. A dedicated validation container executes reference and brute-force WASI commands against examples, hidden tests and boundary inputs with fresh instances and bounded resources. The API checks the package digest on retrieval. The validator receives the package over an internal network and has no database or storage credentials. Approval admits the exact revision to the scheduler pool. The student-facing release occurs when its event opens.

Draft -> validation -> independent approval -> eligible pool -> reserved -> published -> archived. Version statements, tests, wrappers and limits together. Candidate generator may suggest original questions, independent reference/brute force, tests and editorial; differential tests plus boundary, adversarial and stress cases; human approval required. Maintain source provenance and avoid unauthorised copied problem content.

Scheduler runs frequently using UTC instants derived from IST. Acquire transaction/advisory lock per division/date or contest slot; filter approved eligible versions, exclude prior exposure and reservations, use weighted random selection (difficulty/topic balance), persist choice, policy version and audit evidence. Commit assignment before publication. On insufficient pool, alert coordinator and use approved reserve or cancel explicitly; do not publish unvalidated fallback. Retries reuse committed assignment. Server-time event state: scheduled -> open -> closed -> finalised, with cancelled branch; contest pause/extension audited and deadline adjusted consistently.

## 6. Submission pipeline
```mermaid
sequenceDiagram
 participant U as Browser
 participant A as API
 participant D as PostgreSQL
 participant W as Worker
 participant J as Isolated judge
 U->>A: Submit code, event, problem, language, replay reference
 A->>D: Transaction: eligibility, receipt, submission + outbox
 A-->>U: 202 + submission ID
 W->>D: Claim outbox/job with lease
 W->>J: Immutable test version + source
 J-->>W: Verdict and bounded metrics
 W->>D: Transaction: result, score ledger, outbox
 A-->>U: SSE verdict / rank update
```
Server sets received_at; verify event/division, problem version, rate/size, language and session ownership. Deadline based on receipt, not judging completion. Idempotency key scoped to student and request payload; reject conflicting reuse. Workers lease jobs, retry transient IE with backoff, reconcile uncertain external job creation; unique evaluation IDs prevent duplicate score commits. Judge adapter supports compile once where feasible, multiple hidden tests and bounded output; function-style tasks use reviewed language wrappers. Run/custom tests separate from ranked evaluation, with lower resource quotas.

Judge service lives on separate restricted network/host, no app DB credentials, no internet egress, ephemeral sandbox, CPU/wall/memory/PID/file/output limits, non-root execution, restricted syscalls and patched runtimes. Never rely solely on a generic Docker container as a security boundary. API accesses judge via private authenticated channel. Hidden artifacts are accessible only by authorised judge adapter and setters/reviewers.

## 7. Scoring and monthly finalisation
Store immutable score events in PostgreSQL, update solve projection in same transaction. Award only on first eligible acceptance; rejudge can revoke and restore using explicit compensating ledger entries. Ranking uses total points, contest points, aggregate penalty; shared ties remain shared. Redis sorted sets may cache results, but canonical ties and projections come from SQL. SSE sends versioned updates; reconnect fetches latest snapshot. No permanent ranking state in Redis.

Month transitions: open -> closing -> provisional -> under_review -> finalised -> paid. Closing drains timely pending submissions; if rejudge pending, delay finalisation. Freeze provisional snapshot, review finalists, adjudicate appeals, approve twice with conflict checks, then record external payout reference. Corrections after finalisation create a new snapshot version and audited adjustment; never overwrite historic results silently.

## 8. CodeReplay design
Capture initial editor snapshot and Monaco model change batches (UTF-16 offsets, ranges applied against pre-change state; order multiple edits deterministically). Record language/model switches, paste metadata, focus/visibility, undo/redo, run and submit markers. Scope collection to ranked event sessions; never capture unrelated system activity. Example batch:
```json
{"session_id":"uuid","first_seq":42,"events":[{"seq":42,"elapsed_ms":12000,"kind":"edit","model":"cpp","changes":[{"offset":14,"delete_length":0,"text":"return 0;"}]}]}
```
Client batches events every few seconds or size threshold; bounded local buffer, retry with acknowledgement and reconnect. Store server receipt times separately from untrusted client time. Enforce authenticated session, event/problem association, max batch size, sequence monotonicity and idempotency. Persist chunks before acknowledgement; duplicate chunk must match digest. Periodic full snapshots enable seeking; detect missing sequences and mismatched source hashes, mark incomplete rather than fabricate events. Submit carries last acknowledged sequence and source digest; server verifies reconstruction asynchronously, without blocking legitimate deadline submissions on network loss. Hash chain can reveal storage corruption, not prove browser honesty.

Replay viewer: timeline, scrubber, source diff, language switches, verdict markers, gap markers, flagged events. Restrict reviewer access and audit viewing/export. Encrypt storage; expiry job removes chunks after approved retention unless hold. Student sees notice and own submission history.

## 9. Integrity engine
Normalise per-language tokens, remove supplied boilerplate, fingerprint token n-grams (winnowing), compute similarity on candidate pairs, and expose aligned snippets for review. Validate thresholds on benign shared algorithms and seeded copies. Large paste, replay gap, tab switch or similarity are contextual signals only. Do not claim detection of AI authorship. Human reviewers record evidence and alternative explanations; independent appeals; consistent supervised finalist verification rubric. Use policy version attached to event. Avoid collecting webcam, mic or other tabs.

## 10. HTTP API sketch
All paths under `/api/v1`; JSON except SSE. Cursor pagination for lists, standard error envelope `{code,message,request_id}`, 401/403/409/422/429 appropriately.
| Method/path | Purpose |
|---|---|
| GET /auth/login; GET /auth/callback | Institutional login |
| POST /auth/logout; GET /me | Session and profile |
| GET /potd/today | Current division challenge |
| GET /notifications, POST /admin/announcements | Student reminders and coordinator notices |
| GET /me/history?month=YYYY-MM, GET /winners | Private submission history, streaks and division winners |
| GET /archive?month=YYYY-MM, GET /archive/{id} | Closed daily and contest problems with editorials |
| POST /practice, GET /practice/{id} | Idempotent unranked submission and owner-only receipt |
| GET /contests; GET /contests/:id | Event list/detail; redact unopened tasks |
| POST /contests/:id/register | Eligible registration |
| GET /events/:id/problems/:problemId | Visible statement and examples |
| POST /runs; POST /submissions | Async run or ranked submit |
| GET /submissions/:id | Own verdict |
| GET /leaderboards/:month | Division standings |
| GET /events/:id/standings | Contest standings |
| GET /stream | Authorised SSE updates |
| POST /replay/sessions; POST /replay/:id/batches | Start and ingest |
| POST /integrity/cases/:id/appeals | Student appeal |
| GET/POST /admin/problems | Private drafts |
| POST /admin/problems/:id/approve | Independent approval |
| GET/POST /admin/events | Manage schedules |
| POST /admin/events/:id/actions | Audited pause/extend/cancel/rejudge |
| GET/PATCH /admin/settings | Versioned future settings |
| GET /admin/replay/:id | Restricted playback |
| GET/POST /admin/integrity/cases | Review workflow |
| POST /admin/prizes/:id/approve | Independent approval |
| GET /admin/audit; GET /admin/health | Operational visibility |

## 11. Deployment, resilience and testing
Dev Compose: frontend, API, scheduler, worker, Postgres, Redis, test object store and mock judge. Staging uses isolated real judge. Production separate judge host, restricted ingress/egress, TLS proxy, secret manager or protected environment injection, DB backups, object lifecycle. No public database or Redis ports. Version migrations, health/readiness, graceful shutdown and rollback procedure; use backward-compatible migrations. Metrics: request latency, queue depth/age, verdict duration per language, scheduler lag, replay gaps, database errors, disk usage. Alert on missed POTD or judge saturation. Logs redact source, tokens, email and test data.

Tests: unit domain rules; integration with actual DB constraints; worker retries; timezone boundaries; replay Unicode and out-of-order edits; authorisation negative tests; E2E student/admin; sandbox limits and isolation review; synthetic load 500 users; restore drill. Benchmark realistic language mix rather than extrapolating localhost results. Capacity and pricing require measured workload and approved hosting.
