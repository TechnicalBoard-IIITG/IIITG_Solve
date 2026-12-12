"""Sunday contest integration against the disposable problem-bank fixture."""
import json
import uuid
from datetime import date, timedelta

from access import Account
from eligibility import PREFIX, api, browser, challenge, roster, sql


def inventory(division):
    # Reuse the validated bank artifact and distinct draft identities.
    sql(f"""DO $$ DECLARE base problem_versions; d uuid; v uuid; rev uuid;
    BEGIN
      SELECT pv.* INTO STRICT base FROM problem_versions pv JOIN problem_approvals pa ON pa.version_id=pv.id
      WHERE EXISTS(SELECT FROM daily_assignments x WHERE x.version_id=pv.id AND x.algorithm='fixture') LIMIT 1;
      SELECT reviewer_id INTO rev FROM problem_approvals WHERE version_id=base.id;
      FOR i IN 1..6 LOOP
        INSERT INTO problem_drafts(author_id,statement) VALUES(base.author_id,'Contest fixture') RETURNING id INTO d;
        INSERT INTO problem_versions(draft_id,revision,digest,title,division,difficulty,topics,author_id)
        VALUES(d,1,base.digest,base.title,'{division}',base.difficulty,base.topics,base.author_id) RETURNING id INTO v;
        INSERT INTO problem_validations(version_id,passed,report) VALUES(v,true,'{{}}');
        INSERT INTO problem_approvals(version_id,author_id,reviewer_id) VALUES(v,base.author_id,rev);
      END LOOP;
    END $$;""")


def contestant(suffix, year=1):
    name = PREFIX + suffix
    roster(name,year)
    client = browser()
    api(client,"auth/verify",204,challenge(client,name))
    return client, {"X-CSRF-Token":json.loads(api(client,"me",200))["csrf"]}


def check():
    coordinator = Account("contest-admin")
    sql(f"INSERT INTO user_roles VALUES('{coordinator.id}','coordinator')")
    juniors = [contestant("-a"),contestant("-b")]
    senior = contestant("-senior",3)
    def notices(client):
        return json.loads(api(client, "notifications", 200))

    announcement = {"division": "junior", "title": "Contest briefing", "body": "Review the contest rules."}
    api(browser(), "notifications", 401)
    api(juniors[0][0], "admin/announcements", 403, announcement, juniors[0][1])
    api(coordinator.client, "admin/announcements", 403, announcement)
    notice_id = coordinator.post("admin/announcements", announcement)["id"]
    assert any(n["id"] == notice_id for n in notices(juniors[0][0]))
    assert all(n["id"] != notice_id for n in notices(senior[0]))
    sql(f"UPDATE announcements SET publish_at=now()-interval '8 days',expires_at=now() WHERE id='{notice_id}'")
    assert all(n["id"] != notice_id for n in notices(juniors[0][0]))
    today = date.fromisoformat(sql("SELECT (now() AT TIME ZONE 'Asia/Kolkata')::date"))
    sunday = today + timedelta(days=7+(6-today.weekday()))
    # Choose a later Sunday if an earlier disposable run left this date scheduled.
    while sql(f"SELECT count(*) FROM contests WHERE local_date='{sunday}'") != "0":
        sunday += timedelta(days=7)
    plan = {"date":str(sunday),"division":"junior"}
    api(juniors[0][0],"admin/contests",403,plan,juniors[0][1])
    # The daily scheduling suite also creates metadata-only drafts. Keep those
    # dedicated to scheduler tests so every selected fixture has a private object.
    candidates = coordinator.get("admin/potd")["available"]
    mock_ids = sql("SELECT id FROM problem_versions WHERE title LIKE 'Fixture %'").splitlines()
    for candidate in candidates:
        if candidate["id"] in mock_ids:
            coordinator.post("admin/potd/reserves/"+candidate["id"],{})
    if int(sql("""SELECT count(*) FROM approved_problem_pool v WHERE division='senior'
          AND NOT EXISTS(SELECT FROM daily_reserves r WHERE r.draft_id=v.draft_id)
          AND NOT EXISTS(SELECT FROM daily_assignments a WHERE a.draft_id=v.draft_id)""")) < 4:
        coordinator.post("admin/contests",{**plan,"division":"senior"},409)
        assert sql(f"SELECT count(*) FROM contests WHERE division='senior' AND local_date='{sunday}'")=="0"
    inventory("junior")
    inventory("senior")
    ids = {d:coordinator.post("admin/contests",{**plan,"division":d})["id"] for d in ["junior","senior"]}
    coordinator.post("admin/contests",plan,409)
    assert sql(f"""SELECT count(*) FROM contests WHERE local_date='{sunday}'
        AND (opens_at AT TIME ZONE 'Asia/Kolkata')::time='20:00'
        AND closes_at-opens_at=interval '90 minutes'""")=="2"

    def contest(account, division):
        rows = json.loads(api(account[0],"contests",200))["contests"]
        assert all(c["division"] == division for c in rows)
        return next(c for c in rows if c["id"] == ids[division])
    for account,division in [(juniors[0],"junior"),(juniors[1],"junior"),(senior,"senior")]:
        c = contest(account,division)
        assert c["state"]=="upcoming" and not c["problems"]
        path = "contests/"+c["id"]+"/register"
        ack = {"policy_id":c["policy_id"],"accepted":True}
        api(account[0],path,400,{**ack,"accepted":False},account[1])
        api(account[0],path,200,ack,account[1])
    slot = sql(f"SELECT id FROM contest_slots WHERE contest_id='{ids['junior']}' AND position=1")
    problem = "events/"+slot+"/problem"
    api(juniors[0][0],problem,404)
    # Shift the fixture windows onto the test clock. Charge the current IST month.
    first = today.replace(day=1)
    fixture_date = first + timedelta(days=(6-first.weekday())%7)
    for cid in ids.values():
        sql(f"UPDATE contests SET opens_at=now()-interval '10 minutes', closes_at=now()+interval '80 minutes',local_date='{fixture_date}' WHERE id='{cid}'")
    for account,d in [(juniors[0],"junior"),(senior,"senior")]:
        c = contest(account,d)
        assert [p["points"] for p in c["problems"]]==[100,200,300,400]
        api(account[0],"events/"+c["problems"][0]["id"]+"/problem",200)
    api(senior[0],problem,404)
    api(coordinator.client,problem,404)
    questions="contests/"+ids["junior"]+"/questions"
    q=json.loads(api(juniors[0][0],questions,200,{"question":"Are endpoints included?"},juniors[0][1]))
    assert not contest(juniors[1],"junior")["questions"]
    assert all(n["id"] != q["id"] for n in notices(juniors[1][0]))
    assert any(n["id"] == ids["junior"] and n["kind"] == "contest" for n in notices(juniors[0][0]))
    coordinator.post("admin/contests/questions/"+q["id"],{"answer":"Both endpoints are included."})
    assert contest(juniors[1],"junior")["questions"][0]["answer"]=="Both endpoints are included."
    assert not contest(senior,"senior")["questions"]

    assert any(n["id"] == q["id"] and n["body"] == "Both endpoints are included." for n in notices(juniors[1][0]))
    for client in [senior[0], coordinator.client]:
        assert all(n["id"] != q["id"] for n in notices(client))
    def submit(account,slot,expected=202):
        body={"event_id":slot,"language":"python","source":"print(3)"}
        raw=api(account[0],"submissions",expected,body,{**account[1],"Idempotency-Key":str(uuid.uuid4())})
        if expected==202:return json.loads(raw)["id"]
    submit(senior,slot,404)
    def judge(sid,state):
        sql(f"BEGIN; SET LOCAL ROLE iiitgsolve_worker; DELETE FROM submission_outbox WHERE submission_id='{sid}'; UPDATE submissions SET state='{state}' WHERE id='{sid}'; COMMIT")
    for account in juniors:
        wrong,ce,ie,ac,later=[submit(account,slot) for _ in range(5)]
        for sid,state in [(later,"AC"),(ac,"AC"),(ce,"CE"),(ie,"IE"),(wrong,"WA")]:judge(sid,state)
    senior_slot=contest(senior,"senior")["problems"][3]["id"]
    judge(submit(senior,senior_slot),"AC")
    board=contest(juniors[0],"junior")["standings"]
    assert len(board)==2 and all(r["points"]==100 and r["rank"]==1 and r["penalty"]==30 for r in board),board
    senior_board=contest(senior,"senior")["standings"]
    assert len(senior_board)==1 and senior_board[0]["points"]==400
    mine=next(r for r in json.loads(api(juniors[0][0],"standings",200))["rows"] if r["mine"])
    assert (mine["points"],mine["solves"],mine["contest_points"],mine["penalty_minutes"])==(100,1,100,30)
    sql(f"UPDATE contests SET closes_at=now() WHERE id='{ids['junior']}'")
    submit(juniors[0],slot,404)
    assert contest(juniors[0],"junior")["state"]=="closed" and contest(senior,"senior")["state"]=="open"
    archived = json.loads(api(juniors[0][0],"archive/"+slot,200))
    assert archived["editorial"] and archived["examples"] and "cases" not in archived
    api(senior[0],"archive/"+slot,404)
    api(senior[0],"archive/"+senior_slot,404)
    closed = [n["kind"] for n in notices(juniors[0][0]) if n["id"] == ids["junior"]]
    assert closed == ["result"]
    # An already loaded form must respect later incident decisions.
    questions = "contests/" + ids["senior"] + "/questions"
    body = {"question": "Is zero allowed?"}
    pending = json.loads(api(senior[0], questions, 200, body, senior[1]))["id"]
    actions = "admin/events/" + ids["senior"] + "/actions"
    coordinator.post(actions, {"action": "pause", "reason": "Drill", "revision": 0})
    api(senior[0], questions, 404, body, senior[1])
    coordinator.post(actions, {"action": "resume", "reason": "Drill", "revision": 1})
    assert any(q["id"] == pending for q in coordinator.get("admin/contests/questions"))
    print("Passed two-division contest draw, registration, timed admission, clarifications, ties and monthly scoring")


if __name__=="__main__":
    check()
