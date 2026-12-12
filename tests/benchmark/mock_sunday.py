"""Run the accelerated no-prize Sunday drill on a fresh local benchmark stack."""

import json
import os
import time
import uuid
from datetime import datetime, timedelta
from pathlib import Path
from urllib.parse import urlsplit

import psycopg
from fixture import SOURCES, seed
from playwright.sync_api import expect, sync_playwright


class Actor:
    def __init__(self, browser, site, token):
        self.context = browser.new_context(base_url=site)
        self.context.add_cookies([{"name": "iiitgsolve_session", "value": token, "url": site}])
        self.page = self.context.new_page()
        self.page.set_default_timeout(10000)
        self.csrf = self.api("me")["csrf"]

    def api(self, path, body=None, status=200):
        headers = {"X-CSRF-Token": self.csrf} if body else {}
        if path == "submissions":
            headers["Idempotency-Key"] = str(uuid.uuid4())
        res = self.context.request.fetch(
            "/api/v1/" + path,
            method="POST" if body else "GET",
            data=body,
            headers=headers,
            max_redirects=0,
        )
        assert res.status == status, (path, res.status, status)
        return res.json() if status == 200 else None

    def contest(self):
        (only,) = self.api("contests")["contests"]
        return only

    def tab(self, role, name, key=None):
        target = self.page.get_by_role(role, name=name, exact=True)
        expect(target).to_be_visible(timeout=12000)
        expect(target).to_be_enabled()
        for _ in range(24):
            if target.evaluate("el => el === document.activeElement"):
                if key:
                    self.page.keyboard.press(key)
                return
            self.page.keyboard.press("Tab")
        raise AssertionError(f"Cannot reach {name} using Tab")

    def register(self, division):
        self.page.goto("/contests")
        c = self.contest()
        assert c["division"] == division and c["state"] == "upcoming" and not c["problems"]
        self.tab("checkbox", "I accept these contest rules.", "Space")
        self.tab("button", "Register", "Enter")
        expect(self.page.get_by_role("status")).to_have_text("Registered.")
        assert self.contest()["registered"] and not self.contest()["problems"]

    def solve(self, language, title):
        self.page.reload()
        self.tab("link", title, "Enter")
        self.tab("button", "Accept rules and open ranked editor", "Enter")
        if language == "cpp":
            self.tab("combobox", "Language", "Home")
        self.tab("checkbox", "Use plain-text editor", "Space")
        self.tab("textbox", "Solution code")
        self.page.keyboard.press("Control+a")
        self.page.keyboard.type(SOURCES[language])
        self.tab("button", "Submit for ranking", "Enter")
        link = self.page.locator('a[href^="/api/v1/submissions/"]')
        receipt = link.inner_text()
        expect(self.page.get_by_text("Accepted", exact=False)).to_be_visible(timeout=20000)
        return receipt

    def statement(self, note, state):
        self.page.goto("/integrity")
        self.tab("textbox", "Statement")
        self.page.keyboard.insert_text(note)
        self.tab("button", "Record action", "Enter")
        expect(self.page.get_by_text("· " + state, exact=False)).to_be_visible()


def review(student, other, reviewers, receipt, language):
    opener, approver, independent = reviewers
    case = opener.api("admin/integrity", {"submission_id": receipt, "reason": "Mock walkthrough"})["id"]
    evidence = f"admin/integrity/{case}/evidence"
    other.api(evidence, status=403)
    assert opener.api(evidence)["source"] == SOURCES[language]

    def act(actor, action, note, status=200):
        actor.api(f"integrity/{case}/actions", {"action": action, "note": note}, status)

    act(opener, "notify", "Explain the boundary case.")
    act(other, "respond", "Unrelated account", 403)
    student.statement("The empty sum is zero.", "responded")
    act(opener, "evidence", "Private drill observation")
    act(opener, "propose_disqualification", "Simulated discrepancy")
    act(opener, "approve_disqualification", "Same reviewer", 403)
    act(
        approver,
        "approve_disqualification",
        "Reviewed simulated evidence and response.",
    )
    assert "Private drill observation" not in str(student.api("integrity"))
    student.statement("Please review the empty sum again.", "appealed")
    for prior in (opener, approver):
        act(prior, "overturn", "Prior reviewer", 403)
    act(independent, "overturn", "Explanation covers zero.")
    assert student.api("integrity")[0]["state"] == "overturned"


def check_blockers(db, event_id, receipt):
    # Keep deliberately inconsistent fixture data invisible to other clients.
    query = (Path(__file__).resolve().parents[2] / "backend/internal/access/reconciliation.sql").read_text()

    def report():
        return db.execute(query.replace("$1", "%(id)s"), {"id": event_id}).fetchone()[0]

    with db.transaction(force_rollback=True):
        db.execute("UPDATE integrity_cases SET state='appealed' WHERE submission_id=%s", (receipt,))
        pending = report()
        assert pending["open_cases"] == 1 and not pending["reconciled"]
        db.execute("UPDATE integrity_cases SET state='upheld' WHERE submission_id=%s", (receipt,))
        excluded = report()
        assert excluded["ledger_points"] == 100 and excluded["eligible_points"] == 0
    with db.transaction(force_rollback=True):
        db.execute(
            """INSERT INTO score_adjustments(owner_id,target_id,delta,reason)
            SELECT owner_id,event_id,-1,'synthetic discrepancy' FROM submissions WHERE id=%s""",
            (receipt,),
        )
        mismatch = report()
        assert mismatch["mismatches"] == 1 and not mismatch["reconciled"]


def drill(db, browser, site):
    tokens = seed(db, 6)
    db.execute("""INSERT INTO user_roles SELECT id,CASE WHEN email='bench-3@iiitg.ac.in'
        THEN 'coordinator' ELSE 'integrity_reviewer' END FROM users WHERE email ~ '^bench-[3-6]@'""")
    junior, senior, admin, *reviewers = [Actor(browser, site, t) for t in tokens]
    if os.getenv("MOCK_REQUIRE_BETA") == "true":
        assert admin.api("me/access")["closed_beta"]
        for action in ("verify", "allocations", "approve", "record"):
            admin.api("admin/championship/" + action, {"month": "2026-01"}, 404)
        junior.api("runs", {"language": "python"}, 404)
        assert not db.execute(
            "SELECT has_table_privilege('iiitgsolve_api','rehearsal_payouts','INSERT')"
        ).fetchone()[0]
    today = db.execute("SELECT (now() AT TIME ZONE 'Asia/Kolkata')::date").fetchone()[0]
    # Schedule next week through the normal draw, then advance only these disposable windows.
    sunday = today + timedelta(days=13 - today.weekday())
    for division in ("junior", "senior"):
        admin.api("admin/contests", {"division": division, "date": sunday.isoformat()})
    assert dict(
        db.execute("SELECT division,count(*) FROM approved_problem_pool GROUP BY division").fetchall()
    ) == {"junior": 1, "senior": 1}
    junior.register("junior")
    senior.register("senior")
    db.execute(
        """UPDATE contests SET opens_at=now()-interval '1 minute', closes_at=now()+interval '89 minutes',
        local_date=first_day+(7-extract(isodow FROM first_day)::int)
        FROM (SELECT date_trunc('month',now() AT TIME ZONE 'Asia/Kolkata')::date AS first_day) m"""
    )
    print("Both registrations passed. Four scheduled slots and one synthetic reserve per division.")
    for student, other, language in [
        (junior, senior, "python"),
        (senior, junior, "cpp"),
    ]:
        c = student.contest()
        assert [p["points"] for p in c["problems"]] == [100, 200, 300, 400]
        slot = c["problems"][0]["id"]
        other.api(f"events/{slot}/problem", status=404)
        path = "contests/" + c["id"] + "/questions"
        question = {"question": "Is zero included?"}
        q = student.api(path, question)["id"]
        admin.api("admin/contests/questions/" + q, {"answer": "Yes."})
        assert student.contest()["questions"][0]["answer"] == "Yes."
        assert all(x["id"] != q for x in other.contest()["questions"])
        assert all(x["id"] != q for x in other.api("notifications"))
        pending = student.api(path, {"question": "Pending at cancellation"})["id"]
        actions = "admin/events/" + c["id"] + "/actions"

        def incident(action, revision, status=200, *, actions=actions, **fields):
            result = admin.api(
                actions,
                dict(action=action, revision=revision, reason="Mock " + action, **fields),
                status,
            )
            if status == 200:
                assert result == {"revision": revision + 1}

        incident("pause", 0)
        student.api(path, question, 404)
        student.api(f"events/{slot}/problem", status=404)
        submission = {
            "event_id": slot,
            "language": language,
            "source": SOURCES[language],
        }
        student.api("submissions", submission, 404)
        assert other.contest()["state"] == ("open" if student is junior else "cancelled")
        incident("resume", 0, 409)
        deadline = datetime.fromisoformat(c["closes_at"]) + timedelta(minutes=5)
        incident("extend", 1, deadline=deadline.isoformat())
        incident("resume", 2)
        assert datetime.fromisoformat(student.contest()["closes_at"]) == deadline
        if os.getenv("MOCK_REQUIRE_BETA") == "true":
            student.api("submissions", submission, 400)
        receipt = student.solve(language, c["problems"][0]["title"])
        incident("rejudge", 3, target_id=slot)
        for _ in range(100):
            if db.execute(
                """SELECT count(*) FROM judged_generations g JOIN replay_checks r USING(submission_id)
                WHERE g.submission_id=%s AND g.verdict='AC' AND r.status='match'""",
                (receipt,),
            ).fetchone() == (2,):
                break
            time.sleep(0.2)
        else:
            raise AssertionError("Missing replay match or accepted rejudge")
        assert student.contest()["standings"][0]["points"] == 100
        review(student, other, reviewers, receipt, language)
        assert student.contest()["standings"][0]["points"] == 100
        print(
            c["division"],
            language,
            "keyboard submission, replay, rejudge and appeal passed",
        )
        report = "admin/events/" + c["id"] + "/reconciliation"
        student.api(report, status=403)
        assert not admin.api(report)["reconciled"]
        # Close the disposable window before testing cancellation and ledger reversal.
        db.execute("UPDATE contests SET closes_at=now() WHERE id=%s", (c["id"],))
        result = admin.api(report)
        assert result["reconciled"] and result["receipts"] == result["solves"] == 1, result
        assert result["ledger_points"] == result["eligible_points"] == 100
        check_blockers(db, c["id"], receipt)
        admin.page.goto("/event-operations")
        admin.page.get_by_role("combobox", name="Event", exact=True).select_option(c["id"])
        admin.tab("button", "Check event results", "Enter")
        expect(admin.page.get_by_text("Reconciled · closed", exact=False)).to_be_visible()
        with admin.page.expect_download() as saved:
            admin.tab("link", "Save this report", "Enter")
        snapshot = json.loads(saved.value.path().read_text())
        assert snapshot["id"] == c["id"] and snapshot["eligible_points"] == 100
        print(c["division"], "closed event reconciled", result)
        db.execute("UPDATE contests SET closes_at=%s WHERE id=%s", (deadline, c["id"]))
        incident("cancel", 4)
        cancelled = admin.api(report)
        assert not cancelled["reconciled"] and cancelled["ledger_points"] == cancelled["mismatches"] == 0
        assert student.contest()["state"] == "cancelled"
        assert all(x["id"] != pending for x in admin.api("admin/contests/questions"))
        admin.api("admin/contests/questions/" + pending, {"answer": "Late"}, 409)
        student.api("submissions", submission, 404)
        assert not student.contest()["standings"]
        incident("resume", 5, 409)
        assert db.execute(
            "SELECT original,points,accepted FROM championship_net WHERE target_id=%s",
            (slot,),
        ).fetchall() == [(100, 0, False)]
        if student is junior:
            assert senior.contest()["state"] == "open"
    audited = dict(db.execute("SELECT action,count(*) FROM audit_logs GROUP BY action").fetchall())
    for action in (
        "contest.schedule",
        "contest.answer",
        "event.pause",
        "event.extend",
        "event.resume",
        "event.rejudge",
        "event.cancel",
        "integrity.appeal",
        "integrity.overturn",
    ):
        assert audited.get(action) == 2, action
    print("Both cancellations preserved the awards and reversed all points.")


if __name__ == "__main__":
    site = os.environ["MOCK_SITE"]
    if not __debug__ or urlsplit(site).hostname not in (
        "localhost",
        "127.0.0.1",
        "::1",
    ):
        raise ValueError("Use loopback and enable Python assertions")
    with psycopg.connect(autocommit=True) as db, sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=os.getenv("MOCK_BROWSER"))
        try:
            drill(db, browser, site)
        finally:
            browser.close()
