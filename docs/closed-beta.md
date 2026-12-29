# Closed beta deployment and handover

**Status on 13 December 2026 — hold.** No live event has been authorised, deployed or reconciled. The [launch record](launch-record.md) separates local evidence from the remaining decisions. The release is for rostered students with no prizes.

## Operator deployment guide

Use a dedicated host behind a college-controlled HTTPS gateway. Use the standalone [beta Compose file](../infra/beta/compose.yaml) with reviewed images built from [backend](../backend/Dockerfile) and [frontend](../frontend/Dockerfile) at the same revision. The repository root Compose file uses local credentials, mock services and insecure local cookies. Keep those services and their data out of the release environment.

1. Obtain the written approvals in the launch record. Confirm that institutional IT authorises the implemented email OTP flow and the implicit TLS relay for `iiitgsolve@iiitg.ac.in`. If OIDC is required, hold launch for that integration. Keep real rosters and student traffic out of rehearsals.
2. Provision a private PostgreSQL 17 database. Use a separate migration owner and three fresh LOGIN roles named `iiitgsolve_api`, `iiitgsolve_worker` and `iiitgsolve_scheduler`. Give them separate random passwords, no ownership, inherited memberships or administrative privileges. Apply numbered migrations through 42 using the project's migration runner, then apply [beta grants](../infra/beta/grants.sql) as owner. The wrapper checks roles and prize tables before including shared grants in restricted mode. Never run the development grant file directly on this database.
3. Provision a private S3-compatible bucket. Grant the API access to read and write problem and replay objects, the worker read access to problem objects, and the scheduler list and delete access for replay versions. Configure encrypted storage and independent [backup and restore](recovery.md). Verify certificate chains for the database, relay, storage and judge from the release images. Install institutional roots in the images if needed.
4. Prepare [isolated judging](judging.md) separately. Restrict judge access to the worker via deployment network policy. Compose alone cannot enforce host egress restrictions. Keep application credentials off the judge. Verify live Python, C++ and timeout cases and record isolation evidence before admitting students.
5. Supply the variables below via restricted operator environment or a mode 0600 file outside the repository. Restrict Docker and host access as container environments contain secrets. Use single quotes around values containing dollar signs in a Compose env file. Never attach expanded Compose output to reports.

| Variables | Source |
| --- | --- |
| `BACKEND_IMAGE`, `FRONTEND_IMAGE` | Reviewed image references pinned by digest |
| `BETA_APPROVAL_REF`, `REPLAY_RETENTION_DAYS` | Private sign-off reference and approved whole days from 1 to 3650. The reference is an operator assertion. Software cannot verify college approval. |
| `PGHOST`, `PGPORT`, `PGDATABASE` | Private certificate hostname, port (default 5432) and database name |
| `S3_ENDPOINT`, `S3_BUCKET`, `SMTP_ADDRESS` | Storage host and port without scheme, bucket name, trusted mail host and port |
| `API_DB_PASSWORD`, `API_STORAGE_KEY`, `API_STORAGE_SECRET` | API credentials. Supply the same three suffixes with prefixes `WORKER_` and `SCHEDULER_` for their separate credentials. |
| `JUDGE0_URL`, `JUDGE0_TOKEN` | Private HTTPS endpoint and worker-only token |

Run from the repository root with the migration owner connection supplied separately to psql. Keep public access closed during provisioning. The first command tests the template with synthetic values.

```sh
python3 tests/beta_config.py
psql -X -f infra/beta/grants.sql
docker compose --env-file /run/iiitgsolve/beta.env -f infra/beta/compose.yaml config --quiet
docker compose --env-file /run/iiitgsolve/beta.env -f infra/beta/compose.yaml pull
docker compose --env-file /run/iiitgsolve/beta.env -f infra/beta/compose.yaml up -d --wait validator api frontend worker
```

Keep the gateway restricted to operators until smoke checks pass. Proxy to loopback port 3000. Preserve same-origin cookies and streaming responses. Disable shared caching of API traffic, redact credentials and request bodies, rate-limit login and write bursts, and allow the 8 MiB package upload. Verify HTTPS-only cookies, denial of unauthenticated requests, role separation and the absence of mock and prize routes. Check API readiness and the worker heartbeat. A successful database ping alone cannot establish judge readiness.

### Known dependency advisory

`npm audit --omit=dev` reports two DOMPurify advisories (one high, one moderate) through `monaco-editor` 0.58.0, the latest release checked on 29 December 2026. Both concern DOMPurify's `SAFE_FOR_TEMPLATES` option, which the shipped Monaco source does not enable. The project default for the closed beta is to keep Monaco, with the plain-text editor always available. This is a default taken during development, not a security sign-off; the platform and independent reviewers can overrule it before launch.

Upgrade Monaco as soon as a release bundles DOMPurify later than 3.4.18. Before then, switch students to the plain-text editor if Monaco starts using that option or a new advisory reaches the editor. `npm audit fix --force` downgrades Monaco to 0.53.0, so do not run it.

## Administrator manual

Use the approved roster importer with a separate restricted operator connection. Run the backend image's `roster` command with CSV on standard input as described in [roster management](development.md#try-student-sign-in-locally). Omitted rows stay active. Explicitly deactivate departures. Test first-year and senior access before opening registration. Follow [staff bootstrap and dual approval](development.md#staff-access-and-approvals) with two authorised administrators. Assign setters, reviewers, coordinator and independent appeal staff. Keep prize permissions unassigned.

Schedule the first Sunday draws and set aside daily reserves **before starting the scheduler** so daily planning cannot consume the contest inventory. Check the plan against the [content register](beta-content.md). Use [daily operations](development.md#operate-the-daily-schedule) for pool shortages. Start the scheduler with the same Compose arguments and `up -d --wait scheduler`. Confirm both heartbeats, the approved replay expiry setting, release times, queue wait and any outstanding failures in Operational health. Record exceptions before opening the gateway.

Follow the [Sunday runbook](mock-sunday.md) for registration, incidents and appeals. Keep mock cancellation exercises on disposable systems. On a live event, close normally and wait for judging. Select the event in Event operations and choose **Check event results**. Save the report privately. Check the exact event ID and revision, expected slots, receipts, distinct accepted solves, points and review outcomes. Investigate any mismatch, queued work, judge error or open case. Correct through approved revisions and rejudging. Repeat the check after changes and at appeal expiry. Sign off in the launch record. [Month closure](development.md#championship-closure-and-prize-rehearsals) is a separate step.

If a release fails, stop new entry at the gateway, pause affected events when possible and preserve receipts and audit evidence. Stop affected writers, record the last good image digests and migration version, and deploy the previous compatible image pair. If schema or data recovery is needed, restore on a fresh target, reconcile newer receipts and verify evidence before switching traffic. Avoid destructive migration reversal on the original database. Reopen only with platform and coordinator sign-off.

## Setter and reviewer guide

Work in the private bank. Use original or licensed material, record provenance, and declare prior access. Follow [package authoring and validation](development.md#prepare-and-approve-a-problem) for the independent reference and oracle, binaries, examples, boundary cases, hidden tests and editorial. Check both language wrappers and resource limits on the isolated judge. A different reviewer rebuilds the sources, independently checks answers and approves the exact version. Record version IDs privately. Repeat the process for each reserve. The Sunday draw selects randomly from eligible drafts. Verify the actual selections and remaining spares. Only an approved revision of the same draft can correct a scheduled slot.

## Privacy and integrity policy for approval

Publish the approved rules, privacy contact, accessibility route, retention periods and response and appeal deadlines before registration. Describe eligibility data, source, receipts, scoring and the in-page monitoring listed in the [requirements](requirements.md). Explain who can see each record. Keep roster and review data private. Standings use competitor numbers. A student can read their own receipts and respond to notices. Authorised reviewers can inspect evidence through audited access. Require two reviewers for disqualification and an independent appeal decision. A gap, focus change or similarity alone cannot establish misconduct.

Apply the approved [replay retention and hold process](development.md#ranked-editor-replay). Document each hold, review its continuing need and release it when authorised. Verify deletion and retained receipt history. Replay expiry does not erase roster records, submission source, case records, audit history or backups. Obtain and implement separate retention and correction procedures for those records before collection. Report unintended disclosure to the designated institutional contact, restrict access, preserve relevant evidence and record resolution privately.

No cash transfer facility is included. The closed-beta API excludes prize rehearsal routes. Any future cash release requires a separate decision on funding, allocation, conflicts and payout controls, plus an independent review.
