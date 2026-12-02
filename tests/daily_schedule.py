"""Run against a fresh disposable stack before the problem-bank fixture suite."""
import json
import subprocess
import time
import uuid
from concurrent.futures import ThreadPoolExecutor

from access import Account, refused
from eligibility import PREFIX, api, browser, challenge, roster, sql

TODAY = "(clock_timestamp() AT TIME ZONE 'Asia/Kolkata')::date"


def version(author, reviewer, division, draft=None, revision=1, approved=True):
    draft = draft or str(uuid.uuid4())
    vid = str(uuid.uuid4())
    sql(f"""
        INSERT INTO problem_drafts VALUES('{draft}','{author}','Fixture') ON CONFLICT DO NOTHING;
        INSERT INTO problem_versions(id,draft_id,revision,digest,title,division,difficulty,topics,author_id)
        VALUES('{vid}','{draft}',{revision},repeat(md5('{vid}'),2),'Fixture {vid}','{division}','easy',ARRAY['arrays'],'{author}');
    """)
    if approved:
        sql(f"""INSERT INTO problem_validations(version_id,passed,report) VALUES('{vid}',true,'{{}}');
                INSERT INTO problem_approvals(version_id,author_id,reviewer_id) VALUES('{vid}','{author}','{reviewer}');""")
    return vid, draft


def check():
    assert sql("SELECT count(*) FROM daily_assignments") == "0", "Use a fresh disposable schedule"
    operator, junior = Account("coordinator"), Account("junior")
    senior = browser()
    roster(PREFIX+"-senior", 3)
    api(senior,"auth/verify",204,challenge(senior,PREFIX+"-senior"))
    sql(f"INSERT INTO user_roles VALUES('{operator.id}','coordinator')")
    sql("SELECT daily_plan()")
    board = operator.get("admin/potd")
    slots = {(e["division"], e["local_date"]): e["id"] for e in board["events"]}
    today = sql(f"SELECT {TODAY}")
    tomorrow = sql(f"SELECT {TODAY}+1")
    j, s = slots["junior",today], slots["senior",today]
    assert all(e["alert"] == "pool_empty" for e in board["events"])
    api(junior.client,"admin/potd",403)
    assert junior.get("potd/today") == {"state":"unavailable"}
    bad,_ = version(operator.id,junior.id,"senior",approved=False)
    operator.post("admin/potd/reserves/"+bad,{},409)
    reserve,_ = version(operator.id,junior.id,"senior")
    operator.post("admin/potd/reserves/"+reserve,{})
    action = {"action":"reserve","version_id":reserve}
    operator.post(f"admin/potd/{j}/resolve",action,409)
    operator.post(f"admin/potd/{s}/resolve",action)
    operator.post(f"admin/potd/{s}/resolve",action,409)
    operator.post(f"admin/potd/{slots['senior',tomorrow]}/resolve",{"action":"cancel"})
    v,draft = version(operator.id,junior.id,"junior")
    with ThreadPoolExecutor(max_workers=6) as workers:
        results = list(workers.map(lambda _: int(sql("SELECT daily_plan()")), range(6)))
    assert sum(results)==1
    assert sql(f"SELECT version_id FROM daily_assignments WHERE event_id='{j}'")==v
    assert junior.get("potd/today")=={"state":"unavailable"}
    with ThreadPoolExecutor(max_workers=4) as workers:
        assert sum(workers.map(lambda _: int(sql("SELECT daily_release()")),range(4)))==2
    assert junior.get("potd/today")["title"]=="Fixture "+v
    assert json.loads(api(senior,"potd/today",200))["title"]=="Fixture "+reserve
    assert set(junior.get("potd/today"))=={"event_id","division","title","opens_at","closes_at","points","state"}
    version(operator.id,junior.id,"junior",draft,2)
    assert sql("SELECT daily_plan()")=="0"
    next_v,_=version(operator.id,junior.id,"junior")
    assert sql("SELECT daily_plan()")=="1"
    future=slots["junior",tomorrow]
    assert sql(f"SELECT version_id FROM daily_assignments WHERE event_id='{future}'")==next_v
    # One microsecond before midnight IST and exactly at the boundary.
    sql(f"SELECT daily_release_at((SELECT opens_at-interval '1 microsecond' FROM daily_events WHERE id='{future}'))")
    assert sql(f"SELECT state FROM daily_events WHERE id='{future}'")=="scheduled"
    sql(f"SELECT daily_release_at((SELECT opens_at FROM daily_events WHERE id='{future}'))")
    assert sql(f"SELECT state FROM daily_events WHERE id='{j}'")=="closed"
    assert sql(f"SELECT state FROM daily_events WHERE id='{future}'")=="open"
    assert junior.get("potd/today")=={"state":"unavailable"}  # database clock is still today
    assert sql(f"SELECT state FROM daily_events WHERE id='{slots['senior',tomorrow]}'")=="cancelled"
    assert sql("SELECT opens_at='2099-06-30 18:30:00+00'::timestamptz FROM daily_window('2099-07-01',1440)")=="t"
    # Restart after a gap, pin a new policy and leave expired, unpublished slots missed.
    sql(f"""INSERT INTO daily_policies(division,effective_date,duration_minutes,points,easy_weight,medium_weight,hard_weight,allowed_topics)
        VALUES('junior',{TODAY}+2,60,250,1,0,0,ARRAY['graphs']);
        SELECT daily_plan_at(({TODAY}+4)::timestamp AT TIME ZONE 'Asia/Kolkata');
        SELECT daily_release_at(({TODAY}+4)::timestamp AT TIME ZONE 'Asia/Kolkata');""")
    assert sql(f"SELECT count(*) FROM daily_events WHERE local_date={TODAY}+2 AND state='missed'")=="2"
    assert sql(f"SELECT count(*) FROM daily_alerts a JOIN daily_events e ON e.id=a.event_id WHERE e.local_date={TODAY}+2 AND a.kind='missed_window' AND resolved_at IS NULL")=="2"
    assert sql(f"SELECT closes_at-opens_at=interval '24 hours' FROM daily_events WHERE id='{j}'")=="t"
    assert sql(f"SELECT closes_at-opens_at=interval '1 hour' FROM daily_events WHERE division='junior' AND local_date={TODAY}+4")=="t"
    version(operator.id,junior.id,"junior")  # arrays is excluded by the new policy
    assert sql(f"SELECT count(*) FROM daily_candidates((SELECT id FROM daily_events WHERE division='junior' AND local_date={TODAY}+4),false)")=="0"
    refused("SET ROLE iiitgsolve_scheduler; SELECT daily_release_at(now());")
    refused(f"UPDATE daily_policies SET points=999 WHERE id=(SELECT policy_id FROM daily_events WHERE id='{j}');")
    assert sql(f"SELECT count(*) FROM audit_logs WHERE target_id='{j}' AND action='daily.reserve'")=="1"
    print("Passed scheduler concurrency, release boundaries, reserve recovery and division visibility")


if __name__ == "__main__":
    for _ in range(25):
        if sql(f"SELECT count(*) FROM daily_events WHERE local_date BETWEEN {TODAY} AND {TODAY}+1") == "4":
            break
        time.sleep(1)
    else:
        raise AssertionError("The running scheduler did not plan both divisions")
    # Control ticks deterministically while the normal student and coordinator APIs run.
    subprocess.run(["docker","compose","stop","scheduler"],check=True)
    try:
        check()
    finally:
        subprocess.run(["docker","compose","start","scheduler"],check=True)
