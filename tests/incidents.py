"""Exercise coordinator operations after the disposable standings and contest suites."""
import json
import uuid
from datetime import date, timedelta

from access import Account
from eligibility import api, browser, challenge, sql


def check():
    admin, student = Account("incident-admin"), Account("incident-student")
    sql(f"INSERT INTO user_roles VALUES('{admin.id}','coordinator')")
    event, original, draft, author = sql("""SELECT a.event_id,a.version_id,a.draft_id,split_part(u.email,'@',1)
        FROM daily_assignments a JOIN problem_versions v ON v.id=a.version_id JOIN users u ON u.id=v.author_id
        WHERE a.algorithm='fixture' LIMIT 1""").split("|")
    sql(f"UPDATE daily_events SET state='open',opens_at=now()-interval '5 minutes',closes_at=now()+interval '20 minutes' WHERE id='{event}'")
    revision = 0
    path = "admin/events/"+event+"/actions"
    def act(action, **extra):
        nonlocal revision
        response = admin.post(path, {"action":action,"reason":"Fixture "+action,"revision":revision,**extra})
        revision += 1
        assert response == {"revision":revision}
    api(student.client,"admin/events",403)
    student.post(path,{"action":"pause","reason":"x","revision":0},403)
    admin.post(path,{"action":"pause","reason":" ","revision":0},400)
    window="events/"+event+"/window"
    problem="events/"+event+"/problem"
    old=student.get(problem)
    act("pause")
    assert student.get(window)["state"]=="paused"
    api(student.client,problem,404)
    body={"event_id":event,"language":"python","source":"print(3)"}
    def submit(status):
        data=api(student.client,"submissions",status,body,{"X-CSRF-Token":student.csrf,"Idempotency-Key":str(uuid.uuid4())})
        if status==202:return json.loads(data)
    submit(404)
    admin.post(path,{"action":"resume","reason":"outdated","revision":0},409)
    deadline=sql("""SELECT to_char((now()+interval '90 minutes') AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"')""")
    act("extend",deadline=deadline)
    act("resume")
    assert student.get(problem)["closes_at"] != old["closes_at"]
    receipt=submit(202)
    sid=receipt["id"]
    def judge(state):
        sql(f"""BEGIN; SET LOCAL ROLE iiitgsolve_worker; SELECT lock_judging_event('{sid}');
            DELETE FROM submission_outbox WHERE submission_id='{sid}';
            UPDATE submissions SET state='{state}' WHERE id='{sid}'; COMMIT;""")
    def points():
        return sum(r["points"] for r in student.get("standings")["rows"] if r["mine"])
    judge("AC")
    assert points()==100

    # Publish an actual changed package through the version author's account.
    setter=browser()
    api(setter,"auth/verify",204,challenge(setter,author))
    headers={"X-CSRF-Token":json.loads(api(setter,"me",200))["csrf"]}
    package=json.loads(api(setter,"admin/versions/"+original,200))["package"]
    package["statement"]+=" Clarified input."
    corrected=json.loads(api(setter,"admin/drafts/"+draft+"/versions",200,package,headers))["id"]
    vpath="admin/versions/"+corrected
    admin.post(path,{"revision":revision,"action":"correct","target_id":event,"version_id":corrected,"reason":"unapproved"},409)
    assert json.loads(api(setter,vpath+"/validate",200,{},headers))["passed"]
    sql(f"INSERT INTO user_roles VALUES('{admin.id}','reviewer')")
    admin.post(vpath+"/approve",{})
    # A generation that was already leased must lose all ownership on correction.
    act("rejudge",target_id=event)
    lease=str(uuid.uuid4())
    sql(f"UPDATE submission_outbox SET lease='{lease}',lease_until=now()+interval '1 hour' WHERE submission_id='{sid}'")
    act("correct",target_id=event,version_id=corrected)
    assert student.get(problem)["statement"].endswith("Clarified input.")
    assert student.get("submissions/"+sid)["version_id"]==original
    assert sql(f"SELECT generation,lease IS NULL FROM submission_outbox WHERE submission_id='{sid}'")=="3|t"
    assert submit(202)["version_id"]==corrected
    judge("WA")
    assert points()==0
    act("rejudge")
    judge("AC")
    assert points()==100
    assert sql(f"SELECT string_agg(verdict,',' ORDER BY generation) FROM judged_generations WHERE submission_id='{sid}'")=="AC,WA,AC"
    act("cancel")
    assert points()==0 and student.get(window)["state"]=="cancelled"
    submit(404)
    assert sql(f"SELECT sum(delta) FROM score_adjustments WHERE owner_id='{student.id}' AND target_id='{event}'")=="-100"
    assert sql(f"SELECT count(*) FROM event_incidents WHERE event_id='{event}'")==str(revision)
    assert student.get("event-notices")[0]["action"]=="cancel"

    cid=sql("SELECT id FROM contests WHERE division='senior' AND closes_at>now() AND incident_state='normal' ORDER BY opens_at LIMIT 1")
    pending = sql(f"SELECT id FROM contest_questions WHERE contest_id='{cid}' AND answer IS NULL LIMIT 1")
    assert pending
    current_revision = int(sql(f"SELECT revision FROM contests WHERE id='{cid}'"))
    admin.post("admin/events/"+cid+"/actions",{"action":"cancel","revision":current_revision,"reason":"Senior fixture cancelled"})
    assert all(q["id"] != pending for q in admin.get("admin/contests/questions"))
    admin.post("admin/contests/questions/" + pending, {"answer": "Late answer"}, 409)
    assert sql(f"SELECT count(*) FROM contest_solve_scores WHERE contest_id='{cid}'")=="0"
    assert all(n["reason"]!="Senior fixture cancelled" for n in student.get("event-notices"))
    current=date.fromisoformat(sql("SELECT (now() AT TIME ZONE 'Asia/Kolkata')::date"))
    policy={"kind":"daily","division":"junior","minutes":120,"points":[150],"date":str(current),"reason":"Future fixture"}
    admin.post("admin/settings",policy,409)
    admin.post("admin/settings",{**policy,"date":str(current+timedelta(days=60))})
    assert sql(f"SELECT p.points FROM daily_events e JOIN daily_policies p ON p.id=e.policy_id WHERE e.id='{event}'")=="100"
    print("Passed pause, extension, scoped notices, corrected packages, fenced rejudging, reversals and future policies")


if __name__=="__main__":
    check()
