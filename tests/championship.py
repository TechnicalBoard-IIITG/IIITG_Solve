"""Run after the problem bank suite on a disposable database."""
import uuid
from access import Account
from eligibility import sql


def check():
    coordinator, reviewer, first, second, alice, bob = [Account("month-" + name) for name in
        ("coordinator","reviewer","approver1","approver2","alice","bob")]
    for user,role in [(coordinator,"coordinator"),(reviewer,"integrity_reviewer"),(first,"prize_approver"),(second,"prize_approver")]:
        sql(f"INSERT INTO user_roles VALUES('{user.id}','{role}')")
    period = sql("""SELECT to_char(m,'YYYY-MM') FROM generate_series('2021-01-01'::date,'2024-12-01',interval '1 month') m
        WHERE NOT EXISTS(SELECT FROM daily_events WHERE division='junior' AND date_trunc('month',local_date)=m)
        ORDER BY m LIMIT 1""")
    draft, version, event, left, right = [str(uuid.uuid4()) for _ in range(5)]
    sql(f"""
        INSERT INTO problem_drafts(id,author_id,statement) VALUES('{draft}','{coordinator.id}','fixture');
        INSERT INTO problem_versions(id,draft_id,revision,digest,title,division,difficulty,topics,author_id)
        VALUES('{version}','{draft}',1,repeat('0',64),'fixture','junior','easy','{{}}','{coordinator.id}');
        INSERT INTO problem_validations(version_id,passed,report) VALUES('{version}',true,'{{}}');
        INSERT INTO problem_approvals(version_id,author_id,reviewer_id) VALUES('{version}','{coordinator.id}','{reviewer.id}');
        INSERT INTO daily_events(id,division,local_date,policy_id,opens_at,closes_at,state,published_at)
        SELECT '{event}','junior','{period}-03',id,'{period}-03','{period}-04','closed','{period}-03'
        FROM daily_policies WHERE division='junior' ORDER BY effective_date LIMIT 1;
        INSERT INTO daily_assignments(event_id,division,draft_id,version_id,method,algorithm,candidate_count)
        VALUES('{event}','junior','{draft}','{version}','weighted_random','championship-fixture',1);
        INSERT INTO rehearsal_prize_policy VALUES('{period}-01','junior',1,10000);
    """)
    for user,receipt in [(alice,left),(bob,right)]:
        sql(f"""
            SELECT monthly_division('{user.id}','{period}-03');
            INSERT INTO submission_sources(id,owner_id,source_code) VALUES('{receipt}','{user.id}','pass');
            INSERT INTO submissions(id,owner_id,membership_month,event_id,version_id,evaluation_version,
            received_at,idempotency_key,request_digest,source_sha256,language)
            VALUES('{receipt}','{user.id}','{period}-01','{event}','{version}','{version}','{period}-03 00:01',
            gen_random_uuid(),decode(repeat('00',32),'hex'),decode(repeat('00',32),'hex'),'python');
        """)

    def post(user,action,status=200,**fields):
        return user.post("admin/championship/"+action,{"month":period,"division":"junior",**fields},status)

    assert "pending_judging" in post(coordinator,"check")
    post(coordinator,"freeze",409)
    sql(f"UPDATE submissions SET state='AC' WHERE id IN ('{left}','{right}')")
    sql(f"INSERT INTO score_adjustments(owner_id,target_id,delta,reason) VALUES('{alice.id}','{event}',1,'fixture')")
    assert "ledger_mismatch" in post(coordinator,"check")
    post(coordinator,"freeze",409)
    sql(f"INSERT INTO score_adjustments(owner_id,target_id,delta,reason) VALUES('{alice.id}','{event}',-1,'fixture')")
    assert post(coordinator,"freeze") == {"version":1}
    snapshot = post(coordinator,"snapshots",version=1)[0]
    assert [r["rank"] for r in snapshot["rows"]] == [1,1]
    prize = dict(version=1,recipient=alice.id)
    sql(f"""INSERT INTO audit_logs(request_id,actor_id,action,target_type,target_id,before_state,after_state,reason,occurred_at)
        VALUES(gen_random_uuid(),'{bob.id}','draft.read','draft','{draft}','','','fixture','{period}-01')""")
    assert any(row["conflicted"] and row["amount_paise"] is None for row in post(first,"allocations",version=1))
    post(first,"approve",409,**prize)
    post(reviewer,"verify",note="Supervised solution explanation verified.",**prize)
    assert post(first,"approve",**prize)["amount_paise"] == 5000
    post(first,"approve",409,**prize)
    post(first,"record",409,reference="TEST-"+event,**prize)
    post(second,"approve",**prize)
    sql(f"INSERT INTO integrity_cases(submission_id,opened_by,reason,state) VALUES('{left}','{reviewer.id}','Rehearsal','appealed')")
    post(second,"record",409,reference="TEST-"+event,**prize)
    sql(f"UPDATE integrity_cases SET state='overturned' WHERE submission_id='{left}'")
    post(second,"record",reference="TEST-"+event,**prize)
    sql(f"""SELECT queue_event_rejudge('{event}',NULL);
            UPDATE submissions SET state='AC' WHERE id='{left}';
            UPDATE submissions SET state='WA' WHERE id='{right}';
        """)
    post(first,"approve",409,**prize)
    assert post(coordinator,"freeze",version=1) == {"version":2}
    assert post(coordinator,"snapshots",version=1)[0] == snapshot
    assert len(post(coordinator,"snapshots",version=2)[0]["rows"]) == 1
    print("Passed month closure, reconciliation, shared prizes, appeal gate and snapshot correction")


if __name__ == "__main__":
    check()
