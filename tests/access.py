"""Run on a disposable Step 4 Compose database with no bootstrapped staff."""
import json
from concurrent.futures import ThreadPoolExecutor
from subprocess import CalledProcessError

from eligibility import PREFIX, api, browser, challenge, roster, sql


class Account:
    def __init__(self, suffix):
        self.name = PREFIX + "-" + suffix
        roster(self.name, 1)
        self.client = browser()
        self.login()
        self.id = self.get("me/access")["id"]

    def login(self):
        api(self.client, "auth/verify", 204, challenge(self.client, self.name))
        self.csrf = self.get("me")["csrf"]

    def get(self, path):
        return json.loads(api(self.client, path, 200))

    def post(self, path, body, expected=200):
        data = api(self.client, path, expected, body, {"X-CSRF-Token": self.csrf})
        return json.loads(data) if expected == 200 else None


def refused(statement):
    try:
        sql(statement)
    except CalledProcessError:
        return
    raise AssertionError("Database unexpectedly allowed restricted operation")


def check():
    assert sql("SELECT count(*) FROM user_roles") == "0", "Use an empty disposable staff database"
    first, second, setter, reviewer, student = [Account(x) for x in ["first","second","setter","reviewer","student"]]
    bootstrap = f"SELECT bootstrap_staff('{first.name}@iiitg.ac.in','{second.name}@iiitg.ac.in')"
    sql(bootstrap)
    refused(bootstrap)
    for admin in [first, second]:
        api(admin.client, "me", 401)
        admin.login()
    base = "admin/role-changes"

    def proposal(target, role, action="grant"):
        return {"target_id": target.id, "role": role, "action": action, "reason": "staff_assignment"}

    def apply(target, role, action="grant", concurrent=False):
        body = proposal(target, role, action)
        pending = first.post(base, body)["id"]
        path = base + "/" + pending + "/decision"
        vote = {"decision": "approve"}
        first.post(path, vote, 403)
        first.post(base, body, 409)
        assert pending in [entry["id"] for entry in second.get(base)]
        if concurrent:
            def decide():
                try:
                    second.post(path, vote)
                    return "applied"
                except AssertionError as err:
                    assert err.args[0] == (path, 409, 200), err
                    return "already decided"
            with ThreadPoolExecutor(max_workers=2) as workers:
                assert sorted(workers.map(lambda _: decide(), range(2))) == ["already decided", "applied"]
        else:
            second.post(path, vote)
        second.post(path, vote, 409)
        api(target.client, "me", 401)
        target.login()

    assert student.get("me/access")["permissions"] == []
    api(browser(), base, 401)
    api(student.client, base, 403)
    api(first.client, base, 403, proposal(setter, "setter"))
    first.post(base, proposal(first, "setter"), 403)
    first.post(base, {**proposal(setter, "setter"), "reason": "private text"}, 400)
    rejected = first.post(base, proposal(student, "setter"))["id"]
    second.post(base + "/" + rejected + "/decision", {"decision": "reject"})
    assert student.get("me/access")["permissions"] == []
    apply(setter, "setter", concurrent=True)
    apply(setter, "reviewer")
    apply(reviewer, "reviewer")
    apply(reviewer, "prize_approver")
    body = {"statement": "PRIVATE-CONTENT-" + PREFIX}
    draft = setter.post("admin/drafts", body)["id"]
    path = "admin/drafts/" + draft
    setter.post(path + "/review", {}, 403)
    api(student.client, path, 404)
    assert reviewer.get(path)["statement"] == body["statement"]
    reviewer.post(path + "/review", {})
    assert sorted(reviewer.get(path + "/conflicts")) == sorted([setter.id,reviewer.id])
    api(student.client, path + "/conflicts", 403)
    secret_source = "PRIVATE-SOURCE-" + PREFIX
    source = sql(f"INSERT INTO submission_sources(owner_id,source_code) VALUES('{student.id}','{secret_source}') RETURNING id;").splitlines()[0]
    assert student.get("submission-sources/" + source)["source"] == secret_source
    api(setter.client, "submission-sources/" + source, 404)
    api(first.client, "submission-sources/" + source, 404)
    api(reviewer.client, "admin/audit", 403)
    log = first.get("admin/audit")
    assert {"role.bootstrap","role.propose","role.apply","role.decide","draft.create","draft.read","draft.review"} <= {row["action"] for row in log}
    assert all(row["reason"] and row["request_id"] and row["occurred_at"] for row in log)
    assert body["statement"] not in json.dumps(log) and secret_source not in json.dumps(log)
    assert "@iiitg.ac.in" not in json.dumps(log) and first.csrf not in json.dumps(log)
    applied = next(row for row in log if row["action"] == "role.apply" and row["target_id"] == setter.id)
    assert any(row["action"] == "role.decide" and row["request_id"] == applied["request_id"] for row in log)
    for command in ["DELETE FROM audit_logs","UPDATE audit_logs SET reason='changed'","TRUNCATE audit_logs",bootstrap]:
        refused("SET ROLE iiitgsolve_api; " + command)
    apply(setter, "setter", "revoke")
    setter.post("admin/drafts", body, 403)
    print("Passed permission, ownership, dual approval, conflict and audit checks")


if __name__ == "__main__":
    check()
