"""Exercise the student API against the exact private package approved by the bank suite."""
import json
import uuid

from ranked_intake import check_ranked
from eligibility import PREFIX, api, browser, challenge, roster, sql


def add_daily(approved):
    event, draft, version = [str(uuid.uuid4()) for _ in range(3)]
    # Use an independent fixture slot so scheduler tests may run on this stack too.
    sql(f"""BEGIN;
    INSERT INTO problem_drafts SELECT '{draft}',author_id,'Student fixture' FROM problem_versions WHERE id='{approved}';
    INSERT INTO problem_versions(id,draft_id,revision,digest,title,division,difficulty,topics,author_id)
      SELECT '{version}','{draft}',1,digest,title,division,difficulty,topics,author_id FROM problem_versions WHERE id='{approved}';
    INSERT INTO problem_validations(version_id,passed,report) VALUES('{version}',true,'{{}}');
    INSERT INTO problem_approvals(version_id,author_id,reviewer_id)
      SELECT '{version}',author_id,reviewer_id FROM problem_approvals WHERE version_id='{approved}';
    INSERT INTO daily_events(id,division,local_date,policy_id,opens_at,closes_at)
      SELECT '{event}','junior',fixture.day::date,
      (SELECT id FROM daily_policies WHERE division='junior' ORDER BY effective_date LIMIT 1),
      now()+interval '1 hour',now()+interval '2 hours'
      FROM generate_series(date_trunc('month',now() AT TIME ZONE 'Asia/Kolkata'),
        date_trunc('month',now() AT TIME ZONE 'Asia/Kolkata')+interval '1 month - 1 day',interval '1 day') fixture(day)
      WHERE NOT EXISTS(SELECT FROM daily_events WHERE division='junior' AND local_date=fixture.day::date)
      ORDER BY fixture.day DESC LIMIT 1;
    INSERT INTO daily_assignments(event_id,division,draft_id,version_id,method,algorithm,candidate_count)
      VALUES('{event}','junior','{draft}','{version}','weighted_random','fixture',1);
    COMMIT;""")
    return event, version


def open_daily(event):
    sql(f"UPDATE daily_events SET state='open',published_at=now(),opens_at=now() WHERE id='{event}'")


def check_workspace(student, approved, package):
    event, version = add_daily(approved)
    path = "events/" + event + "/problem"
    run = {"event_id": event, "language": "python", "source": "print(3)", "example": 0}
    api(browser(), path, 401)
    api(student.client, path, 404)
    student.post("runs", run, 404)
    open_daily(event)
    assert any(n["kind"] == "daily" and n["id"] == event for n in student.get("notifications"))
    page = student.get(path)
    assert set(page) == {"event_id","title","statement","constraints","division","difficulty","topics","limits","closes_at","examples","starters"}
    assert page["examples"] == [{"input": c["input"], "expected": c["expected"]} for c in package["cases"] if c["kind"] == "example"]
    assert page["starters"] == {k: v["starter"] for k, v in package["templates"].items()}
    assert page["statement"] == package["statement"]
    senior = browser()
    roster(PREFIX + "-workspace-senior",3)
    api(senior,"auth/verify",204,challenge(senior,PREFIX+"-workspace-senior"))
    csrf = json.loads(api(senior,"me",200))["csrf"]
    assert all(n["id"] != event for n in json.loads(api(senior,"notifications",200)))
    api(senior,path,404)
    api(senior,"runs",404,run,{"X-CSRF-Token":csrf})
    api(student.client,"runs",403,run)
    assert student.post("runs",run) == {"status":"mock","stdout":"Mock judge received python source and 1 byte of input.","points":0}
    custom = {"event_id":event,"language":"cpp","source":"int main(){}","input":"₹"}
    assert student.post("runs",custom)["stdout"] == "Mock judge received cpp source and 3 bytes of input."
    student.post("runs",{**run,"example":1},400)
    student.post("runs",{**run,"language":"other"},400)
    student.post("runs",{**run,"input":"x"},400)
    student.post("runs",{**run,"source":"x"*65537},400)
    check_ranked(student, senior, csrf, event, version)
    # A delayed scheduler transition cannot extend the student's access.
    api(student.client,path,404)
    student.post("runs",custom,404)
    print("Passed student visibility and zero-point sample/custom run checks")
