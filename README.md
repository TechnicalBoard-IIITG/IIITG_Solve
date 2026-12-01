# IIITGSolve

## Run the development stack

From a fresh checkout with Docker and the Compose plugin running, execute:

```sh
docker compose up --build -d --wait
```

Open the student shell at http://localhost:3000. The Go API serves liveness at http://localhost:8080/healthz and checks its PostgreSQL connection at http://localhost:8080/readyz. Set `FRONTEND_PORT` or `API_PORT` before starting Compose if a port is occupied.

Compose applies numbered SQL migrations before starting the API. Inspect migration output with `docker compose logs migrate`. Reapply pending migrations with `docker compose run --rm migrate`. PostgreSQL and the internal S3 development fixture use named volumes. Stop the stack with `docker compose down` to retain their data.

The worker and scheduler are process skeletons. The internal mock judge returns a fixed verdict without running code. The S3 fixture uses bucket `iiitgsolve-private` on the Compose network and emulates storage for local tests. The local credentials and fixtures are for development.
