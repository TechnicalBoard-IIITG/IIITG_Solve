# Contest benchmark and recovery drill

The December 12, 2026 local rehearsal passed the one-minute workload after two changes. The full 90-minute staging run with an isolated Judge0 host remains open. The measurements below cover one shared development host. They cannot establish hosted capacity, real compiler performance or cross-host recovery time.

## Measured results

Each run used a fresh database. A ten-second entry ramp preceded a one-minute interval with 500 signed-in participants, split evenly across junior and senior. Each division had four slots. The driver synchronized the first contest refresh, then alternated contest and monthly standings every five seconds per student. Each student uploaded a replay batch every ten seconds and an additional batch when a submission fell between uploads. Groups of 25 submitted at the start and approximately 15, 30 and 45 seconds later. Each successful run included 3,050 replay batches, 100 submission POSTs and 100 private receipt GETs.

| Run | API calls | HTTP errors | API p50 / p95 / p99 (ms) | Queue p50 / p95 (ms) | Accepted / planned | Host CPU mean / peak | Peak host RAM |
|---|---:|---:|---:|---:|---:|---:|---:|
| Original pool | 12,223 | 721 | 3.29 / 165.20 / 311.61 | 412 / 783 | 83 / 100 | 13.3% / 48.3% | 9.68 GiB |
| Pool capped at 24 | 12,250 | 0 | 3.86 / 324.18 / 772.50 | 651 / 1,580 | 100 / 100 | 18.8% / 83.2% | 9.60 GiB |
| Prepared contest query and reused gzip writers | 12,250 | 0 | 2.41 / 127.11 / 298.92 | 589 / 1,164 | 100 / 100 | 9.4% / 38.7% | 9.69 GiB |
| Independent repeat with the same changes | 12,250 | 0 | 2.77 / 162.25 / 379.34 | 518 / 1,665 | 100 / 100 | 14.1% / 49.0% | 10.56 GiB |

Both successful runs matched all 100 receipts to their replay markers and awarded points once per receipt. In the first successful run queue p99 was 1,353 ms, maximum 1,391 ms. The outbox drained. The API and queue gates are strictly below 300 ms and 30 seconds respectively at p95. A run also fails on request errors, missing participants, missing or incorrect verdicts, replay mismatches, wrong language mix, duplicate or missing awards, missing first-lease observations, pending jobs or a load interval overrun above two seconds.

| First successful run by route | Calls | p50 (ms) | p95 (ms) |
|---|---:|---:|---:|
| Account | 500 | 1.06 | 1.43 |
| Contest list including standings | 4,000 | 2.24 | 250.30 |
| Register | 500 | 1.10 | 1.47 |
| Problem | 500 | 16.17 | 20.88 |
| Start replay | 500 | 2.60 | 3.34 |
| Replay batch | 3,050 | 3.09 | 148.48 |
| Submit | 100 | 3.76 | 148.02 |
| Receipt | 100 | 1.00 | 81.44 |
| Monthly standings | 3,000 | 1.99 | 3.16 |

The API timer runs from request dispatch through response decoding and includes setup, failed requests and network time. External sign-in and queue drain are outside this timer. Queue wait runs from outbox availability to the first lease for each evaluation generation. Retries and later cases do not add samples. Percentiles use nearest rank. CPU and used RAM are sampled on the generator host every second from participant entry to workload completion. They include other host activity.

The initial synchronized refresh exhausted PostgreSQL connection slots. There were 392 failed contest reads, 321 failed batch writes, seven failed submissions and one failed receipt read. The missing acknowledgements correspond to the same failed writes. Ten submissions were skipped because their batches failed. Fast failures reduced the aggregate p95. The API now caps open and idle connections at 24 per process with a five-minute idle timeout. Set `API_DB_CONNECTIONS` to share the database budget across replicas, workers, scheduler and operations.

With the cap, contest p95 reached 622.26 ms. A sample PostgreSQL plan took 3.02 ms to plan and 3.77 ms to execute, including ranking and serializing 250 participants. The API now prepares the contest query once for reuse across pooled connections. Each request still evaluates division access, registration, standings and private questions in its own transaction. Replay compression reuses reset gzip writers between uploads. The last two changes were measured together.

## Repeat the workload

The local run used Linux on an Intel Core i5-13420H with 12 logical CPUs, PostgreSQL 17.12 with 100 connections, the Go API, one worker, S3rver 3.7.1 with TLS and the loopback Judge0 fixture. The generator contacted the API directly. It used 60 Python and 40 C++ submissions, with 4 seconds CPU, 128 MiB RAM and 512 bytes output per case. The triangular fixture includes compiled Go WASI reference and oracle artifacts. Each submission exercises an example, a boundary case and a hidden case. The TLS fixture answers known inputs after 25 ms for Python or 60 ms for C++ per case. It never executes student programs.

1. Use a disposable application stack. Install Python 3.11 or later, the project Go toolchain and PostgreSQL client tools. Create a virtual environment and install `python -m pip install -r tests/benchmark/requirements.txt`. Run commands from the repository root.
2. Set standard libpq variables for the fixture owner, including `PGHOST`, `PGPORT`, `PGUSER` and a new `PGDATABASE` starting with `iiitgsolve_bench_`. Supply credentials through the environment or a protected passfile. Set up an empty S3-compatible bucket starting with `iiitgsolve-bench`. Configure `S3_ENDPOINT` as host and port, `S3_BUCKET`, `S3_ACCESS_KEY` and `S3_SECRET_KEY`. The default is HTTPS. For a private CA, configure `AWS_CA_BUNDLE` for Python and `SSL_CERT_FILE` for Go.
3. Create the database and apply migrations. The grant script provisions development roles and passwords for disposable environments only. On staging, provision equivalent permissions with staging-managed secrets.

```sh
createdb "$PGDATABASE"
cat migrations/*.up.sql infra/dev-api-grants.sql | psql -Xq -v ON_ERROR_STOP=1
go -C backend build -o /tmp/iiitg-benchmark-bin/ ./cmd/api ./cmd/worker ./cmd/scheduler
```

4. Start the API and worker in separate processes with their respective `DATABASE_URL` values targeting this database as `iiitgsolve_api` and `iiitgsolve_worker`. Point the driver at the API origin via `BENCH_API`, for example `http://127.0.0.1:8080`. Leave the scheduler stopped during seeding and the interruption exercise. The fixture supplies preverified sessions, synthetic approvals and both contests. It exercises registration, authorization and judging through the application.
5. For staging, follow the [judge setup](judging.md) and use the isolated worker's private TLS endpoint and token. For a local rehearsal set `JUDGE0_URL=https://127.0.0.1:49358`, a fixture-only `JUDGE0_TOKEN`, and `FIXTURE_CERT` and `FIXTURE_KEY` for a trusted loopback certificate with IP SAN 127.0.0.1. Run `python tests/benchmark/judge_fixture.py` before starting the worker.
6. Choose one scenario per fresh database. The driver prints JSON to stdout. The full scenario allows a minute for entry before the measured 90 minutes. Use a fresh stack if a run is interrupted. For a distributed run, also record CPU and memory on the application, database, storage and judge hosts.

```sh
python tests/benchmark/contest.py --smoke
python tests/benchmark/contest.py
python tests/benchmark/contest.py --minutes 90
```

The smoke scenario uses 20 students and four bursts of five. The default uses 500 students and one minute. The long scenario repeats the burst schedule, rotating submitters while keeping each student on the same slot. Repeated accepted solves test award deduplication. Inspect **Operational health** for the 15-minute first-lease p95. The dashboard alerts at 30 seconds or when an unleased ready job has waited 30 seconds. Check worker heartbeat and internal errors before increasing worker capacity. Repeat the same scenario after a change.

## Recovery results

The [recovery runbook](recovery.md) was exercised with a new PostgreSQL database and a new S3 bucket on the same host. A junior slot rejudge left 13 jobs pending. The scheduler was offline for one synthetic daily deadline. The encrypted backup took 4.67 seconds. At restore start the snapshot was 29.20 seconds old. Database and object restoration with read-back verification took 9.29 seconds. Total elapsed time through API readiness, scheduler catch-up and worker reconciliation was 12.67 seconds. Database and bucket provisioning had already finished.

The restore recovered 502 accounts, 100 submissions, 100 awards, 3,050 replay batches and eight problem objects. All 100 replay links matched. The scheduler recorded the missed window. The worker drained the 13 jobs, leaving 113 verdict generations, 100 awards and 24,600 net points. A second restore into the occupied database failed before writing. A truncated encrypted object archive failed checksum validation and left the fresh database empty.

An independent repeat captured the same inventory in 4.75 seconds, began restoration with an 8.95-second-old snapshot and restored the data in 10.65 seconds. The services and ledger passed the same checks in 14.10 seconds total.

The measured age and recovery time were inside the proposed 24-hour and four-hour targets for this fixture. A scheduled backup history, off-host retrieval, infrastructure provisioning, traffic cutover and the real judge require a staging exercise before launch.
