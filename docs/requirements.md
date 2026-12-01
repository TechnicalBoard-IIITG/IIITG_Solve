# IIITGSolve — Requirements Specification

Version: 1.0 draft | 2026-12-01

## 1. Purpose and scope
A college-exclusive programming competition platform for IIIT Guwahati. The product rewards consistent independent problem solving through daily challenges, weekly Sunday contests and monthly cash prizes. There is no separate practice problem library; completed competitions may be archived for unranked upsolving.

### Confirmed requirements
- Login restricted to verified `@iiitg.ac.in` accounts.
- Junior division: first year. Senior division: second, third and fourth years share the same contests.
- LeetCode-style coding interface, randomly selected daily problems, Sunday contests, points and solved-question leaderboards.
- Monthly cash prize for the highest-ranked eligible student; prize allocation across divisions is subject to approval.
- Contest editor recording and review to support enforcement of the no-AI-assistance rule.
- Administrative dashboard for operational changes.

### Proposed defaults (not institutional policy)
Development status: the email-code fallback, server-side roster verification and monthly division assignment are implemented locally. Institutional approval for real student records and email delivery remains open.

Two daily problems (one per division), midnight IST release, 24-hour window; four questions per division on Sundays at 20:00 IST, 90 minutes; separate division championships; 100 points per daily solve; contest problems worth 100/200/300/400 points; ranked POTDs monitored as well as contests. Prize amounts remain unset until funded and approved. Recording retention: 90 days, subject to approval. All schedules are interpreted in Asia/Kolkata and stored as UTC instants.

## 2. Actors and access
| Role | Responsibilities |
|---|---|
| Student | Compete, run code, submit, inspect own history, appeal decisions |
| Setter | Create and validate private problem drafts |
| Reviewer | Approve problems; integrity reviewers separately authorised to inspect recordings |
| Coordinator | Schedule events, announce changes, handle operational incidents |
| Super admin | Manage roles, policies and configuration |
| Prize approver | Independently approve prize decisions and record payout |

Roles are permissions, not mutually exclusive identities. No one may approve their own sensitive change. Anyone with advance access to problems is ineligible for affected prizes. Server-side authorisation applies to every request.

## 3. Functional requirements and acceptance criteria
| ID | Requirement | Acceptance criterion |
|---|---|---|
| FR-01 | Institutional login | Verify issuer, audience, expiry, nonce, verified email and exact domain; reject external accounts. If institutional OIDC unavailable, use expiring single-use email OTP with rate limits. |
| FR-02 | Student eligibility | Authorised roster or admin verification determines batch, active status and division; self-entered year cannot grant eligibility. |
| FR-03 | Daily scheduling | Exactly one published POTD per division per local date unless cancelled; retries cannot create duplicates. |
| FR-04 | Random selection | Select only approved, eligible, unused problems from private bank; persist assignment and policy version; no repeated rerolls to favour students. |
| FR-05 | Contest scheduling | Create Sunday events with division-specific problem sets, registration, start/end, rules and clarifications; server enforces deadlines. |
| FR-06 | Coding interface | Statement, constraints, examples, language selection, starter code, editor, sample/custom run, hidden-test submission and verdict history. |
| FR-07 | Judge | Asynchronous compilation and isolated execution; return AC, WA, CE, RE, TLE, MLE, OLE or IE; hidden inputs and expected answers never sent to students. |
| FR-08 | Scoring | Only first qualifying accepted solve per event/problem/student awards points; concurrent retries cannot double-award; late acceptance allowed for submissions received before deadline. |
| FR-09 | Rankings | Display monthly division points, unique qualifying solves, contest points and tie-break; lifetime statistics separate; provisional status clearly visible. |
| FR-10 | Championship | Close month, finish pending judging, freeze provisional standings, verify finalists, settle disputes, approve winners and record payout. |
| FR-11 | Replay | Record editor changes and relevant contest-page events, replay source versions, track gaps and link submissions to recorded source. |
| FR-12 | Integrity | Flag unusual insertions, missing telemetry and code similarity; no automatic AI-use verdict; reviewer documents evidence and student response. |
| FR-13 | Appeals | Student can receive reason, submit explanation and appeal within published window; independent reviewer records outcome. |
| FR-14 | Admin problem bank | Draft, validate, review, approve, schedule and retire problems; published versions immutable, corrections versioned. |
| FR-15 | Admin operations | Configure future schedules, division topics, points and prizes; pause/extend/cancel/rejudge with reason and student notice. |
| FR-16 | Audit | Log sensitive operations with actor, target, time, before/after, reason and request ID; restrict deletion and access. |
| FR-17 | Notifications | In-app daily/contest reminders, clarification and result announcements; optional email later. |
| FR-18 | Archive/profile | Show past events, personal submissions, streaks, points and historical winners; archived solves award no ranked points. |
| FR-19 | System health | Display judge queue, worker heartbeat, scheduler status, failed jobs and replay ingestion failures. |

## 4. Competition rules
- The same question set is available to every eligible participant within a division. Division is fixed when the championship begins, subject to documented eligibility corrections.
- Junior topics: programming basics, arithmetic, arrays, strings, sorting, searching, hashing, introductory recursion and greedy. Senior scope adds trees, graphs, DP, advanced greedy, number theory and advanced data structures. Topics and difficulty distributions are configurable for future events.
- Sample runs do not count as submissions or award points. Unlimited ranked submissions within the window, subject to abuse limits.
- Monthly points = sum of valid daily and contest awards, minus documented reversals. No points for mere participation or archive solves. Total solved = count of distinct qualifying event/problem pairs; lifetime distinct problems is a separate metric.
- Tie-break: total points descending, contest points descending, aggregate contest penalty ascending (elapsed minutes to first accepted submission plus 20 minutes per preceding judged wrong attempt; exclude CE/IE). If still tied, shared rank and approved prize split or supervised tie-break. Do not use arbitrary user ID to decide money.
- Monthly standings are provisional until all eligible submissions/rejudges and finalist reviews finish. Event belongs to the month of its scheduled start in IST, even if extended across midnight.
- Rules, scoring and prize funding published before month starts. No retroactive discretionary changes. Emergency changes documented, versioned and communicated.

## 5. Integrity and privacy
Ranked participants acknowledge rules and monitoring notice before entering. Prohibit external AI assistance, collaboration and external solutions; publish explicit policy on templates and language documentation. Record only in-page editor content changes, paste metadata, visibility/focus, run/submit and disconnect/reconnect signals. Do not record webcam, microphone, unrelated tabs, system-wide keystrokes or clipboard contents outside editor pastes. Do not treat missing telemetry, focus loss or similarity as proof of cheating. Client-side data can be forged and second-device assistance cannot be ruled out remotely.

Apply normalised token similarity, exclude common starter code and account for conventional algorithms. Manually review flagged submissions and prospective prize winners. Offer a short supervised explanation or related problem under a consistent rubric, with reasonable accessibility accommodations. A reviewer must document decisions; independent appeal and dual approval for disqualification or payout. Never publish raw evidence or allegations on rankings.

Restrict evidence access to authorised reviewers; log access, encrypt in transit and at rest, purge on approved retention schedule unless legal/dispute hold applies. Publish retention, purpose, contact and appeal policy. Minimise student data; do not expose email addresses or roll numbers on leaderboards. Payout details should be handled by authorised college finance staff, not stored in general platform records.

## 6. Non-functional requirements (initial test targets)
| ID | Target |
|---|---|
| NFR-01 | 500 concurrent participants in a mock contest; test bursts of 100 submissions/minute and replay batching; adjust worker capacity using measurements. |
| NFR-02 | p95 ordinary API latency < 300 ms at target load, excluding judge wait and external auth. |
| NFR-03 | p95 queue wait < 30 s for benchmark workload, with explicit language mix and limits; alert when exceeded. |
| NFR-04 | Server-side eligibility, deadline, permission and scoring checks; TLS, secure sessions, CSRF protections, rate limits, secret rotation. |
| NFR-05 | Isolated judge host; no outbound network, strict CPU/RAM/PID/output limits, no application credentials, patched sandbox and worker images. |
| NFR-06 | Durable submission and score records, idempotent processing; recover from worker and scheduler failure. |
| NFR-07 | Daily encrypted backups; proposed RPO 24h/RTO 4h; test restores before launch. |
| NFR-08 | Keyboard navigation, accessible editor alternatives, responsive viewing and understandable errors. |
| NFR-09 | Structured logs without secrets or raw source, metrics and alerts; protect administrative routes with MFA where supported. |

## 7. Release gates and open decisions
- College approval, institutional login/roster availability, prize funding and allocation, eligibility and finance process.
- Contest time, scoring and tie-break rules, permitted resources, appeals window, recording retention and accessibility policy.
- Approved problem inventory; reserve questions and validated test cases. A 30-day month with four Sundays requires up to 92 assignments if every division receives distinct questions; sharing eligible questions or scheduling fewer problems can reduce workload.
- Confirm hosting budget and judge capacity; pass isolation review, load test, backup restore, replay reconstruction, scoring concurrency and mock contest.
- Start with a no-prize closed beta. Enable cash awards only after independent review of controls and institutional approval.

Out of scope: public registration, standalone problem library, social network, 1v1 battles, automated AI cheating verdicts, payment processing and inter-college tournaments.
