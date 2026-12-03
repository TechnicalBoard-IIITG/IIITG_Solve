"""Ranked intake checks for the disposable problem-bank fixture."""
import hashlib
import json
import subprocess
import uuid
from concurrent.futures import ThreadPoolExecutor

from eligibility import api, sql


def check_ranked(student, senior, senior_csrf, event, version):
    body = {"event_id": event, "language": "python", "source": "print('π')"}
    key = str(uuid.uuid4())
    headers = {"Idempotency-Key": key, "X-CSRF-Token": student.csrf}

    def submit():
        return json.loads(api(student.client, "submissions", 202, body, headers))

    api(student.client, "submissions", 403, body)
    api(student.client, "submissions", 400, body, {"X-CSRF-Token": student.csrf})
    api(senior, "submissions", 404, body, {**headers, "X-CSRF-Token": senior_csrf})
    api(student.client, "submissions", 404, {**body, "event_id": str(uuid.uuid4())}, headers)
    for changes in [{"source": "x"*65537}, {"language": "js"}, {"received_at": "2020-01-01"}]:
        api(student.client, "submissions", 400, {**body, **changes}, headers)

    # Inject a queue write failure after the source and receipt INSERTs.
    def counts():
        return sql(f"""SELECT (SELECT count(*) FROM submission_sources WHERE owner_id='{student.id}'),
                    (SELECT count(*) FROM submissions WHERE owner_id='{student.id}'),
                    (SELECT count(*) FROM submission_outbox o JOIN submissions s ON o.submission_id=s.id
                     WHERE s.owner_id='{student.id}')""")
    before = counts()
    sql("REVOKE INSERT ON submission_outbox FROM iiitgsolve_api")
    try:
        api(student.client, "submissions", 500, body, headers)
        assert counts() == before
    finally:
        sql("GRANT INSERT ON submission_outbox TO iiitgsolve_api")

    with ThreadPoolExecutor(max_workers=8) as pool:
        receipts = list(pool.map(lambda _: submit(), range(8)))
    receipt = receipts[0]
    assert all(item == receipt for item in receipts)
    assert receipt["event_id"] == event and receipt["version_id"] == version and receipt["state"] == "queued"
    assert [int(n)+1 for n in before.split("|")] == list(map(int, counts().split("|")))
    sid = receipt["id"]
    digest = hashlib.sha256(body["source"].encode()).hexdigest()
    assert sql(f"SELECT encode(source_sha256,'hex') FROM submissions WHERE id='{sid}'") == digest
    assert student.get("submission-sources/"+sid)["source"] == body["source"]
    api(senior, "submissions/"+sid, 404)
    api(senior, "submission-sources/"+sid, 404)
    api(student.client, "submissions", 409, {**body, "source": "print(4)"}, headers)

    sql(f"UPDATE daily_events SET opens_at=now()-interval '2 hours',closes_at=now()-interval '1 hour' WHERE id='{event}'")
    subprocess.run(["docker", "compose", "restart", "worker"], check=True)
    assert submit() == receipt == student.get("submissions/"+sid)
    assert sql(f"SELECT count(*) FROM submission_outbox WHERE submission_id='{sid}'") == "1"
    api(student.client, "submissions", 404, body, {**headers, "Idempotency-Key": str(uuid.uuid4())})
    print("Passed ranked intake, atomic rollback, concurrent retry and worker restart checks")
