# Encrypted backup and recovery runbook

The proposed recovery point is at most 24 hours before the incident. The proposed recovery time is at most four hours from interruption to verified service. The [benchmark report](benchmark.md) records the scope and results of the local drill.

## Prepare the operator host

Use Python 3.11 or newer, PostgreSQL client tools compatible with the server, and `age` and `age-keygen`. Install `python -m pip install -r tests/benchmark/requirements.txt` in an isolated environment. Run the commands below from the repository root. Keep database, S3 and recovery credentials in the operator's secret store.

- Set the libpq environment for the database to be read, including `PGHOST`, `PGPORT`, `PGUSER`, `PGDATABASE` and the passfile or credential provider. The backup login needs read access to every application table and sequence.
- Set `S3_ENDPOINT` to the private object host and port, plus `S3_BUCKET`, `S3_ACCESS_KEY` and `S3_SECRET_KEY`. The backup account reads all referenced packages and replay batches. The restore account also needs list, write and read-back access on its fresh bucket. Use `AWS_CA_BUNDLE` for a private CA. For an isolated HTTP development fixture only, set `S3_LOCAL_HTTP=true`.
- Generate a dedicated recovery identity with `age-keygen -o /protected/recovery.key` on the recovery host. Store it separately and give the backup service only its public recipient from `age-keygen -y /protected/recovery.key`. Set `AGE_RECIPIENT` to this public value.
- Keep the deployment configuration, application binaries or source revision, database roles, TLS trust and service secrets separately recoverable. The snapshot captures one database and its referenced objects. Cluster-wide roles, Judge0 state and deployment credentials require separate provisioning.

## Daily backups

Run the following job at least daily on a protected off-host volume. Use a distinct destination per attempt. For example, a scheduler can invoke it at 00:00 and 12:00 UTC to leave time for a retry within 24 hours. Configure the scheduler with the environment above and alert on nonzero exit, missing output or excessive age of the last complete snapshot.

```sh
python infra/recovery/snapshot.py backup "/protected/iiitgsolve/$(date -u +%Y%m%dT%H%M%SZ)"
```

The tool exports a repeatable-read snapshot shared by the PostgreSQL dump, row counts and object inventory. It checks the SHA-256 of each problem package and each decompressed replay batch against the database. It publishes a directory containing `database.age`, `objects.age` and `manifest.age` together after encryption succeeds. Keep all three together. Preserve the latest verified copy until a replacement is available. Apply the approved replay retention and evidence-hold policy to backup copies.

A missing object or digest mismatch fails the attempt. Check the source bucket, storage access, pending purges and database references. If expiry raced the inventory, repeat from a fresh snapshot. Retain the last successful backup while investigating.

## Restore into an isolated destination

1. Record the incident time and stop writers, including schedulers and workers, before cutover. Preserve the source for investigation. Choose the latest trusted complete backup captured before the failure. Provision the API, worker and scheduler database roles on the target cluster with independent credentials.
2. Set the target libpq environment. Create a fresh database named `iiitgsolve_restore_<run>` and an empty bucket named `iiitgsolve-restore-<run>`. Use the intended database owner for restore. Point S3 variables at the new bucket. Set `AGE_IDENTITY` to the recovery key file and `TMPDIR` to protected temporary storage large enough for the decrypted database dump.
3. Run the restore with all application services still stopped. The command checks encrypted file hashes before importing, runs PostgreSQL restore in one transaction, compares counts, and verifies every object after upload.

```sh
createdb "$PGDATABASE"
python infra/recovery/snapshot.py restore "$SNAPSHOT_DIR"
```

4. An age or duration target miss returns a nonzero exit with `within_targets` set to false. Preserve this evidence. For interrupted or failed imports, isolate the partial destination and retry using a new database and bucket. The tool refuses occupied destinations.
5. Reconcile pending submissions, immutable snapshots, evidence holds and score adjustments. In a live recovery, reconcile any later deletions, revoked sessions, eligibility changes and retained evidence before opening access. Check the isolated judge and previously leased jobs. A worker waits for lease expiry and resumes a saved remote token when present. Review internal errors through the coordinator dashboard.
6. Start the API, scheduler and worker against the restored database and bucket. Verify `/readyz`, worker and scheduler heartbeats, queue drain, a private receipt, standings and replay access. Review missed windows in **Operational health**. Route traffic only after the restored service passes checks. Keep a single active writer deployment.
7. Record incident time minus snapshot capture time and total elapsed time through service verification and traffic cutover. The tool reports snapshot age at restore start and data restore duration. Include provisioning, secret retrieval, service recovery and cutover in the operational measurement.

## Repeat the synthetic interruption drill

Complete a successful [contest workload](benchmark.md). Stop the worker and scheduler after the outbox drains. Run the following only against the disposable benchmark database.

```sh
psql -X -v ON_ERROR_STOP=1 -f tests/benchmark/interruption.sql
python infra/recovery/snapshot.py backup "$SNAPSHOT_DIR"
```

The fixture queues a second evaluation of the first junior slot and leaves an overdue daily release. Follow the isolated restore procedure. Once services are connected to the restored database and bucket, set `BENCH_API` to the restored API origin. Run `python tests/benchmark/verify_recovery.py` with the restored libpq environment. It allows three minutes for catch-up and checks readiness, fresh heartbeats, a missed-release alert, the pending generation, accepted verdicts, matched replays, award uniqueness and net points. Keep the original fixture stopped throughout this check.
