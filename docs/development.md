# IIITGSolve developer guide

## Run the development stack

From a fresh checkout with Docker and the Compose plugin running, execute:

```sh
docker compose up --build -d --wait
```

Open the student shell at http://localhost:3000. The Go API serves liveness at http://localhost:8080/healthz and checks its PostgreSQL connection at http://localhost:8080/readyz. Set `FRONTEND_PORT` or `API_PORT` before starting Compose if a port is occupied.

Compose applies numbered SQL migrations before starting the API. Inspect migration output with `docker compose logs migrate`. Reapply pending migrations with `docker compose run --rm migrate`. PostgreSQL and the internal S3 development fixture use named volumes. Stop the stack with `docker compose down` to retain their data.

The worker and scheduler are process skeletons. The internal mock judge returns a fixed verdict without running code. The S3 fixture uses bucket `iiitgsolve-private` on the Compose network and emulates storage for local tests. The local credentials and fixtures are for development.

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

## Staff access

The API connects as `iiitgsolve_api`. Migrations, API grant provisioning and the roster operator run separately. The API login can append audit records and cannot update, delete or truncate them. The database owner remains a privileged operator.

For initial setup, roster two distinct authorised administrators and have each sign in once. In the database owner's psql session, call `SELECT bootstrap_staff('first@iiitg.ac.in', 'second@iiitg.ac.in');` using the actual verified addresses. This one-time operation records both grants and invalidates both sessions. Each administrator signs in again.

The staff controls are available through the API. Paths below start at `/api/v1`. For writes, use the session cookie, JSON content type and the `X-CSRF-Token` returned by `GET /me`.

| Operation | Endpoint and behaviour |
|---|---|
| Inspect own access | `GET /me/access` returns the account ID and effective permissions. |
| Propose a role change | `POST /admin/role-changes` with `target_id`, `role`, `action` (grant or revoke) and `reason` (staff_assignment, rotation or access_review). |
| Decide a proposal | `GET /admin/role-changes` lists pending requests. Another super admin posts `{"decision":"approve"}` or `{"decision":"reject"}` to `/admin/role-changes/{id}/decision`. The recipient cannot participate in either decision. |
| Work on a private draft | Setters post a `statement` to `/admin/drafts`. The author with setter access and authorised reviewers can read `/admin/drafts/{id}`. A different reviewer posts to `/admin/drafts/{id}/review` to sign off. Version validation and publication follow in Step 5. |
| Inspect conflicts | Coordinators and prize approvers use `GET /admin/drafts/{id}/conflicts` for the IDs of everyone who authored, opened or reviewed the draft. |
| Read source | `GET /submission-sources/{id}` checks ownership. Step 8 supplies sources through ranked submission intake. |
| Inspect the audit trail | Super admins use `GET /admin/audit`. Supply `?before=<last-id>` for the next page of up to 100 records. |

Run `python tests/access.py` on a fresh disposable stack before bootstrapping staff. It performs the one-time bootstrap using synthetic accounts and checks concurrent approvals, redaction, access revocation and the database privileges protecting audit records.
