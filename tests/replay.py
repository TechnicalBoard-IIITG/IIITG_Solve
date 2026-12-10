"""Run after contest scoring and before the incident fixture."""
import base64
import gzip
import hashlib
import json
import subprocess
import uuid
from concurrent.futures import ThreadPoolExecutor
from urllib.request import Request

from access import Account
from eligibility import SITE, api, browser, compose, sql


def check():
    owner, other = Account("replay-owner"), Account("replay-other")
    target = sql("SELECT event_id FROM daily_assignments WHERE algorithm='fixture' LIMIT 1")
    sql(f"UPDATE daily_events SET state='open',opens_at=now()-interval '5 minutes',closes_at=now()+interval '15 minutes' WHERE id='{target}'")
    sid, attempt = str(uuid.uuid4()), str(uuid.uuid4())
    start = {"id":sid,"event_id":target,"accepted":True,"notice_version":1}
    owner.post("replay/sessions",{**start,"accepted":False},400)
    owner.post("replay/sessions",start)
    other.post("replay/sessions",start,409)
    path = "replay/"+sid+"/batches"
    def batch(first,*events):
        return {"first_seq":first,"events":[{**event,"seq":first+i,"elapsed_ms":i} for i,event in enumerate(events)]}
    initial=batch(1,{"kind":"snapshot","model":"python","source":"a😀βx"})
    other.post(path,initial,404)
    with ThreadPoolExecutor(2) as pool:
        assert list(pool.map(lambda _:owner.post(path,initial),range(2)))==[{"last_seq":1}]*2
    owner.post(path,batch(1,{"kind":"online"}),409)
    src="Σ😀β!"
    digest=hashlib.sha256(src.encode()).hexdigest()
    body={"event_id":target,"source":src,"language":"python","replay":{"session_id":sid,"last_ack":1,"source_sha256":digest}}
    headers={"X-CSRF-Token":owner.csrf,"Idempotency-Key":attempt}
    api(other.client,"submissions",400,body,{**headers,"X-CSRF-Token":other.csrf})
    api(owner.client,"submissions",400,{**body,"replay":{**body["replay"],"last_ack":99}},headers)
    receipt=json.loads(api(owner.client,"submissions",202,body,headers))
    status=f"SELECT status FROM replay_checks WHERE submission_id='{receipt['id']}'"
    assert sql(status)=="pending"
    mismatch_attempt = str(uuid.uuid4())
    mismatch_receipt = json.loads(api(owner.client, "submissions", 202, body, {**headers,"Idempotency-Key":mismatch_attempt}))
    expired_sid = str(uuid.uuid4())
    owner.post("replay/sessions", {**start,"id":expired_sid})
    expired_path = "replay/" + expired_sid + "/batches"
    owner.post(expired_path, batch(256,{"kind":"snapshot","model":"python","source":"expires"}))
    owner.post(expired_path, batch(257,*({"kind":"focus"} for _ in range(49))))
    sql(f"UPDATE daily_events SET closes_at=now() WHERE id='{target}'")
    edits=batch(2,{"kind":"edit","model":"python","changes":[{"offset":4,"delete_length":1,"text":"!"},{"offset":0,"delete_length":1,"text":"Σ"}]},
               {"kind":"submit","model":"python","attempt":attempt})
    assert owner.post(path,edits)=={"last_seq":3} and sql(status)=="match"
    assert json.loads(api(owner.client,"submissions",202,body,headers))==receipt
    key=sql(f"SELECT object_key FROM replay_batches WHERE session_id='{sid}' AND first_seq=2")
    encoded=compose("api","sh","-c",f"wget -qO- http://storage:9090/iiitgsolve-private/{key} | base64")
    assert json.loads(gzip.decompress(base64.b64decode(encoded)))==edits
    owner.post(path,batch(3,{"kind":"run","model":"cpp"},{"kind":"focus"}),409)
    missing=str(uuid.uuid4())
    owner.post(path,batch(6,{"kind":"submit","model":"python","attempt":missing}))
    assert sql(f"SELECT incomplete,last_seq FROM replay_sessions WHERE id='{sid}'")=="t|6"
    assert sql(f"SELECT source_digest IS NULL FROM replay_markers WHERE attempt='{missing}'")=="t"
    assert sql(f"SELECT previous_seq,first_seq FROM replay_batches WHERE session_id='{sid}' AND first_seq=6")=="3|6"
    review = "admin/replay/" + sid
    reviewer, setter_reviewer = Account("integrity"), Account("problem-reviewer")
    sql(f"INSERT INTO user_roles VALUES('{reviewer.id}','integrity_reviewer'),('{setter_reviewer.id}','reviewer')")
    api(browser(), review, 401)
    for account in (owner, other, setter_reviewer):
        api(account.client, review, 403)
    api(reviewer.client, "admin/replay/" + str(uuid.uuid4()), 404)
    api(reviewer.client, review + "?seq=-1", 400)
    api(reviewer.client, review + "?seq=9", 400)
    api(owner.client, "admin/replay", 403)
    assert {sid,expired_sid} <= {item["id"] for item in reviewer.get("admin/replay")}
    checkpoint_view = reviewer.get(f"admin/replay/{expired_sid}?seq=305")
    assert checkpoint_view["models"] == {"python":"expires"} and checkpoint_view["incomplete"]
    assert len(checkpoint_view["timeline"]) == 48 and checkpoint_view["timeline"][0]["seq"] == 258
    assert expired_sid not in {item["id"] for item in reviewer.get("admin/replay?before=" + sid)}

    request = Request(SITE + "/api/v1/" + review + "?seq=3")
    with reviewer.client.open(request, timeout=15) as response:
        assert response.headers["Cache-Control"] == "private, no-store"
        at_submit = json.load(response)
    assert at_submit["seq"] == 3 and at_submit["last_seq"] == 6
    assert at_submit["models"] == {"python": src} and not at_submit["incomplete"]
    assert at_submit["submission"] == {
        "model": "python", "source_sha256": digest, "receipt_id": receipt["id"], "status": "match",
    }
    assert [entry["kind"] for entry in at_submit["timeline"]] == ["snapshot", "edit", "submit"]
    at_edit = reviewer.get(review + "?seq=2")
    assert at_edit["previous_source"] == "a😀βx" and at_edit["models"]["python"] == src
    in_gap = reviewer.get(review + "?seq=4")
    assert in_gap["seq"] == 4 and in_gap["models"] == {} and in_gap["incomplete"]
    assert in_gap["timeline"][-1] == {"seq":4,"end_seq":5,"elapsed_ms":0,"kind":"missing","incomplete":True}
    unlinked = reviewer.get(review)
    assert unlinked["seq"] == 6 and unlinked["models"] == {} and unlinked["incomplete"]
    assert unlinked["submission"] == {"model": "python", "status": "unlinked"}
    owner.post(path, batch(7,{"kind":"snapshot","model":"python","source":"different"},
                           {"kind":"submit","model":"python","attempt":mismatch_attempt}))
    at_mismatch = reviewer.get(review)
    assert at_mismatch["submission"]["receipt_id"] == mismatch_receipt["id"]
    assert at_mismatch["submission"]["status"] == "mismatch" and at_mismatch["incomplete"]
    assert sql(f"""
        SELECT actor_id,target_type,action,after_state,reason
        FROM audit_logs WHERE target_id='{sid}' ORDER BY id
    """).splitlines() == [
        f"{reviewer.id}|replay_session|replay.read|{seq}|integrity_review" for seq in (3, 2, 4, 6, 8)
    ]

    from integrity import check as check_integrity
    check_integrity(owner, receipt["id"])
    verify_retention(owner, reviewer, target, sid, expired_sid, receipt["id"], path, initial, key)
    print("Passed replay reconstruction, delayed upload, reviewer access, audit, holds and expiry checks")


def verify_retention(owner, reviewer, target, held, expired, receipt, held_upload, prior_batch, held_key):
    hold_path = f"admin/replay/{held}/hold"
    expired_path = f"admin/replay/{expired}"
    hold = {"action":"place","reason":"appeal"}
    owner.post(hold_path, hold, 403)
    api(reviewer.client, hold_path, 403, hold)
    assert reviewer.post(hold_path, hold) == {"hold":"appeal"}
    assert reviewer.post(hold_path, hold) == {"hold":"appeal"}
    reviewer.post(hold_path, {"action":"place","reason":"legal"}, 409)

    opens_at, closes_at, state = sql(f"SELECT opens_at,closes_at,state FROM daily_events WHERE id='{target}'").split("|")
    expired_key = sql(f"SELECT object_key FROM replay_batches WHERE session_id='{expired}' AND first_seq=256")
    expiry = ["docker","compose","run","--rm","-T","scheduler","scheduler","--purge-replay-once"]

    def run_expiry():
        subprocess.run(expiry, check=True)

    def fetch(key):
        return compose("api","sh","-c",f"wget -qO- http://storage:9090/iiitgsolve-private/{key} | base64")

    try:
        sql(f"""
            UPDATE daily_events SET opens_at=now()-interval '101 days',closes_at=now()-interval '100 days' WHERE id='{target}';
            UPDATE replay_sessions SET started_at=now()-interval '101 days' WHERE id IN ('{held}','{expired}');
            UPDATE replay_sessions SET purge_started_at=now() WHERE id='{expired}';
        """)
        assert sql(f"SELECT count(*) FROM replay_checkpoints WHERE session_id='{expired}'") == "1"
        assert fetch(expired_key) and fetch(held_key)
        api(reviewer.client, expired_path, 404)
        reviewer.post(expired_path + "/hold", hold, 404)
        run_expiry()
        assert fetch(expired_key)
        sql(f"UPDATE replay_sessions SET purge_started_at=now()-interval '2 minutes' WHERE id='{expired}'")
        run_expiry()
        api(reviewer.client, expired_path, 404)
        assert reviewer.get(f"admin/replay/{held}")["hold"] == "appeal"
        assert sql(f"SELECT count(*) FROM replay_checkpoints WHERE session_id='{expired}'") == "0"
        assert sql(f"SELECT status FROM replay_checks WHERE submission_id='{receipt}'") == "match"
        assert not fetch(expired_key) and fetch(held_key)

        assert reviewer.post(hold_path, {"action":"release"}) == {"hold":""}
        run_expiry()
        run_expiry()
        assert not fetch(held_key)
        api(reviewer.client, f"admin/replay/{held}", 404)
        reviewer.post(hold_path, hold, 404)
        owner.post(held_upload, prior_batch, 404)
        assert sql(f"SELECT status FROM replay_checks WHERE submission_id='{receipt}'") == "expired"
        assert sql(f"SELECT stored_bytes,convert_from(models,'UTF8') FROM replay_sessions WHERE id='{held}'") == "0|{}"
        assert sql(f"SELECT count(*) FROM replay_batches WHERE session_id IN ('{expired}','{held}')") == "0"
        assert sql(f"SELECT count(*) FROM replay_markers WHERE session_id='{held}'") == "0"
        assert sql(f"""
            SELECT action FROM audit_logs WHERE target_id='{held}' AND action<>'replay.read' ORDER BY id
        """).splitlines() == ["replay.hold.place","replay.hold.release","replay.purge"]
    finally:
        sql(f"UPDATE daily_events SET opens_at='{opens_at}',closes_at='{closes_at}',state='{state}' WHERE id='{target}'")


if __name__=="__main__":
    check()
