# IIITGSolve developer guide

## Run the development stack

From a fresh checkout with Docker and the Compose plugin running, execute:

```sh
docker compose up --build -d --wait
```

Open the student shell at http://localhost:3000. The Go API serves liveness at http://localhost:8080/healthz and checks its PostgreSQL connection at http://localhost:8080/readyz. Set `FRONTEND_PORT` or `API_PORT` before starting Compose if a port is occupied.

Compose applies numbered SQL migrations before starting the API. Inspect migration output with `docker compose logs migrate`. Reapply pending migrations with `docker compose run --rm migrate`. PostgreSQL and the internal S3 development fixture use named volumes. Stop the stack with `docker compose down` to retain their data.

The scheduler plans and releases daily events. The worker reports a heartbeat and starts judging when Judge0 is configured. The internal mock judge returns a fixed verdict without running code. The S3 fixture uses bucket `iiitgsolve-private` on the Compose network and emulates storage for local tests. The local credentials and fixtures are for development.

## Operate the daily schedule

The scheduler polls every 15 seconds using PostgreSQL time. It plans today and tomorrow for junior and senior, commits the assignments, then publishes due slots in a separate transaction. Each window includes its opening instant and ends just before the next deadline. The initial development policy is midnight to midnight in Asia/Kolkata and 100 points. To change a future policy, the database operator inserts a new row into `daily_policies` with an effective date before that slot is first planned. Existing events keep their original policy ID and UTC deadlines.

Sign in as a coordinator and select **Daily schedule**. Set aside an unassigned approved revision as emergency inventory before it is drawn. A pool shortage appears on the board for the affected date and division. Replenishing the regular pool allows the next tick to select automatically. While the regular pool is empty, use a matching approved reserve or explicitly cancel the empty slot. Refresh the board to see the result. A reserved future title stays private until release. After downtime, elapsed unpublished events are marked missed and generate coordinator alerts.

The coordinator API is `GET /api/v1/admin/potd`, `POST /api/v1/admin/potd/reserves/{version_id}` and `POST /api/v1/admin/potd/{event_id}/resolve`. The last endpoint accepts an action of `reserve` with a version ID in `version_id`, or `cancel`. The account page reads `GET /api/v1/potd/today`. Inspect service errors with `docker compose logs scheduler`. Run `python tests/daily_schedule.py` against a fresh disposable stack with no assignments. It creates synthetic approved revisions, temporarily stops the scheduler to exercise exact boundaries, and restarts it.

## Try student sign-in locally

Import a synthetic roster entry using the operator CLI. The example uses a verified first-year student effective from January 2020. From PowerShell, run:

```powershell
@'
email,roll_number,active,effective_month,study_year
demo@iiitg.ac.in,DEMO-001,true,2020-01-01,1
'@ | docker compose run --rm -T roster
```

Open the student site, request a code for the demo address and read it in [the local Mailpit inbox](http://localhost:8025). Enter the eight-digit code in the same browser. The account view shows the assigned division. Use `MAIL_PORT` to change the inbox port. Run `python tests/eligibility.py` against a disposable local stack for the end-to-end checks. The suite creates synthetic records.

The roster command applies all rows in a CSV transaction. Each row updates the student's active status immediately. Deactivation revokes sessions. The effective month applies to the verified study year, which carries forward until a new effective month is supplied. Reimporting the same row is safe. Missing rows retain their previous status. The application resolves a membership on first access per Kolkata month, including a session that spans midnight. Published monthly assignments persist.

Only an authorised operator with database access should import real records. The Compose profile sends all email to Mailpit. Before enabling real institutional email, secure approval for the roster and sender, configure `SMTP_ADDRESS` with a trusted implicit-TLS relay authorised to send for the institution, serve the site over HTTPS and disable `AUTH_LOCAL_MAIL`. The API then requires secure cookies and verifies the relay certificate. Institutional OIDC remains a future integration if the college supplies a provider.

Keep project Markdown in `docs/`. Update the overview, roadmap and affected design or setup notes in the same change as the feature they describe.

## UI design reference

Preview the desktop workspace in [dark](workspace-desktop-dark.png) or [light](workspace-desktop-light.png) mode and the mobile editor in [dark](workspace-mobile-dark.png) or [light](workspace-mobile-light.png) mode.

Open [IIITGSolve UI.fig](IIITGSolve%20UI.fig) in OpenPencil before editing a screen. Start with **Master reference · Light & Dark** for palette and layout. Under **Main site**, use the four **Overview** frames for the current desktop and mobile dashboard in both themes. Frames marked **Earlier layout** preserve previous designs. **Student pages** and **Staff pages** cover site navigation and screens. **Problem workspaces** and **Responsive patterns** show the algorithm workflow.

The header switch changes light and dark mode. Open **Aa** to choose interface and code fonts independently. The document head applies saved preferences before paint. The default is dark with a system sans-serif interface, a monospace editor and lavender primary actions. Both modes have opaque fallback panels for browsers without backdrop blur.

Use 24 px gutters and 20–24 px pane padding on wide portal screens. Use a 1 px border, 14 px panel corners, 48 px panel headers and 44 px primary actions. In the workspace, use a 46/54 desktop split with navigation and timing at the top, language and plain-text controls beside the filename, and Run and Submit together above the test results. Keep the mobile tabs and draft alive when switching panes.

The workspace design follows LeetCode’s algorithm workflow: the problem statement and private submission history sit beside the editor and testcase/result tray. On mobile, switch between those panes with tabs. **Run** checks an example or custom input without awarding points. **Submit** creates a private receipt, queues the solution against the pinned hidden tests, and shows the judge’s verdict when available. Archive practice uses unranked judging. The function-style example illustrates starter code and a judge wrapper; use the interface defined by each problem package. The [judging guide](judging.md) documents current judge behavior. The design does not add system-design rounds, collaborative editing, a file explorer, or a shell.

## Student workspace and mock runs

Open an active daily problem from a rostered student's account page. The workspace displays the pinned revision’s statement, constraints, examples, limits and starter code. Switch between Python and C++ or choose the plain-text editor. Each language has its own draft in the current tab, scoped to the account and event. When browser storage is disabled, drafts are kept in memory.

`GET /api/v1/events/{id}/problem` checks the event window and division before reading its private package. The response includes only student-visible fields. `POST /api/v1/runs` requires a session, CSRF header, event ID, language, source and either a zero-based example index or a custom input string. The server resolves indices against visible examples. Source and input are each limited to 64 KiB. The internal mock judge acknowledges the language and input length. These runs do not execute code, create ranked submissions or change scores.

The student integration checks run with `python tests/problem_bank.py` on a disposable stack. They use a real approved package and cover response fields, sample selection, custom input, closed windows and both divisions.

After that suite, run `python tests/browser_smoke.py` to check the main student and staff screens in an installed Chrome or Edge. It needs Node 22 or later and no extra package. It signs in through Mailpit, checks each screen at 1440 and 390 px, submits a solution, opens the submission history and publishes a staff notice. Set `CHROME` if the browser is not in a usual location.

## Sunday contests

Coordinators open **Sunday contests** on the account page, choose a future Sunday and schedule each division independently. The draw needs four unused, independently approved drafts outside the daily reserve pool. A shortage rolls back the entire draw. Scheduling pins the rules, duration, points and wrong-attempt penalty. Students can register before or during the event. Opening problems and submitting code require registration, division eligibility and an open server-side window.

Use `GET /api/v1/contests` for the division schedule, problem list, clarifications and provisional contest standings. The page refreshes every five seconds. `POST /api/v1/contests/{id}/register` takes the displayed policy ID and an explicit acceptance. Each contest problem uses its slot ID with the existing run, problem and ranked submission APIs. A participant can ask a question during the contest. The coordinator publishes the question and answer to registered students in that contest.

Run `python tests/contests.py` after the problem-bank suite on a disposable stack. It uses synthetic verdicts to verify deadline enforcement, both divisions, question visibility, out-of-order judging, shared ranks and monthly totals.

## Event operations

Coordinators open **Event operations** from the account page. Select the affected event and enter a reason that students can read. Pausing blocks new ranked attempts. Resuming uses the existing deadline, and an extension sets an explicit new deadline in IST. Cancelled events close entry and their awards are reversed. A correction selects an approved version of the same draft and division, then queues affected receipts for rejudging. A rejudge can cover one slot or the whole event.

The admin board uses `GET /api/v1/admin/events`. Send the displayed revision with `POST /api/v1/admin/events/{id}/actions`. A stale revision returns 409. Student workspaces poll `GET /api/v1/events/{id}/window` and division notices use `GET /api/v1/event-notices`. Future policy changes create a new points and duration policy for unassigned events. Scheduled events retain their pinned policy.

Run `python tests/incidents.py` after the standings and contest suites on a disposable database. The fixture publishes an approved correction, exercises deadline changes and cancellation, and checks score adjustments against verdict history.

## Division standings

Signed-in students can open **Monthly division standings** from their account. `GET /api/v1/standings` returns the current Kolkata month and the student's division, with one row per scoring student. The standings include contest awards and the aggregate penalty on solved contest problems. Only the signed-in student's row is marked as theirs.

`GET /api/v1/standings/live` and the owner-only `GET /api/v1/submissions/{id}/live` return server-sent events. Each connection begins with a complete snapshot. The server checks authorization and reads PostgreSQL every three seconds, sending changes or a heartbeat. A terminal verdict closes its stream. The board can recover from missed updates by reconnecting. On the disposable test stack, run `python tests/standings.py` after the worker recovery check described in the [judging guide](judging.md).

## Championship closure and prize rehearsals

Staff can open **Championship closure** from the account page. Coordinators check a past IST month and division for open events, queued judging, unresolved cases and ledger discrepancies. Freeze takes the most recent snapshot version, starting at zero. A correction that changes the standings creates the next version. Earlier versions remain available. A confirmed disqualification excludes the affected student's solve for the case's event problem from championship rankings.

The development database starts with an empty rehearsal prize policy. For synthetic tests, the database operator inserts per-place amounts in paise into `rehearsal_prize_policy`. Tied finalists split the pool for their occupied places equally. A fractional paise split or advance-access conflict blocks that allocation. An integrity reviewer records a supervised finalist check. Two distinct authorised prize approvers approve the amount for that version, then a prize approver records an external test reference. An existing reference for a recipient prevents a second recorded payment for the same month and division across corrections. All award operations are simulations. Run `python3 tests/championship.py` on the disposable development stack to exercise the workflow.

## Ranked editor replay

The daily and contest editors show monitoring notice version 1. Acceptance opens an owner-bound replay session for the exact target and active version. The editor stores pending batches in tab-local session storage and retries uploads after reconnect. Returning to the student account page also drains remaining uploads. The browser keeps a bounded buffer, records explicit gaps under pressure and periodically sends fresh model snapshots.

`POST /api/v1/replay/sessions` accepts a client session UUID, event or slot ID, notice version and acceptance. `POST /api/v1/replay/{id}/batches` takes a starting sequence and up to 64 events (512 KiB request limit). Each model edit uses pre-change UTF-16 offsets. A matching retry returns its original acknowledgement. Overlapping or conflicting sequences return 409. New batches can arrive for 24 hours after close, up to 64 MiB per session. Compressed chunks live in the private object store. The retention job removes unreferenced objects under an expired session's prefix along with acknowledged chunks.

Ranked editor submissions carry the session ID, last acknowledged sequence and SHA-256 of the UTF-8 source. The submit marker uses the same attempt key as the receipt. A late marker updates the database comparison through its view. Replay evidence is independent of judging and points. Run `python tests/replay.py` on the disposable stack after the contest suite and before incident tests.

Integrity reviewers open **Replay review** from their account. The session list is paged by `GET /api/v1/admin/replay?before={id}`. Open a session and select a timeline entry or enter a sequence. The viewer shows missing ranges, changes from the previous source, and receipt comparisons at linked submission markers. `GET /api/v1/admin/replay/{id}?seq=3` returns a snapshot and up to 48 timeline entries. Omit `seq` to open the latest position. The reviewer routes require `integrity.review` and disable caching. Each successful seek commits a `replay.read` audit entry with the reviewer, session ID and sequence. Audit entries contain no editor content.

An integrity reviewer can place or release an evidence hold through `POST /api/v1/admin/replay/{id}/hold`. Place requires a reason of `integrity_review`, `appeal` or `legal`. Each change is audited. With `REPLAY_RETENTION_DAYS` configured, the scheduler expires recordings after that many days from the later of event close and session start. The development stack uses 90 days. Set this value to the approved institutional retention period for a live deployment. The scheduler's storage credentials need permission to list and delete object versions under replay prefixes.

Expiry commits a claim before deleting storage so it can resume after failure. It skips held recordings and preserves receipts. Once claimed, a recording stops accepting reads, uploads and holds. Expiry removes replay object versions, reconstruction checkpoints and submission markers, clears cached source and records `replay.purge`. Linked receipts report expired replay evidence in the comparison view. Run `docker compose run --rm -T scheduler scheduler --purge-replay-once` to process one bounded pass on the development stack.

## Ranked submissions

Use **Submit for ranking** in the daily workspace. `POST /api/v1/submissions` requires the session cookie, CSRF token and a UUID in the `Idempotency-Key` header. Send a JSON object with `event_id`, `language` (python or cpp) and `source` (up to 64 KiB). A 202 response contains the receipt ID, event, pinned version, database receipt time and queued state. After an uncertain response, retry the same payload and key, including after close. Changing the payload under an accepted key returns 409. A new attempt requires a fresh key and an open event.

The owner can read the receipt at `GET /api/v1/submissions/{id}` and the source at `GET /api/v1/submission-sources/{id}`. The default development worker leaves ranked entries queued. A configured worker judges them against the pinned cases. See the [private staging setup and acceptance checks](judging.md). On a disposable stack, `python tests/problem_bank.py` exercises rollback, simultaneous requests, ownership and recovery across a worker restart.

## Staff access and approvals

The API connects as `iiitgsolve_api`. Migrations, API grant provisioning and the roster operator run separately. The API login can append audit records and cannot update, delete or truncate them. The database owner remains a privileged operator.

For initial setup, roster two distinct authorised administrators and have each sign in once. In the database owner's psql session, call `SELECT bootstrap_staff('first@iiitg.ac.in', 'second@iiitg.ac.in');` using the actual verified addresses. This one-time operation records both grants and invalidates both sessions. Each administrator signs in again.

The staff controls are available through the API. Paths below start at `/api/v1`. For writes, use the session cookie, JSON content type and the `X-CSRF-Token` returned by `GET /me`.

| Operation | Endpoint and behaviour |
|---|---|
| Inspect own access | `GET /me/access` returns the account ID and effective permissions. |
| Propose a role change | `POST /admin/role-changes` with `target_id`, `role`, `action` (grant or revoke) and `reason` (staff_assignment, rotation or access_review). |
| Decide a proposal | `GET /admin/role-changes` lists pending requests. Another super admin posts `{"decision":"approve"}` or `{"decision":"reject"}` to `/admin/role-changes/{id}/decision`. The recipient cannot participate in either decision. |
| Work on a private draft | Setters post a `statement` to `/admin/drafts`. The author with setter access and authorised reviewers can read `/admin/drafts/{id}`. A different reviewer posts to `/admin/drafts/{id}/review` to sign off. This initial sign-off is separate from version validation and approval in the private bank. |
| Inspect conflicts | Coordinators and prize approvers use `GET /admin/drafts/{id}/conflicts` for the IDs of everyone who authored, opened or reviewed the draft. |
| Read source | `GET /submission-sources/{id}` checks ownership. Step 8 supplies sources through ranked submission intake. |
| Inspect the audit trail | Super admins use `GET /admin/audit`. Supply `?before=<last-id>` for the next page of up to 100 records. |

Run `python tests/access.py` on a fresh disposable stack before bootstrapping staff. It performs the one-time bootstrap using synthetic accounts and checks concurrent approvals, redaction, access revocation and the database privileges protecting audit records.

## Prepare and approve a problem

For a licensed LeetCode or Codeforces problem, open **Import from LeetCode or Codeforces** on a blank authoring draft. Paste the HTTPS problem link and copy the public text starting with the title on its own line. Include example headings and input and output labels on separate lines. Confirm reuse permission and select **Import problem**. Parsing happens in the browser. No request goes to the source platform.

Review the extracted title, statement, source link, sample pairs and any detected limits, difficulty or constraints. Check mathematical notation after copying. LeetCode defaults to a function interface. Adapt named example arguments to the input format your private wrappers read. Codeforces defaults to standard input. Supply licence details, missing fields, private cases and both validation programs before saving. Importing does not publish or approve a problem.

The overview shows staff tools above the daily challenge for accounts with the relevant permissions. Setters choose **Create problem**, reviewers choose **Review problems**, and accounts with both permissions choose **Create or review problems**. These actions open the private problem bank. Coordinators also see **Daily schedule**. Students see the daily challenge first.

As a setter, start a problem or choose an existing authoring draft. Enter its statement, division, topics, difficulty, provenance, limits, editorial, Python and C++ starter code, and any function wrappers. Supply an example, a hidden case and a boundary case with distinct inputs. Include the expected output for each.

Paste the sources of two independently written solutions and attach their matching WASI Preview 1 command binaries. Both commands read one test from standard input and write the answer to standard output. To try the fixture programs, run these commands from the repository root in a POSIX shell:

```sh
GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags="-s -w" -o /tmp/reference.wasm tests/fixtures/triangular/reference.go
GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags="-s -w" -o /tmp/oracle.wasm tests/fixtures/triangular/oracle.go
```

The fixture computes the sum of integers from 1 through n. Example input 3 yields 6, boundary input 0 yields 0, and hidden input 7 yields 28. The development validator accepts up to 64 cases and an 8 MiB serialized package. It compares each program's output with the expected text, normalises CRLF and ignores one final newline. Other whitespace is significant. Guest programs receive bounded stdout and no mounted filesystem or network access. The validator runs one job at a time with a 30-second batch budget. A busy or interrupted worker can be retried.

Choose **Save immutable revision**, then **Validate saved revision**. The report identifies the first failing program and case. Fix a failing revision by saving a new one. A different reviewer opens the saved version, inspects the source, tests, wrappers and editorial, and can download the package for review or a reproducible rebuild. The automated checks execute the attached binaries. The reviewer verifies source correspondence and assesses test coverage before choosing **Approve saved revision for scheduling**. For function problems, each private wrapper is appended after the student source on a new line. The wrapper reads standard input, calls the student function and prints the answer. Standard-input problems use the student source directly.

The staff endpoints are `POST /admin/drafts/{id}/versions`, `GET /admin/versions`, `GET /admin/versions/{id}` and `POST /admin/versions/{id}/validate` or `/approve`, all under `/api/v1`. An identical retry on the same draft returns its existing revision. An interrupted upload can leave an unreferenced content-addressed object. Retry the same package to reuse it. Run `python tests/problem_bank.py` on a disposable stack with Go installed to exercise publication through the website proxy, including a failing oracle and a correction that fails a boundary case.

## Student archive and operational health

From the signed-in home page, open **Event archive and practice** and choose an IST month. A closed daily event or contest in the student's event-month division exposes its examples, starter code and editorial. The archive uses the latest approved correction. Each practice receipt pins the version submitted. Practice runs use the same isolated judge and retry protocol as ranked runs, with ranked jobs served first. With judging disabled, receipts stay queued.

**My history and championship winners** lists the student's ranked and practice receipts by submission month. Points follow the event month. A streak counts consecutive IST event dates with at least one positive qualifying ranked solve, including contest solves. A streak ending yesterday remains current until today ends. The winners list uses competitor numbers and preserves shared first places from the latest frozen snapshot in each division month.

**Operational health** requires the coordinator's event-management permission. It refreshes every ten seconds. Worker and scheduler heartbeats older than a minute appear stale. An expired lease or a ready job waiting five minutes appears with its receipt ID. The dashboard also shows internal-error verdicts, missing or overdue daily releases, and a cumulative count of conflicting replay batches and ingestion write failures. A disabled worker reports its mode while waiting for judge configuration.

See the [contest benchmark](benchmark.md) for load scenarios, database pool sizing and the queue alert threshold. The [recovery runbook](recovery.md) covers encrypted snapshots and restoring a stopped worker and scheduler.
