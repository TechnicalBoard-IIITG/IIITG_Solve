"""Render the standalone beta stack with synthetic values, without contacting Docker."""

import json
import os
import subprocess

command = ["docker", "compose", "-f", "infra/beta/compose.yaml", "config", "--format", "json"]
env = {"PATH": os.environ["PATH"], "COMPOSE_DISABLE_ENV_FILE": "1"}
for key in ("HOME", "USERPROFILE", "LOCALAPPDATA", "APPDATA", "SYSTEMROOT", "ProgramFiles", "ProgramData"):
    if key in os.environ:
        env[key] = os.environ[key]
env.setdefault("HOME", os.environ.get("USERPROFILE", ""))
env.update({
    "BACKEND_IMAGE": "backend@sha256:" + "a" * 64,
    "FRONTEND_IMAGE": "frontend@sha256:" + "b" * 64,
    "PGHOST": "postgres.invalid",
    "PGDATABASE": "beta",
    "SMTP_ADDRESS": "mail.invalid:465",
    "S3_BUCKET": "private",
    "S3_ENDPOINT": "store.invalid:443",
    "JUDGE0_URL": "https://judge.invalid",
    "JUDGE0_TOKEN": "synthetic",
    "REPLAY_RETENTION_DAYS": "90",
    "BETA_APPROVAL_REF": "synthetic-test-only",
})
for role in ("API", "SCHEDULER", "WORKER"):
    for key in ("DB_PASSWORD", "STORAGE_SECRET", "STORAGE_KEY"):
        env[f"{role}_{key}"] = f"{role}_{key}"

for required in ("BETA_APPROVAL_REF", "REPLAY_RETENTION_DAYS", "JUDGE0_TOKEN", "SMTP_ADDRESS"):
    result = subprocess.run(command, env={**env, required: ""}, capture_output=True, text=True)
    assert result.returncode and required in result.stderr, required

stack = json.loads(subprocess.check_output(command, env=env))
services = stack["services"]
assert set(services) == {"api", "frontend", "scheduler", "worker", "validator"}
assert stack["networks"]["validation"]["internal"]
assert set(services["validator"]["networks"]) == {"validation"}
assert services["frontend"]["ports"][0]["host_ip"] == "127.0.0.1"
for name, service in services.items():
    values = service.get("environment", {})
    assert ("JUDGE0_TOKEN" in values) == (name == "worker")
    assert "MOCK_RUN_URL" not in values
    if name != "frontend":
        assert not service.get("ports") and service["read_only"]
    if name in ("api", "scheduler", "worker"):
        assert values["DATABASE_URL"] == f"user=iiitgsolve_{name} sslmode=verify-full"
        assert values["PGPASSWORD"] == name.upper() + "_DB_PASSWORD"
        assert values["S3_LOCAL_HTTP"] == "false"
        assert values["S3_SECRET_KEY"] == name.upper() + "_STORAGE_SECRET"
api = services["api"]["environment"]
assert api["CLOSED_BETA"] == "true" and api["AUTH_LOCAL_MAIL"] == "false"
print("Closed-beta configuration checks passed")
