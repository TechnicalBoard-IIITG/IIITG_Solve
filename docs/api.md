# Closed-beta API contract

Use the same HTTPS origin as the website. All paths below are relative to `/api/v1`. IDs are UUIDs unless indicated. Send JSON objects with `Content-Type: application/json`. Keep the HttpOnly session cookie and send `X-CSRF-Token` from `GET /me` on authenticated POSTs. Do not cache private responses. The default successful response is JSON with status 200. Errors include 400 for invalid input, 401 for missing access to a session, 403 for denied actions, 404 for unavailable resources, 409 for conflicts and 503 for unavailable dependencies. Error bodies can be plain text.

## Student flow

| Request | Contract |
| --- | --- |
| POST `/auth/code`, POST `/auth/verify` | Request with `email` and retain the browser challenge cookie. The 202 response does not confirm delivery. Verify with `email` and an eight-digit `code` string within ten minutes. Success sets the session and returns 204. |
| GET `/me`, GET `/me/access`, POST `/auth/logout` | Profile returns email, division and CSRF token. Access returns ID, permissions and `closed_beta`. Logout revokes the current session and returns 204. |
| GET `/notifications`, `/event-notices`, `/potd/today`, `/contests` | Division feed, incident notices, daily availability and contest list. Contests include server time, policy, registration, visible slots, clarifications and provisional standings. |
| POST `/contests/{id}/register`, `/contests/{id}/questions` | Accept the displayed `policy_id` with `accepted: true`. Send a `question` of up to 500 characters while open. |
| GET `/events/{id}/window`, `/events/{id}/problem` | Use the daily event or individual contest slot ID. Check the server window and revision before loading the released statement, examples, limits and starters. |
| POST `/replay/sessions`, `/replay/{id}/batches` | Supply client `id`, `event_id`, `notice_version` 1 and explicit `accepted`. Send `first_seq` and `events`, retaining the returned `last_seq`. See [recording limits and retries](development.md#ranked-editor-replay). |
| POST `/submissions`, `/practice` | Send a UUID `Idempotency-Key`, `event_id`, `language` (python or cpp) and `source` up to 65536 bytes. Ranked beta requests require `replay` with `session_id`, `last_ack` and lowercase hex `source_sha256` of UTF-8 source. Practice omits replay. Retry identical requests with the same key. A 202 receipt contains id, event_id, version_id, received_at and state. |
| GET `/submissions/{id}`, `/submission-sources/{id}`, `/practice/{id}` | Owner-only ranked status, ranked source and unranked status. A receipt confirms intake. Judging can finish after close. |
| GET `/standings`, `/standings/live`, `/submissions/{id}/live` | Current monthly board and two server-sent event streams. Recover from interruption by fetching the corresponding JSON snapshot. |
| GET `/archive?month=YYYY-MM`, `/archive/{id}`, `/me/history?month=YYYY-MM`, `/winners` | Closed targets, editorial and examples, personal summary and latest frozen division winners. Each history attempt carries the `target_id` of its problem. |
| GET `/integrity`, POST `/integrity/{id}/actions` | Read personal notices and submit `action` (respond or appeal) with a `note`. Reviewer transitions on the same route require separate permissions. |

## Staff flow

Prefix the following paths with `/admin`. Server-side permission checks apply to every request.

| Request | Contract |
| --- | --- |
| GET and POST `/role-changes`, POST `/role-changes/{id}/decision`, GET `/audit?before=…` | Propose and independently decide changes, then inspect the paginated audit log. See [staff procedures](development.md#staff-access-and-approvals). |
| GET and POST `/drafts`, GET `/drafts/{id}` and `/drafts/{id}/conflicts`, POST `/drafts/{id}/review` and `/drafts/{id}/versions` | Create a statement, inspect access and submit a private immutable package. |
| GET `/versions` and `/versions/{id}`, POST `/versions/{id}/validate` and `/versions/{id}/approve` | Validate and independently approve the exact [package revision](development.md#prepare-and-approve-a-problem). |
| GET `/potd`, POST `/potd/reserves/{id}` and `/potd/{id}/resolve` | Inspect schedule, reserve a version or resolve an empty daily event with action cancel or reserve and matching version_id. |
| POST `/contests`, GET `/contests/questions`, POST `/contests/questions/{id}` | Schedule using division and Sunday date (YYYY-MM-DD). Publish an answer to a pending question. |
| GET `/health`, POST `/announcements`, POST `/settings` | Operational report, seven-day announcement with division, title and body, or future policy with kind, division, date, minutes, points array and reason. |
| GET `/events`, POST `/events/{id}/actions` | Select the parent event. Send current revision, public reason and action. Extend takes an RFC 3339 deadline. Rejudge accepts an optional target_id. Correct requires target_id and version_id. Refresh on 409. |
| GET `/events/{id}/reconciliation` | Requires event.manage. Returns id, kind, division, local_date, state, revision, checked_at, problems, receipts, queued, judge_errors, open_cases, solves, mismatches, ledger_points, eligible_points and reconciled. See below. |
| GET `/replay?before=…`, `/replay/{id}?seq=…`, POST `/replay/{id}/hold` | Review session history, seek to a sequence and place or release an evidence hold. |
| GET and POST `/integrity`, GET `/integrity/{id}/evidence`, POST `/integrity/{id}/compare` | Open with submission_id and reason. Compare with another submission_id. Reviewer decisions use the shared integrity actions route outside the admin prefix. |
| POST `/championship/check`, `/championship/freeze`, `/championship/snapshots` | Send month (YYYY-MM) and division. Freeze takes the expected current version, initially zero. Read by snapshot version. |

The reconciliation report uses one database snapshot. It compares each distinct accepted student and target against the adjusted award, including missing or extra points. Eligible points exclude disqualified or upheld cases. Reconciliation requires a normally closed event, one daily or four contest targets, and zero queued receipts, internal errors, open cases and mismatches. A balanced cancellation remains cancelled. The report does not freeze standings or verify appeal expiry.

Development-only mock runs and prize rehearsal operations are absent in closed-beta mode. Internal probes `/healthz` and `/readyz` are on the API service outside the versioned prefix.
