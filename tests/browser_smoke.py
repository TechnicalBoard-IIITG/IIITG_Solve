"""Drive the main student and staff screens in an installed Chrome or Edge.

Needs Node 22+ and the running Compose app, after tests/problem_bank.py has stored an approved package.
Set CHROME to the browser binary if it is not in a usual place.
"""
import os
from pathlib import Path
import shutil
import subprocess

from eligibility import MAIL, PREFIX, SITE, api, browser, challenge, roster, sql
from student_workspace import add_daily, open_daily

INSTALLED = ("google-chrome", "chromium", "chrome",
             r"C:\Program Files\Google\Chrome\Application\chrome.exe",
             r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
             "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")


def check():
    chrome = os.getenv("CHROME") or next((p for p in map(shutil.which, INSTALLED) if p), None)
    assert chrome, "Install Chrome or Edge, or set CHROME"
    approved = sql("""SELECT v.id FROM problem_versions v JOIN problem_approvals a ON a.version_id=v.id
      WHERE v.division='junior' AND v.title='Triangular numbers' ORDER BY v.created_at LIMIT 1""")
    assert approved, "Run tests/problem_bank.py first"
    student, staff, reviewer = PREFIX + "-ui", PREFIX + "-ui-staff", PREFIX + "-ui-reviewer"
    roster(student, 1)
    for account in (staff, reviewer):
        roster(account, 2)
        api(client := browser(), "auth/verify", 204, challenge(client, account))
    sql(f"INSERT INTO user_roles(user_id,role) SELECT u.id,r.name FROM users u,roles r WHERE u.email='{staff}@iiitg.ac.in'")
    sql(f"INSERT INTO user_roles(user_id,role) SELECT id,'reviewer' FROM users WHERE email='{reviewer}@iiitg.ac.in'")
    event, _ = add_daily(approved)
    open_daily(event)
    try:
        subprocess.run(["node", str(Path(__file__).with_suffix(".mjs"))], check=True, timeout=240, env={
            **os.environ, "SITE": SITE, "MAIL": MAIL, "CHROME": chrome, "EVENT": event,
            "STUDENT": student + "@iiitg.ac.in", "STAFF": staff + "@iiitg.ac.in",
            "REVIEWER": reviewer + "@iiitg.ac.in"})
    finally:
        sql(f"UPDATE daily_events SET state='closed',closes_at=now() WHERE id='{event}'")
    assert sql(f"SELECT count(*) FROM submissions WHERE event_id='{event}'") == "1"
    print("Passed student and staff browser smoke checks")


if __name__ == "__main__":
    check()
