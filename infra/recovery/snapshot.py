"""Make an encrypted PostgreSQL + private object snapshot, or verify a fresh restore."""

import argparse
import gzip
import hashlib
import io
import json
import os
import subprocess
import tarfile
import tempfile
import time
from datetime import UTC, datetime
from pathlib import Path

import boto3
import psycopg
from botocore.config import Config

COUNTS = """SELECT json_build_object(
    'users',(SELECT count(*) FROM users),
    'submissions',(SELECT count(*) FROM submissions),
    'practice',(SELECT count(*) FROM practice_submissions),
    'pending',(SELECT count(*) FROM submission_outbox),
    'daily_awards',(SELECT count(*) FROM score_ledger),
    'contest_awards',(SELECT count(*) FROM contest_awards),
    'replay_batches',(SELECT count(*) FROM replay_batches),
    'matched',(SELECT count(*) FROM replay_checks WHERE status='match'),
    'holds',(SELECT count(*) FROM replay_holds),
    'snapshots',(SELECT count(*) FROM championship_snapshots),
    'audit',(SELECT count(*) FROM audit_logs))"""


def references(db):
    # Only include live references in the exported database snapshot. Retired
    # recordings and orphaned object versions must not return on restore.
    rows = db.execute("""SELECT DISTINCT 'problems/sha256/'||digest||'.json', digest FROM problem_versions
                         UNION ALL SELECT object_key,encode(digest,'hex') FROM replay_batches""")
    return dict(rows)


def check_payload(key, data, expected):
    content = gzip.decompress(data) if key.startswith("replay/") else data
    if hashlib.sha256(content).hexdigest() != expected:
        raise ValueError(f"Checksum mismatch for {key}")


def fetch(store, bucket, key, digest):
    data = store.get_object(Bucket=bucket, Key=key)["Body"].read()
    check_payload(key, data, digest)
    return data


def file_hash(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def backup(db, store, bucket, destination):
    recipient = os.environ["AGE_RECIPIENT"]
    if destination.exists():
        raise FileExistsError(destination)
    with tempfile.TemporaryDirectory(dir=destination.parent) as scratch:
        work = Path(scratch)
        with db.transaction():
            db.execute("SET TRANSACTION ISOLATION LEVEL REPEATABLE READ, READ ONLY")
            snapshot, captured = db.execute("SELECT pg_export_snapshot(),transaction_timestamp()").fetchone()
            counts = db.execute(COUNTS).fetchone()[0]
            keys = references(db)
            # pg_dump shares the transaction's visibility boundary. No plaintext dump on disk.
            with subprocess.Popen(
                ["age", "-r", recipient, "-o", work / "database.age"], stdin=subprocess.PIPE
            ) as encrypt:
                subprocess.run(["pg_dump", "-Fc", "--snapshot", snapshot], stdout=encrypt.stdin, check=True)
            if encrypt.returncode:
                raise RuntimeError("Database encryption failed")
        with (
            subprocess.Popen(
                ["age", "-r", recipient, "-o", work / "objects.age"], stdin=subprocess.PIPE
            ) as encrypt,
            tarfile.open(mode="w|", fileobj=encrypt.stdin) as archive,
        ):
            for key, digest in keys.items():
                data = fetch(store, bucket, key, digest)
                header = tarfile.TarInfo(key)
                header.size = len(data)
                archive.addfile(header, io.BytesIO(data))
        if encrypt.returncode:
            raise RuntimeError("Object encryption failed")
        manifest = {
            "captured": captured.isoformat(),
            "counts": counts,
            "objects": len(keys),
            "hashes": {name: file_hash(work / name) for name in ("database.age", "objects.age")},
        }
        subprocess.run(
            ["age", "-r", recipient, "-o", work / "manifest.age"],
            input=json.dumps(manifest).encode(),
            check=True,
        )
        work.rename(destination)
    return manifest


def restore(db, store, bucket, source):
    if not db.info.dbname.startswith("iiitgsolve_restore_") or not bucket.startswith("iiitgsolve-restore-"):
        raise ValueError("Use a fresh iiitgsolve_restore_* database and iiitgsolve-restore-* bucket")
    if db.execute("SELECT EXISTS(SELECT FROM pg_class WHERE relnamespace='public'::regnamespace)").fetchone()[
        0
    ]:
        raise ValueError("Restore database is occupied")
    if store.list_objects_v2(Bucket=bucket, MaxKeys=1).get("Contents"):
        raise ValueError("Restore bucket is occupied")
    decrypt = ["age", "-d", "-i", os.environ["AGE_IDENTITY"]]
    manifest = json.loads(subprocess.check_output([*decrypt, source / "manifest.age"]))
    for name in ("database.age", "objects.age"):
        if file_hash(source / name) != manifest["hashes"][name]:
            raise ValueError(f"Damaged backup file {name}")
    # Authenticate the complete dump before sending it to PostgreSQL.
    with tempfile.TemporaryFile() as dump:
        subprocess.run([*decrypt, source / "database.age"], stdout=dump, check=True)
        dump.seek(0)
        subprocess.run(
            [
                "pg_restore",
                "--no-owner",
                "--single-transaction",
                "--exit-on-error",
                "--dbname",
                db.info.dbname,
            ],
            stdin=dump,
            check=True,
        )
    if db.execute(COUNTS).fetchone()[0] != manifest["counts"]:
        raise ValueError("Database reconciliation failed")
    keys = references(db)
    if len(keys) != manifest["objects"]:
        raise ValueError("Object inventory mismatch")
    with subprocess.Popen([*decrypt, source / "objects.age"], stdout=subprocess.PIPE) as stream:
        with tarfile.open(mode="r|", fileobj=stream.stdout) as archive:
            for member in archive:
                key = member.name
                if not member.isfile() or key not in keys:
                    raise ValueError("Unexpected archive entry")
                digest = keys.pop(key)
                data = archive.extractfile(member).read()
                check_payload(key, data, digest)
                store.put_object(
                    Bucket=bucket,
                    Key=key,
                    Body=data,
                    ContentType="application/gzip" if key.startswith("replay/") else "application/json",
                )
                fetch(store, bucket, key, digest)
        # Consume tar padding and require age to authenticate the final block.
        while stream.stdout.read(65536):
            pass
    if keys or stream.returncode:
        raise ValueError("Incomplete object restore")
    return manifest


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("backup", "restore"))
    parser.add_argument("directory", type=Path)
    args = parser.parse_args()
    os.umask(0o077)
    started = datetime.now(UTC)
    timer = time.monotonic()
    scheme = "http" if os.getenv("S3_LOCAL_HTTP") == "true" else "https"
    store = boto3.client(
        "s3",
        endpoint_url=scheme + "://" + os.environ["S3_ENDPOINT"],
        region_name="us-east-1",
        aws_access_key_id=os.environ["S3_ACCESS_KEY"],
        aws_secret_access_key=os.environ["S3_SECRET_KEY"],
        config=Config(request_checksum_calculation="when_required", s3={"addressing_style": "path"}),
    )
    action = backup if args.action == "backup" else restore
    with psycopg.connect(autocommit=True) as db:
        manifest = action(db, store, os.environ["S3_BUCKET"], args.directory)
    duration = time.monotonic() - timer
    result = {
        "action": args.action,
        "elapsed_seconds": round(duration, 2),
        "captured": manifest["captured"],
        "objects": manifest["objects"],
        "counts": manifest["counts"],
    }
    if args.action == "restore":
        age = (started - datetime.fromisoformat(manifest["captured"])).total_seconds()
        result["snapshot_age_at_start_seconds"] = round(age, 2)
        result["within_targets"] = 0 <= age <= 86400 and duration <= 14400
    print(json.dumps(result))
    if not result.get("within_targets", True):
        raise SystemExit(1)


if __name__ == "__main__":
    main()
