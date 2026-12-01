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
'@ | docker compose exec -T api roster
```

Open the student site, request a code for the demo address and read it in [the local Mailpit inbox](http://localhost:8025). Enter the eight-digit code in the same browser. The account view shows the assigned division. Use `MAIL_PORT` to change the inbox port. Run `python tests/eligibility.py` against a disposable local stack for the end-to-end checks. The suite creates synthetic records.

The roster command applies all rows in a CSV transaction. Each row updates the student's active status immediately. Deactivation revokes sessions. The effective month applies to the verified study year, which carries forward until a new effective month is supplied. Reimporting the same row is safe. Missing rows retain their previous status. The application resolves a membership on first access per Kolkata month, including a session that spans midnight. Published monthly assignments persist.

Only an authorised operator with database access should import real records. The Compose profile sends all email to Mailpit. Before enabling real institutional email, secure approval for the roster and sender, configure `SMTP_ADDRESS` with a trusted implicit-TLS relay authorised to send for the institution, serve the site over HTTPS and disable `AUTH_LOCAL_MAIL`. The API then requires secure cookies and verifies the relay certificate. Institutional OIDC remains a future integration if the college supplies a provider.

Keep project Markdown in `docs/`. Update the overview, roadmap and affected design or setup notes in the same change as the feature they describe.
