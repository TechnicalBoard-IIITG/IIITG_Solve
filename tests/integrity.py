"""Exercise case privacy, evidence, dual decisions and independent appeal."""
from access import Account
from eligibility import api, sql


def check(student, receipt):
    opener, approver, independent = [Account("integrity-" + label) for label in ("open","approve","appeal")]
    for reviewer in (opener, approver, independent):
        sql(f"INSERT INTO user_roles VALUES('{reviewer.id}','integrity_reviewer')")
    points = f"SELECT coalesce(sum(points),0) FROM score_ledger WHERE owner_id='{student.id}'"
    before = sql(points)
    case = opener.post("admin/integrity", {"submission_id":receipt,"reason":"Explain the submitted algorithm"})["id"]
    path = "integrity/" + case + "/actions"
    evidence = "admin/integrity/" + case + "/evidence"
    assert sql(points) == before and student.get("integrity") == []
    api(student.client,evidence,403)
    assert opener.get(evidence)["source"]
    assert any(item["id"] == case for item in opener.get("admin/integrity"))

    def act(account, action, note, status=200):
        return account.post(path,{"action":action,"note":note},status)

    act(opener,"finalist_check","Supervised walkthrough covered complexity and boundary cases.")
    act(opener,"notify","Please explain your approach.")
    act(independent,"respond","Unrelated student",403)
    act(student,"respond","I derived the recurrence from the base case.")
    act(opener,"propose_disqualification","Review required",409)
    act(opener,"evidence","Private interview observations and alternative explanations.")
    act(opener,"propose_disqualification","Documented discrepancy in the supervised explanation.")
    act(opener,"approve_disqualification","Second approval",403)
    act(approver,"approve_disqualification","Evidence and response reviewed.")
    assert student.get("integrity")[0]["state"] == "disqualified"
    assert "Private interview" not in str(student.get("integrity"))
    act(student,"appeal","Please consider my explanation of the edge case.")
    for reviewer in (opener,approver):
        act(reviewer,"overturn","Prior reviewer",403)
    act(independent,"overturn","Independent review supports the student explanation.")
    assert student.get("integrity")[0]["state"] == "overturned"
    assert sql(points) == before
