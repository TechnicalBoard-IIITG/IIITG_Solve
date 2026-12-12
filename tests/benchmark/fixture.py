"""Synthetic, short-lived accounts and two four-slot Sunday contests."""

import hashlib
import json
import os
import secrets
import sys
import tempfile
import uuid
from pathlib import Path

import boto3
from botocore.config import Config

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from problem_bank import program

SOURCES = {
    "python": "n = int(input())\nprint(n * (n + 1) // 2)\n",
    "cpp": "#include <iostream>\nint main(){int n;std::cin>>n;std::cout<<n*(n+1)/2;}\n",
}


def seed(db, users, minutes=None):
    """Omit minutes to leave five drafts per division for the coordinator draw."""
    if not db.info.dbname.startswith("iiitgsolve_bench_") or not os.environ["S3_BUCKET"].startswith(
        "iiitgsolve-bench"
    ):
        raise ValueError("Use an isolated iiitgsolve_bench_* database and iiitgsolve-bench* bucket")
    if db.execute("SELECT EXISTS(SELECT FROM users) OR EXISTS(SELECT FROM contests)").fetchone()[0]:
        raise ValueError("Use a fresh migrated fixture database per run")
    endpoint = (
        ("http" if os.getenv("S3_LOCAL_HTTP") == "true" else "https") + "://" + os.environ["S3_ENDPOINT"]
    )
    store = boto3.client(
        "s3",
        config=Config(request_checksum_calculation="when_required"),
        endpoint_url=endpoint,
        region_name="us-east-1",
        aws_access_key_id=os.environ["S3_ACCESS_KEY"],
        aws_secret_access_key=os.environ["S3_SECRET_KEY"],
    )
    folder = Path(__file__).resolve().parents[1] / "fixtures" / "triangular"
    with tempfile.TemporaryDirectory() as tmp:
        programs = {
            name + "_wasm": program(folder / (name + ".go"), Path(tmp)) for name in ("reference", "oracle")
        }
    package = {
        **programs,
        "statement": "Sum integers from 1 to n.",
        "constraints": "0 <= n <= 100",
        "reference_source": (folder / "reference.go").read_text(),
        "oracle_source": (folder / "oracle.go").read_text(),
        "difficulty": "easy",
        "topics": ["arithmetic"],
        "interface": "stdin",
        "provenance": "Synthetic benchmark fixture",
        "editorial": "Use n(n+1)/2.",
        "limits": {"time_ms": 4000, "memory_mib": 128, "output_bytes": 512},
        "templates": {"python": {"starter": "# Read n"}, "cpp": {"starter": "// Read n"}},
        "cases": [
            {"kind": kind, "input": n, "expected": result}
            for kind, n, result in [("example", "3", "6"), ("boundary", "0", "0"), ("hidden", "7", "28")]
        ],
    }
    tokens = [secrets.token_urlsafe(32) for _ in range(users)]
    with db.transaction():
        db.execute(
            """INSERT INTO users(email)
            SELECT 'bench-'||i||'@iiitg.ac.in' FROM generate_series(1,%s) AS i""",
            (users + 2,),
        )
        db.execute("""INSERT INTO student_roster(email,roll_number,active) SELECT email,email,true FROM users;
            INSERT INTO roster_years SELECT id,'2000-01-01',
            CASE WHEN substring(email from '[0-9]+')::int % 2=1 THEN 1 ELSE 3 END FROM student_roster""")
        db.execute(
            """INSERT INTO sessions(token_digest,user_id,expires_at)
            SELECT sha256(convert_to(token,'UTF8')),u.id,now()+interval '3 hours'
            FROM unnest(%s::text[]) WITH ORDINALITY AS t(token,i) JOIN users u ON u.email='bench-'||i||'@iiitg.ac.in'""",
            (tokens,),
        )
        author, reviewer = [
            row[0] for row in db.execute("SELECT id FROM users ORDER BY competitor_number DESC LIMIT 2")
        ]
        for division in ("junior", "senior"):
            if minutes is not None:
                contest = db.execute(
                    """INSERT INTO contests(division,local_date,policy_id,opens_at,closes_at)
                    SELECT %s,first_day+(7-extract(isodow FROM first_day)::int),p.id,now()-interval '1 second',now()+make_interval(mins=>%s)
                    FROM contest_policies p CROSS JOIN (SELECT date_trunc('month',now() AT TIME ZONE 'Asia/Kolkata')::date AS first_day) m
                    ORDER BY effective_date LIMIT 1 RETURNING id""",
                    (division, max(90, minutes + 1)),
                ).fetchone()[0]
            for position in range(1, 6 if minutes is None else 5):
                title = f"Triangular numbers {position}"
                data = json.dumps(dict(package, title=title, division=division)).encode()
                digest = hashlib.sha256(data).hexdigest()
                store.put_object(
                    Bucket=os.environ["S3_BUCKET"], Key=f"problems/sha256/{digest}.json", Body=data
                )
                draft, version = uuid.uuid4(), uuid.uuid4()
                db.execute("INSERT INTO problem_drafts VALUES(%s,%s,'Benchmark')", (draft, author))
                db.execute(
                    """INSERT INTO problem_versions(id,draft_id,revision,digest,title,division,difficulty,topics,author_id)
                    VALUES(%s,%s,1,%s,%s,%s,'easy','{arithmetic}',%s)""",
                    (version, draft, digest, title, division, author),
                )
                db.execute(
                    "INSERT INTO problem_validations(version_id,passed,report) VALUES(%s,true,'{}')",
                    (version,),
                )
                db.execute(
                    "INSERT INTO problem_approvals(version_id,author_id,reviewer_id) VALUES(%s,%s,%s)",
                    (version, author, reviewer),
                )
                if minutes is None:
                    continue
                db.execute(
                    """INSERT INTO contest_slots(contest_id,division,position,points,draft_id,version_id)
                    VALUES(%s,%s,%s,%s,%s,%s)""",
                    (contest, division, position, position * 100, draft, version),
                )
    return tokens
