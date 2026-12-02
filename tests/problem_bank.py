"""Run on a disposable Compose stack. Builds real WASI fixtures with the installed Go toolchain."""
import base64
import copy
import os
from pathlib import Path
import subprocess
import tempfile

from access import Account, refused
from student_workspace import check_workspace
from eligibility import PREFIX, api, sql


def program(source, directory):
    binary = directory / (source.stem + ".wasm")
    subprocess.run(["go", "build", "-trimpath", "-ldflags=-s -w", "-o", binary, source],
                   check=True, env={**os.environ, "GOOS": "wasip1", "GOARCH": "wasm", "CGO_ENABLED": "0"})
    return base64.b64encode(binary.read_bytes()).decode()


def check():
    setter, reviewer, student = [Account("bank-" + role) for role in ["setter", "reviewer", "student"]]
    # Synthetic identities get fixture grants; the staff suite exercises real dual approval.
    sql(f"INSERT INTO user_roles VALUES ('{setter.id}','setter'),('{setter.id}','reviewer'),('{reviewer.id}','reviewer')")
    fixtures = Path(__file__).parent.resolve() / "fixtures" / "triangular"
    with tempfile.TemporaryDirectory() as directory:
        tmp = Path(directory)
        ref = program(fixtures / "reference.go", tmp)
        oracle = program(fixtures / "oracle.go", tmp)
        wrong = tmp / "wrong.go"
        wrong.write_text((fixtures / "oracle.go").read_text().replace("sum += i","sum += i + 1"))
        wrong_source = wrong.read_text()
        assert wrong_source != (fixtures / "oracle.go").read_text()
        bad_oracle = program(wrong, tmp)

    package = {
        "title": "Triangular numbers", "statement": "Sum integers from 1 to n.",
        "difficulty": "easy", "division": "junior", "topics": ["arithmetic"],
        "limits": {"time_ms": 4000, "memory_mib": 128, "output_bytes": 512},
        "constraints": "0 <= n <= 100", "provenance": "Original synthetic fixture",
        "editorial": "Use n(n+1)/2.", "interface": "stdin",
        "templates": {lang: {"starter": starter, "wrapper": ""} for lang, starter in
                      [("python", "# Read n"), ("cpp", "// Read n")]},
        "cases": [{"kind": k, "input": inp, "expected": out} for k, inp, out in
                  [("example", "3", "6"), ("boundary", "0", "0"), ("hidden", "7", "28")]],
        "reference_wasm": ref, "oracle_wasm": oracle,
        "reference_source": (fixtures / "reference.go").read_text(), "oracle_source": (fixtures / "oracle.go").read_text(),
    }
    draft = setter.post("admin/drafts", {"statement": "Legacy draft " + PREFIX})["id"]
    assert draft in setter.get("admin/drafts")
    root = "admin/drafts/" + draft + "/versions"
    pool = f"SELECT id FROM approved_problem_pool WHERE draft_id='{draft}'"
    reviewer.post("admin/drafts/" + draft + "/review", {})
    assert sql(pool) == ""
    api(student.client, "admin/versions", 403)
    bad = setter.post(root, {**package, "oracle_wasm": bad_oracle, "oracle_source": wrong_source})
    assert bad["revision"] == 1
    path = "admin/versions/" + bad["id"]
    api(student.client, path, 404)
    reviewer.post(path + "/approve", {}, 409)
    report = setter.post(path + "/validate", {})
    assert not report["passed"] and "Brute-force oracle" in report["message"], report
    reviewer.post(path + "/approve", {}, 409)
    assert sql(pool) == ""
    package["statement"] += " Return a single integer."
    good = setter.post(root, package)
    assert good["revision"] == 2 and setter.post(root, package) == good
    path = "admin/versions/" + good["id"]
    assert reviewer.get(path)["package"] == package
    report = reviewer.post(path + "/validate", {})
    assert report["passed"] and report["checked"] == 3, report
    setter.post(path + "/approve", {}, 403)
    assert sql(pool) == ""
    reviewer.post(path + "/approve", {})
    reviewer.post(path + "/approve", {})
    assert sql(pool) == good["id"]
    assert reviewer.get(path)["state"] == "approved"
    for table, column in [("problem_versions", "title=title"), ("problem_validations", "passed=false"),
                          ("problem_approvals", "reviewer_id=author_id")]:
        refused(f"SET ROLE iiitgsolve_api; UPDATE {table} SET {column};")
    correction = copy.deepcopy(package)
    correction["cases"][1]["expected"] = "wrong boundary"
    latest = setter.post(root, correction)
    assert latest["revision"] == 3
    failed = setter.post("admin/versions/" + latest["id"] + "/validate", {})
    assert not failed["passed"] and "boundary" in failed["message"], failed
    assert sql(pool) == good["id"] and reviewer.get(path)["package"] == package
    assert sql(f"SELECT count(*) FROM draft_conflicts WHERE draft_id='{draft}' AND user_id='{reviewer.id}'") == "1"
    print("Passed private package, differential validation, approval and immutability checks")
    check_workspace(student, good["id"], package)


if __name__ == "__main__":
    check()
