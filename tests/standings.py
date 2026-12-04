"""Run after the worker recovery check on its disposable database."""
import json
import uuid
from concurrent.futures import ThreadPoolExecutor
from threading import Barrier
from urllib.request import Request

from access import Account
from eligibility import PREFIX, SITE, api, browser, challenge, roster, sql


def stream(client, path):
    response = client.open(Request(SITE+"/api/v1/"+path, headers={"Accept": "text/event-stream"}), timeout=15)
    assert response.headers.get_content_type() == "text/event-stream"
    return response


def snapshot(response):
    for line in response:
        if line.startswith(b"data: "):
            return json.loads(line[6:])
    raise AssertionError("Missing stream snapshot")


def check():
    student = Account("standings")
    senior = browser()
    roster(PREFIX+"-senior", 3)
    api(senior, "auth/verify", 204, challenge(senior, PREFIX+"-senior"))
    api(browser(), "standings/live", 401)
    event, points = sql("SELECT event_id,points FROM score_ledger LIMIT 1").split("|")
    before = student.get("standings")
    assert len(before["rows"]) == 1 and before["rows"][0]["points"] == int(points)
    assert before["provisional"] and before["division"] == "junior"
    sql(f"UPDATE daily_events SET state='open',opens_at=now()-interval '1 minute',closes_at=now()+interval '10 minutes' WHERE id='{event}'")
    def submit():
        body = {"event_id":event, "language":"python", "source":"print(3)"}
        headers = {"X-CSRF-Token":student.csrf, "Idempotency-Key":str(uuid.uuid4())}
        return json.loads(api(student.client,"submissions",202,body,headers))["id"]
    first, second, wrong = [submit() for _ in range(3)]
    # Finalization after close exercises the same fenced worker transaction's
    # database operations, with independent PostgreSQL connections.
    sql(f"UPDATE daily_events SET state='closed' WHERE id='{event}'")
    def finalize(sid, state):
        sql(f"""BEGIN; SET LOCAL ROLE iiitgsolve_worker;
            DELETE FROM submission_outbox WHERE submission_id='{sid}';
            UPDATE submissions SET state='{state}' WHERE id='{sid}';
            SELECT pg_sleep(0.15); COMMIT;""")
    finalize(wrong,"WA")
    assert student.get("standings") == before
    with stream(student.client,"standings/live") as ranks, stream(student.client,"submissions/"+first+"/live") as verdicts:
        assert snapshot(ranks) == before and snapshot(verdicts)["state"] == "queued"
        barrier = Barrier(2)
        def accept(sid):
            barrier.wait()
            finalize(sid,"AC")
        with ThreadPoolExecutor(2) as pool:
            list(pool.map(accept,[second,first]))
        after = snapshot(ranks)
        assert snapshot(verdicts)["state"] == "AC"
    assert sql(f"SELECT first_submission_id FROM daily_solves WHERE owner_id='{student.id}' AND event_id='{event}'") == first
    assert sql(f"SELECT count(*),sum(points) FROM score_ledger WHERE owner_id='{student.id}'") == "1|"+points
    assert len(after["rows"]) == 2 and all(row["rank"] == 1 for row in after["rows"])
    mine = next(row for row in after["rows"] if row["mine"])
    assert mine["points"] == int(points) and mine["solves"] == 1
    assert set(mine) == {"rank","competitor","mine","points","solves","contest_points","penalty_minutes"}
    with stream(student.client,"standings/live") as reconnect:
        assert snapshot(reconnect) == after == student.get("standings")
    assert not json.loads(api(senior,"standings",200))["rows"]
    api(senior,"submissions/"+first+"/live",404)
    print("Passed concurrent scoring, earliest receipt, tied ranks, private verdicts and snapshot recovery")


if __name__ == "__main__":
    check()
