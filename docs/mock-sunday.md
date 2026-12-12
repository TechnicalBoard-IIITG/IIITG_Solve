# No-prize mock Sunday

The local drill tests the application with synthetic accounts. The volunteer rehearsal still requires a staffed staging environment, approved content and verified judge isolation. Keep prizes disabled for both.

## Repeat the local drill

1. Follow steps 1–5 of the [benchmark setup](benchmark.md) with a fresh disposable database, private fixture bucket, local TLS judge fixture and the API and worker on that database. Leave the scheduler stopped. Use the same Python environment for the fixture and driver.
2. Start the production build of the frontend locally. Its default rewrite expects the API at `http://api:8080`. Use the Compose network or map that hostname to the disposable API in the frontend's environment. Check that the site's `/api/v1/me` returns 401 before login.
3. From the repository root, run the following. Set `MOCK_BROWSER` to a Chromium executable to use an installed browser and skip the browser installation command.

```sh
python -m pip install playwright==1.66.0
python -m playwright install chromium
export MOCK_SITE=http://127.0.0.1:3000
python tests/benchmark/mock_sunday.py
```

The driver uses preverified sessions, two students, a coordinator and three reviewers. The coordinator schedules both divisions through the API. The driver moves the event windows onto the test clock after registration. Each pool contains five synthetic copies of one arithmetic exercise with simulated approval. Each draw leaves one unused draft. Students use the keyboard in separate browser contexts to register, use the plain-text editor, submit, respond and appeal. Staff actions and stale requests use the same site's API. A failure exits nonzero. Retain the failed stack privately for diagnosis and use a fresh database for each rerun.

The TLS fixture checks the expected source, case input, language, resource limits and disabled networking flag. It rejects extra payload fields, cookies and Authorization headers on submission. It returns canned outputs without executing code. Only the isolated staging test can establish runtime behaviour.

## Coordinator runbook for the volunteer rehearsal

| When | Owner and checks |
| --- | --- |
| Before registration | The lead confirms institutional permission, volunteer consent, published [rules](beta-rules.md), monitoring notice, retention, appeal deadline, private contact channel, accessibility support and no prizes. Assign a coordinator, platform operator and three distinct reviewers. Keep prior reviewers out of appeal decisions. |
| Before scheduling | The content lead verifies provenance, independent approval, private objects, limits, examples and hidden cases for the [inventory](beta-content.md). Check four eligible problems plus a spare per division after excluding daily assignments and reserves. The draw is random. Verify the actual slot mix and unused versions after scheduling. Protect spare inventory from intervening draws. Postpone if content or coverage is inadequate. |
| Before opening | The platform operator verifies the [isolated judge](judging.md), live Python and C++ receipts, firewall results, worker and scheduler heartbeats, queue, replay ingestion and [recovery](recovery.md). Record build, policy versions and checks privately. Stop if isolation, permissions or recovery are unverified. |
| Registration | In Sunday contests schedule junior and senior for the intended Sunday. Check both rule versions and 20:00–21:30 IST windows. Volunteers sign in with rostered accounts, accept the rules and confirm problem links stay hidden before opening. |
| During play | Volunteers navigate using Tab, Shift+Tab, Space and Enter. Check visible focus, labels, plain-text editing, language choice, receipt announcements and reconnects. Ask a question, publish a division-safe answer and check the other division. Collect browser, assistive technology, failed task and expected behaviour privately. |
| Incident | Pause one division in Event operations with a public reason. Verify the other division continues. Check stale attempts and questions fail. Refresh after a revision conflict. Extend to an explicit IST deadline before expiry, resume and check the new time. Correct only to an independently approved version of the same draft. Rejudge the affected slot and reconcile receipt generations and points. |
| Review | Use an agreed synthetic case. Check evidence access, notice, response and a private evidence entry. Require a different reviewer for approval. Have the student appeal and a third reviewer decide independently. Verify the outcome and score before closing review. Never make a real allegation for a drill. |
| Rollback and close | Cancel only the designated disposable event. Cancellation is terminal. Check entry is closed, pending answers cannot publish, ranks disappear, original awards remain and net points return to zero. For infrastructure failure isolate the stack and follow the recovery guide on a fresh target. Preserve evidence, reconcile receipts and obtain operator sign-off before switching traffic. |

Record the build, time, division, owner, impact, reproduction steps, correction and retest result for each finding. Keep participant data, source and evidence out of public reports. Block launch for privacy or isolation failures, inaccessible required actions, missing receipts, incorrect scores or unresolved appeals. Confirm next-event inventory again after the rehearsal.

## Local evidence, 13 December 2026 IST

Production Next.js build, headless Brave via Playwright, Go API and worker, PostgreSQL 17, local TLS object storage and Judge0 protocol simulator. Both divisions completed keyboard registration, monitored submission, replay reconstruction, rejudge and independent appeal. Four accepted generations produced two original 100-point awards. Both cancellations left zero net points. Prior reviewers received 403 on appeal and a stale resume received 409.

| Finding before fix | Retest |
| --- | --- |
| A stale form could submit a new question during a pause. | Both divisions returned 404 while paused. Existing pending questions remained available for coordinator handling until cancellation. |
| Pending questions survived in the coordinator queue and a late answer published after cancellation. | Cancelled questions disappeared from the queue. Both late answers returned 409. |
| The cancelled board showed rank one at zero points. | Both cancelled boards returned empty standings. Original awards and reversals remained auditable. |

Open checks include volunteer feedback, coordinator handoff, independently reviewed real inventory and reserves, live sandbox and firewall evidence, the full staging load run and off-host restore. No release approval is implied by this drill.
