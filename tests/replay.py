"""Run after contest scoring and before the incident fixture."""
import base64
import gzip
import hashlib
import json
import uuid
from concurrent.futures import ThreadPoolExecutor

from access import Account
from eligibility import api, compose, sql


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
    print("Passed notice, ownership, durable replay, Unicode reconstruction, late upload, retry and gap checks")


if __name__=="__main__":
    check()
