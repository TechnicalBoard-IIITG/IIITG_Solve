"""Exercise the local Compose app with synthetic students and Mailpit."""
import http.cookiejar
import json
import os
import re
import subprocess
import time
import uuid
from urllib.error import HTTPError
from urllib.request import build_opener, HTTPCookieProcessor, Request, urlopen

SITE = "http://127.0.0.1:" + os.getenv("FRONTEND_PORT", "3000")
MAIL = "http://127.0.0.1:" + os.getenv("MAIL_PORT", "8025")
PREFIX = "test-" + uuid.uuid4().hex[:12]
HEADER = "email,roll_number,active,effective_month,study_year\n"


def compose(*args, stdin=None):
    return subprocess.check_output(["docker", "compose", "exec", "-T", *args],
                                   input=stdin, text=True).strip()


def sql(statement):
    return compose("db", "psql", "-XAt", "-v", "ON_ERROR_STOP=1",
                   "-U", "iiitgsolve_dev", "-d", "iiitgsolve", stdin=statement)


def roster(student, year, active=True, month="2020-01-01"):
    subprocess.run(["docker","compose","run","--rm","-T","roster"], check=True, text=True,
                   input=HEADER + f"{student}@iiitg.ac.in,{student},{active},{month},{year}\n")


def browser():
    return build_opener(HTTPCookieProcessor(http.cookiejar.CookieJar()))


def api(client, path, expected, body=None, headers=None):
    request = Request(SITE + "/api/v1/" + path,
                      data=json.dumps(body).encode() if body is not None else None,
                      headers={"Content-Type": "application/json", **(headers or {})})
    try:
        response = client.open(request, timeout=15)
    except HTTPError as error:
        response = error
    with response:
        assert response.status == expected, (path, response.status, expected)
        return response.read()


def inbox_code(address):
    for _ in range(20):
        with urlopen(MAIL + "/api/v1/messages", timeout=5) as response:
            messages = json.load(response)["messages"]
        for message in messages:
            if any(to["Address"] == address for to in message["To"]):
                with urlopen(MAIL + "/api/v1/message/" + message["ID"], timeout=5) as response:
                    return re.search(r"code is (\d{8})", json.load(response)["Text"])[1]
        time.sleep(0.2)
    raise AssertionError("Expected local verification email")


def challenge(client, student):
    email = student + "@iiitg.ac.in"
    api(client, "auth/code", 202, {"email": email.upper()})
    return {"email": email, "code": inbox_code(email)}


def check():
    client = browser()
    junior, senior = PREFIX + "-j", PREFIX + "-s"
    roster(junior, 1)
    roster(senior, 4)
    api(client, "me", 401)
    api(client, "auth/code", 202, {"email": "student@iiitg.ac.in.invalid"})
    api(client, "auth/verify", 401, {"email": "student@iiitg.ac.in.invalid", "code": "00000000"})
    api(client, "auth/verify", 401, challenge(client, PREFIX + "-unlisted"))
    code = challenge(client, junior)
    api(client, "auth/code", 202, {"email": code["email"]})
    api(browser(), "auth/verify", 401, code)
    api(client, "auth/verify", 400, {**code, "division": "senior"})
    api(client, "auth/verify", 204, code)
    api(client, "auth/verify", 401, code)
    profile = json.loads(api(client, "me", 200))
    assert profile["division"] == "junior"
    api(client, "auth/logout", 403, {})
    api(client, "auth/logout", 204, {}, {"X-CSRF-Token": profile["csrf"]})
    api(client, "me", 401)
    code = challenge(client, senior)
    api(client, "auth/verify", 204, code)
    assert json.loads(api(client, "me", 200))["division"] == "senior"
    roster(senior, 4, active=False)
    api(client, "me", 401)
    roster(senior, 4)
    api(client, "me", 401)
    inactive = PREFIX + "-inactive"
    roster(inactive, 2, active=False)
    api(client, "auth/verify", 401, challenge(client, inactive))
    exhausted = challenge(client, PREFIX + "-attempts")
    wrong = {**exhausted, "code": "wrong"}
    for _ in range(5):
        api(client, "auth/verify", 401, wrong)
    api(client, "auth/verify", 401, exhausted)
    assert sql(f"SELECT attempts FROM otp_challenges WHERE email='{exhausted['email']}';") == "5"
    expiry = PREFIX + "-expired"
    roster(expiry, 3)
    expired = challenge(client, expiry)
    sql(f"UPDATE otp_challenges SET expires_at=now() WHERE email='{expired['email']}';")
    api(client, "auth/verify", 401, expired)
    session_expiry = PREFIX + "-session"
    roster(session_expiry, 3)
    api(client, "auth/verify", 204, challenge(client, session_expiry))
    sql(f"UPDATE sessions SET expires_at=now() FROM users WHERE user_id=users.id AND email='{session_expiry}@iiitg.ac.in';")
    api(client, "me", 401)
    # Kolkata midnight at the June/July boundary in a fixed future fixture.
    roster(junior, 2, month="2099-07-01")
    def division(instant):
        return sql(f"SELECT monthly_division(id,'{instant}') FROM users WHERE email='{junior}@iiitg.ac.in';")
    assert division("2099-06-30 18:29:59+00") == "junior"
    assert division("2099-06-30 18:30:00+00") == "senior"
    roster(junior, 2, month="2099-06-01")
    assert division("2099-06-30 18:29:59+00") == "junior"
    print("Passed email sign-in, roster, session and monthly division checks")


if __name__ == "__main__":
    check()
