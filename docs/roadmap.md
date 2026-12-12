# IIITGSolve — 20-Step Engineering Roadmap

Based on the [requirements](requirements.md), [system architecture](architecture.md) and [database design](database.md). The beta rules and content inventory are drafted. Steps 2–7 deliver the development stack, student eligibility, audited staff permissions, the private problem bank, daily scheduling and the student workspace with zero-point mock runs. Step 8 delivers ranked submission intake with private receipts and a durable queue. Step 9 includes the Judge0 worker, queue recovery tests and isolated-host configuration. Live Python/C++ acceptance and firewall verification await an isolated staging host. Step 10 delivers transactional daily awards, provisional division standings and live verdict and rank updates with snapshot recovery. Step 11 delivers division-specific Sunday contests, registration, clarifications and contest scoring. Step 12 adds audited event changes, approved problem corrections, rejudging and division notices. Step 13 captures acknowledged ranked editor sessions and links receipts to replay evidence. Step 14 delivers audited reviewer playback with seekable timelines, source diffs, submission comparisons, evidence holds and scheduled expiry. Step 15 adds a private integrity case queue, evidence comparison, student notices and responses, independent appeals, dual approval and supervised finalist checks. Step 16 adds reconciled, versioned monthly standings and a test-only prize workflow with finalist checks, conflict checks and two approvals. Step 17 adds in-app reminders and announcements, personal history and ranked solve streaks, closed-event editorials and unranked judging, historical winners and a coordinator health dashboard. Step 18 delivered a [local contest benchmark](benchmark.md), queue alerts, performance fixes and a verified [encrypted recovery drill](recovery.md). The 90-minute run with an isolated staging judge and off-host recovery remain open. Step 19 has a [local mock Sunday drill and coordinator runbook](mock-sunday.md). Volunteer rehearsal, real inventory and isolated staging verification remain open. Step 20 includes the [release configuration and guides](closed-beta.md), [API contract](api.md) and coordinator reconciliation reports. The [launch record](launch-record.md) remains on hold pending institutional approvals, staffing, staging evidence and live sign-off.

## Implementation sequence

Start problem preparation and institutional approvals in step 1. Both can proceed while engineers build the platform. Steps 2–10 end with one student solving a daily problem and receiving points. The existing 35-day plan below provides a suggested work breakdown. Use the completion checks to decide when to advance.

| Step | Deliverable | Completion check |
|---|---|---|
| 1 | Agree on beta rules and start the content track. Assign owners for institutional login, roster access, contest rules, recording and appeals. Recruit setters for one week of daily problems, one Sunday contest per division and reserves. | Each open decision has an owner. Setters have a division-specific inventory and independent reviewers. Proposed schedules, points and funding are identified as provisional. |
| 2 | Bootstrap the Next.js frontend, Go API, scheduler and worker. Bring up PostgreSQL, private object storage and a mock judge in development. Add CI and a migration runner. | A fresh checkout starts locally, applies migrations to an empty database and passes a health check in CI. |
| 3 | Establish student identity and monthly eligibility. Verify institutional login or single-use email OTP, check the active roster and lock first-year students into junior and years two through four into senior. | An eligible student can sign in. External accounts, inactive students and self-declared division changes fail server-side checks. |
| 4 | Implement staff permissions, ownership checks and redacted audit records before exposing admin actions. Record advance access to problems for later prize conflict checks. | A setter cannot approve their own work, a student cannot read another student's source, and a sensitive role change requires independent approval and leaves an audit record. |
| 5 | Build the private problem bank and validation workflow. Version statements, examples, hidden tests, wrappers, limits and editorials together. Check reference solutions against brute-force results and boundary cases. | An independent reviewer can approve a validated version. A failing draft stays out of the pool and an approved version is immutable. |
| 6 | Schedule the problem of the day (POTD) for each division using versioned policy and IST event windows. Reserve an eligible problem in PostgreSQL before release. | Racing scheduler instances publish one assignment per division. Previously exposed problems are excluded under the default policy. An empty pool raises an alert so a coordinator can use a validated reserve or cancel. |
| 7 | Deliver the student problem page with examples, starter code, language selection, a keyboard-accessible editor alternative and sample or custom runs against the mock judge. | A student can open their division's released problem and run code. Runs award zero points. Unreleased statements and hidden tests stay private. |
| 8 | Accept ranked submissions durably. In one transaction verify membership, event, problem and server receipt time, then persist the submission and outbox event. | A retry returns the original submission ID, conflicting reuse of a key is rejected, and a timely submission survives a worker restart even if judging finishes after close. |
| 9 | Connect the worker to Judge0 on an isolated staging host. Apply execution limits, restrict network access, lease jobs and return bounded verdicts to the student. | Both initial languages complete a real judging cycle. Timeouts and worker retries terminate predictably. The judge cannot reach application credentials or expose hidden test contents in responses. |
| 10 | Award the first qualifying solve through the PostgreSQL score ledger and show provisional division standings. Stream verdict and rank updates with snapshot recovery on reconnect. | Two concurrent accepted submissions for the same student and event problem yield one award. The displayed total matches the ledger after reconnect. |
| 11 | Build Sunday contests with registration, rule acknowledgement, timed problem sets, clarifications and division standings. Apply the published points and penalty rules. | Both divisions can run independently. A fixture with wrong attempts, compile errors and an exact tie produces the specified penalties and shared ranks. |
| 12 | Give coordinators controls to pause, extend, cancel, correct and rejudge events. Publish notices and restrict policy edits to future events. | An extension updates the deadline students see. A corrected version can reverse or restore points, stale results cannot overwrite the correction, and the original decision remains auditable. |
| 13 | Capture ranked editor sessions after the monitoring notice. Batch in-page changes, language switches and run/submit markers. Link the submission to the source digest and last acknowledged sequence. | Unicode and multi-edit fixtures reconstruct exactly. Reconnects deduplicate identical batches, mark gaps and allow a timely submission despite a delayed upload. |
| 14 | Build restricted replay playback, evidence holds and expiry. Give reviewers a timeline with source diffs, submission markers and gaps. | An authorised reviewer can seek to a submission and see whether its digest matches. Access is logged, expired recordings are purged and held evidence survives the purge. |
| 15 | Implement integrity cases, student responses, independent appeals and supervised finalist checks. Add similarity comparison after removing starter code as review capacity permits. | A mock case goes from flag through student response to independent appeal. A flag alone leaves points intact. Disqualification requires documented evidence and dual approval. |
| 16 | Close a championship month, reconcile scores, freeze a versioned snapshot and review finalists. Exercise conflict checks, shared-rank prize policy, dual approval and external payout recording with test data. | A timely pending evaluation blocks finalisation. An unresolved appeal blocks payout. An exact tie follows the approved rule and a later correction preserves the earlier snapshot. |
| 17 | Complete the student and coordinator portals with in-app reminders, announcements, personal history, streaks, archived upsolving, historical winners and operational health. | After an event closes, a student can read the editorial and upsolve without changing monthly points. A coordinator can identify a stalled judge job or missed release. |
| 18 | Benchmark the full contest in staging and rehearse recovery. Exercise 500 concurrent students, bursts of 100 submissions per minute and replay uploads using a documented language mix. | Record ordinary API p95 below 300 ms and judge queue p95 below 30 s on the benchmark, or fix and retest. Restore encrypted backups into a fresh environment and measure against the proposed 24-hour recovery point and four-hour recovery time. |
| 19 | Run a no-prize mock Sunday in both divisions. Exercise registration through appeals, keyboard access, judge isolation, incident response and rollback with students and coordinators. | Release blockers are fixed and retested. Coordinators can run the next event using the runbook, approved inventory and reserves. |
| 20 | Launch the no-prize closed beta after institutional approval for real identity and student data. Hand over deployment, setter and admin guides with the test reports. Treat cash prizes as a subsequent release decision. | A coordinator operates a live beta event and reconciles its results. Cash awards stay disabled until the college approves funding, allocation and payout procedures and an independent review clears the controls. |

## Planned commits by step

Each item in the last column is one planned commit, in order. Include the checks for each change with its implementation. The 16 big steps get six commits each. The four smaller steps get two each, for **100 planned commits**.

| Step | Size | Commits | Commit sequence |
|---|---|---:|---|
| 1 | Smaller | 2 | 1. Beta rules and decision owners<br>2. Division inventory and reviewer assignments |
| 2 | Smaller | 2 | 1. Development services and application skeleton<br>2. Migrations, health checks and CI |
| 3 | Big | 6 | 1. Identity schema<br>2. Institutional login<br>3. Secure sessions<br>4. Roster verification<br>5. Monthly division assignment<br>6. Eligibility integration tests |
| 4 | Big | 6 | 1. Permission model<br>2. Service-level access checks<br>3. Resource ownership<br>4. Redacted audit trail<br>5. Dual approval and conflict records<br>6. Permission and audit tests |
| 5 | Big | 6 | 1. Versioned problem schema<br>2. Private test storage<br>3. Setter draft interface<br>4. Differential validation<br>5. Independent approval<br>6. Publication and immutability tests |
| 6 | Big | 6 | 1. Policy and IST windows<br>2. Candidate selection<br>3. Transactional reservation<br>4. Release scheduler<br>5. Reserve and cancellation workflow<br>6. Scheduler race and boundary tests |
| 7 | Smaller | 2 | 1. Released problem view and accessible editor<br>2. Mock sample and custom runs with visibility checks |
| 8 | Big | 6 | 1. Submission schema<br>2. Eligibility and deadline checks<br>3. Request deduplication<br>4. Atomic submission and outbox write<br>5. Submission status API<br>6. Retry and restart tests |
| 9 | Big | 6 | 1. Isolated judge deployment<br>2. Judge0 adapter<br>3. Language wrappers and limits<br>4. Job leasing and retries<br>5. Public verdict mapping<br>6. Integration and isolation checks |
| 10 | Big | 6 | 1. Score ledger<br>2. First-solve transaction<br>3. Standings query<br>4. Division leaderboard<br>5. Live updates and reconnect<br>6. Concurrency and reconciliation tests |
| 11 | Big | 6 | 1. Contest slots and problem sets<br>2. Registration and rules<br>3. Timed contest interface<br>4. Clarifications<br>5. Penalties and shared ranks<br>6. Two-division contest tests |
| 12 | Big | 6 | 1. Audited event actions<br>2. Pause and extension<br>3. Cancellation and score reversal<br>4. Version corrections<br>5. Rejudge generations<br>6. Notices and incident tests |
| 13 | Big | 6 | 1. Monitoring notice and session binding<br>2. Editor change capture<br>3. Client batch buffer<br>4. Durable ingestion and acknowledgements<br>5. Submission digest linkage<br>6. Unicode and reconnect tests |
| 14 | Big | 6 | 1. Snapshot reconstruction<br>2. Reviewer access and audit<br>3. Seekable timeline<br>4. Diffs and gap markers<br>5. Evidence holds and expiry<br>6. Playback and retention tests |
| 15 | Big | 6 | 1. Case queue<br>2. Evidence review and similarity fixtures<br>3. Student notices and responses<br>4. Independent appeals<br>5. Dual approval and finalist checks<br>6. Case workflow tests |
| 16 | Big | 6 | 1. Month closure checks<br>2. Ledger reconciliation<br>3. Versioned standings snapshots<br>4. Tie allocation and conflicts<br>5. Dual prize approval and payout references<br>6. Finalisation and correction tests |
| 17 | Big | 6 | 1. Reminders and announcements<br>2. Personal history and streaks<br>3. Archive and editorial release<br>4. Unranked upsolving<br>5. Historical winners<br>6. Coordinator health dashboard |
| 18 | Big | 6 | 1. Staging workload fixtures<br>2. Load scenarios<br>3. Latency and queue report<br>4. Bottleneck fixes and rerun<br>5. Backup and restore drill<br>6. Recovery results and runbook |
| 19 | Smaller | 2 | 1. Mock contest fixtures and drill script<br>2. Drill findings, release fixes and retest evidence |
| 20 | Smaller | 2 | 1. Release configuration and handover guides<br>2. Beta launch record and reconciled event results |

## Goal
Deliver a closed-beta POTD and Sunday contest platform with two divisions, institutional authentication, judge integration, monthly scoring, code replay, integrity reviews and a role-based administration portal. Cash prizes are enabled only after institutional approval and security/operational gates. This is an ambitious full-time prototype schedule; production hardening and problem preparation can require additional weeks. Prefer a functioning vertical slice over premature optimisation.

Suggested daily rhythm: 45–60 min reading; 3–5 hours implementation; 1 hour tests/documentation. Keep small commits and a daily demo. Read only the linked relevant sections; links are reference starting points, not claims of current library versions.

## Reference shelf
- [Effective Go](https://go.dev/doc/effective_go) — interfaces, errors, concurrency.
- [Go database/sql guide](https://go.dev/doc/database/) — transactions, cancellation and connection pools.
- [Chi](https://github.com/go-chi/chi) — routing and middleware.
- [PostgreSQL documentation](https://www.postgresql.org/docs/current/) — constraints, indexes, transactions, locking, window functions.
- [Next.js documentation](https://nextjs.org/docs) — App Router, data fetching, route protection and accessibility.
- [OpenID Connect Core](https://openid.net/specs/openid-connect-core-1_0.html) — ID token validation; [Google OIDC](https://developers.google.com/identity/openid-connect/openid-connect) if applicable.
- [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/) — authentication, session management, authorisation, CSRF, logging.
- [Monaco Editor API](https://microsoft.github.io/monaco-editor/typedoc/) — models, changes, editor events.
- [Judge0](https://github.com/judge0/judge0) — execution API, configuration and deployment; review security advisories before choosing version.
- [Redis Streams](https://redis.io/docs/latest/develop/data-types/streams/) — consumer groups and acknowledgements (optional transport).
- [MDN Server-Sent Events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events) and [Page Visibility API](https://developer.mozilla.org/en-US/docs/Web/API/Page_Visibility_API).
- [Winnowing: Local Algorithms for Document Fingerprinting](https://theory.stanford.edu/~aiken/publications/papers/sigmod03.pdf) — similarity engine foundation.
- [Playwright](https://playwright.dev/docs/intro), [Go race detector](https://go.dev/doc/articles/race_detector), [k6](https://grafana.com/docs/k6/latest/) — verification and load tests.
- [Docker Compose](https://docs.docker.com/compose/), [Prometheus](https://prometheus.io/docs/introduction/overview/) — local orchestration and metrics.

## Week 1 — Platform foundation (Days 1–7)
| Day | Read / study | Build | Test / exit criterion |
|---|---|---|---|
| 1 | Go modules, Chi, Next App Router, Compose | Repo, API health endpoint, frontend shell, PostgreSQL/Redis dev containers, CI | Fresh checkout starts; health and CI pass |
| 2 | SQL constraints, migrations, transactions | Identity, roles, division, policies, championship and roster migrations; seed fake users | Migration up on empty DB; uniqueness and FK tests |
| 3 | OIDC, PKCE, session/CSRF cheatsheets | Auth provider interface, dev mock identity, institutional login or OTP fallback, secure sessions | Reject external domain, wrong issuer/audience, expired sessions; actual provider pending approval |
| 4 | RBAC, ownership checks | Roster verification, monthly membership, roles middleware and service guards | Student cannot call admin routes; wrong division rejected |
| 5 | Next layouts, accessible UI | Student dashboard, POTD, contests, leaderboard and profile route shells; admin navigation | Responsive navigation, keyboard access, mock student/admin flows |
| 6 | SQL versioning and immutable records | Private problem bank CRUD, tags, versions, limits, examples and hidden artifact upload | Students cannot fetch unpublished/hidden data; version rules enforced |
| 7 | Validation workflow, test design | Setter/reviewer approval UI; sample original problems and reference solutions; audit foundation | Independent approval required; invalid draft cannot publish |

**Milestone:** Authenticated student and admin portals; approved private problems in database. If college SSO unavailable, use development identities only, not an insecure production bypass.

## Week 2 — Online judge and daily challenges (Days 8–14)
| Day | Read / study | Build | Test / exit criterion |
|---|---|---|---|
| 8 | Monaco models, editor events, wrappers | Problem page, language selection, starter code, local draft and early replay event capture | Edits captured; model switch and Unicode tests |
| 9 | Judge0 execution model and sandbox threat model | Mock judge adapter, isolated staging judge, private artifact access | AC/WA/CE/RE/TLE/MLE/OLE/IE mapping; no app credentials on judge |
| 10 | Go contexts, leases, outbox pattern | Submission endpoint, durable receipt, evaluation/jobs/outbox, worker retry | Duplicate request/job does not duplicate evaluation; worker crash recovery |
| 11 | Testing checkers, function wrappers | Sample/custom run, hidden tests, language-specific wrappers, results UI | Start with C++ and Python; correct/wrong/timeout samples pass expected verdicts |
| 12 | PostgreSQL locks, Go time zones | Weighted POTD selector, reserve pool, IST daily schedule, publication state | Concurrent scheduler runs create one assignment; no unapproved problem |
| 13 | Transaction isolation, score ledger | First accepted solve awards points, deadline enforcement, score events | Concurrent AC awards exactly once; late verdict for timely submission counts |
| 14 | Integration testing and SSE | Submission updates, today's POTD and archive, admin replace/cancel flow | Full daily solve E2E; archived solve cannot award points |

**Milestone:** End-to-end daily challenge with isolated judge and transactional points. Start real problem validation early, not on launch day.

## Week 3 — Sunday contests and monthly championship (Days 15–21)
| Day | Read / study | Build | Test / exit criterion |
|---|---|---|---|
| 15 | State machines, UTC/IST conversion | Contest scheduling, registration, rules acceptance, division sets | Wrong division rejected; unopened problem redacted |
| 16 | Authoritative timing, reconnect UX | Contest workspace, server timer, problem switching, submission deadlines | Client clock changes cannot extend deadline |
| 17 | SQL window functions | Contest scoring, penalty calculation and rank ties | Wrong-attempt penalties correct; shared ties preserved |
| 18 | SSE reconnect and cache invalidation | Live standings, versioned updates; Redis cache optional | Reconnecting client recovers; Redis restart does not lose score |
| 19 | Ledger reconciliation and state transitions | Monthly ranking aggregation, championship close and provisional snapshots | Month boundary tests; pending judges block finalisation |
| 20 | Separation of duties, audit | Prize configuration, eligibility conflicts, approval and payout tracking, Hall of Fame | No self-approval or unverified payout; amounts in paise |
| 21 | Incident playbooks | Admin extend/cancel, clarifications, versioned correction and rejudge | Rejudge reverses/restores score; original results retained |

**Milestone:** Two independent division contests, monthly championship and administrative controls. Contest timer, points and prizes are policy-versioned, not hardcoded.

## Week 4 — Integrity and administration (Days 22–30)
| Day | Read / study | Build | Test / exit criterion |
|---|---|---|---|
| 22 | Event sourcing, Monaco change batches | Versioned replay schema, initial snapshots, UTF-16 offsets, edit and paste events | Reconstruct exact editor source for multi-edit events |
| 23 | Idempotency and retry | Authenticated batch ingestion, chunk persistence, sequence acknowledgements | Duplicate batches safe; overlap rejected; disconnect gap visible |
| 24 | Snapshot/diff algorithms | Replay worker, seekable snapshots, submission hash comparison | Final reconstructed hash matches sample source; mismatch flagged |
| 25 | Accessible timeline UI | Admin replay viewer, scrubber, event timeline, diff, run/verdict markers | Reviewer can inspect; unauthorised users denied and access logged |
| 26 | Winnowing paper, tokenisation | Go token normalisation and fingerprint comparison, seeded plagiarism fixtures | Detect renamed copy; assess false positives on common algorithms |
| 27 | Evidence handling and privacy | Contextual anomaly flags, case queue, review notes, no automated disqualification | Tab switch alone never changes score; missing replay handled fairly |
| 28 | Approval flows, conflict management | Appeals, independent decisions, finalist verification checklist, prize gate | Open disputes block payout; appeal reviewer independent |
| 29 | Policy versioning, retention | Admin settings, announcements, audit browser, retention and evidence hold jobs | Future config only; active rules immutable; hold prevents deletion |
| 30 | Property/differential tests | Problem validation tool: reference vs brute force, seeded generators, edge and stress tests; optional AI draft generation | Bad candidate rejected; human review still required |

**Milestone:** Reviewable replay, integrity workflow and functional administrative control centre. AI use cannot be reliably proven by telemetry; supervised finalist checks remain necessary.

## Week 5 — Testing, deployment and beta (Days 31–35)
| Day | Read / study | Build | Test / exit criterion |
|---|---|---|---|
| 31 | OWASP access controls, sandbox security | Threat model, dependency scan, admin MFA, quotas, secrets and network isolation | Negative auth tests; sandbox isolation reviewed; no hidden test leaks |
| 32 | k6, Go profiling, EXPLAIN | Load generator for 500 concurrent users, 100 submissions/minute, replay batches and standings | Record p50/p95, queue age, CPU/RAM and errors; fix bottlenecks |
| 33 | Backups, operational monitoring | Metrics/dashboard, alerting, backup/restore, deploy scripts, runbooks | Restore into fresh DB; scheduler and worker failure recovery tested |
| 34 | Playwright E2E, incident drills | No-prize mock Sunday contest with student volunteers, admin and review drill | Real workflows exercised; bugs prioritised; accessibility feedback |
| 35 | Release checklist, handover | Fix release blockers, publish rules and docs, train coordinators, deploy closed beta | Institutional approval for actual login/data; prize activation separately gated |

## Parallel content track (every week)
A 30-day month with four Sundays requires up to 60 POTD assignments + 32 contest assignments if all unique. App development alone does not supply this inventory. Recruit setters/reviewers; agree division topics and difficulty distribution; prepare and independently test content, reserve emergency replacements and keep future problems private. Use original or properly licensed content. For the beta, prepare one week of daily questions plus one contest per division and reserve questions; scale only when review capacity is proven.

## MVP prioritisation and fallback
P0: institutional eligibility, private bank, two divisions, POTD, Sunday contest, isolated judge, transactional scoring, admin operations, replay capture/review, documented finalist verification, audit and prize gating.
P1: similarity fingerprints, detailed live metrics, polished Hall of Fame, optional email reminders, additional languages.
P2: AI-assisted draft generation, sophisticated anomaly ranking, Redis Streams if measured throughput warrants it. Never defer basic privacy, appeals, secure execution, or award auditability for a prize-enabled launch.
If solo development falls behind: postpone optional extras, use existing judge, PostgreSQL durable job queue without Redis Streams, SSE rather than complex WebSockets, and two initial languages. Extend timeline instead of weakening security.

## Final acceptance checklist
- [ ] Approved institutional identity source, eligibility roster, privacy notice and contest rules.
- [ ] Junior and senior daily/weekly events; no standalone practice library.
- [ ] Secure judge with resource limits, no network egress or app credentials.
- [ ] Idempotent submissions, scheduler and scoring; rejudge and cancellation verified.
- [ ] Monthly standings, tie policy, provisional review, independent approval and external payout record.
- [ ] Replay reconstructs code with explicit gaps; role restrictions and retention work.
- [ ] Manual integrity decisions, appeals, conflict checks and documented finalist verification.
- [ ] Admin can schedule, edit future configuration, approve problems, handle incidents and see audit trail.
- [ ] Validated problem inventory and reserve; editorial release after deadline.
- [ ] Load test report, backup restore report, security review and mock contest completed.
- [ ] College-approved prize budget and payout procedure before prize-enabled competition.

## Expected handover artifacts
Source repository; the four specifications; API contract/OpenAPI; SQL migrations; test reports; deployment guide; administrator manual; problem setter guide; contest incident runbook; privacy and integrity policy; benchmark report. Keep specifications updated through pull requests when decisions change. The roadmap is a proposed schedule, not a commitment that production readiness can be achieved in 35 days.
