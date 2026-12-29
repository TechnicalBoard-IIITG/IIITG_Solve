"""Unit checks for infra/judge/check_config.py using synthetic values only."""
from pathlib import Path
import sys
import tempfile

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "infra" / "judge"))

import check_config  # noqa: E402


def valid_config():
    return (
        "POSTGRES_HOST=db\n"
        "POSTGRES_DB=judge0\n"
        "POSTGRES_USER=judge0\n"
        "POSTGRES_PASSWORD=synthetic-db-password-0001\n"
        "REDIS_HOST=redis\n"
        "REDIS_PASSWORD=synthetic-redis-password-0002\n"
        "AUTHN_HEADER=X-Auth-Token\n"
        "AUTHN_TOKEN=synthetic-auth-token-0003\n"
        "ENABLE_NETWORK=false\n"
        "ALLOW_ENABLE_NETWORK=false\n"
        "ENABLE_CALLBACKS=false\n"
        "ENABLE_ADDITIONAL_FILES=false\n"
        "ENABLE_COMPILER_OPTIONS=false\n"
        "ENABLE_COMMAND_LINE_ARGUMENTS=false\n"
        "ENABLE_WAIT_RESULT=false\n"
        "ENABLE_BATCHED_SUBMISSIONS=false\n"
        "MAX_CPU_TIME_LIMIT=5\n"
        "MAX_WALL_TIME_LIMIT=12\n"
        "MAX_MEMORY_LIMIT=262144\n"
        "MAX_MAX_FILE_SIZE=65\n"
        "MAX_MAX_PROCESSES_AND_OR_THREADS=32\n"
    )


def main():
    # Example template must fail until secrets are supplied.
    example_text = (ROOT / "infra" / "judge" / "judge.conf.example").read_text(encoding="utf-8")
    example_errors = check_config.validate_config(check_config.parse_config(example_text))
    assert any("POSTGRES_PASSWORD" in e for e in example_errors), example_errors
    assert any("REDIS_PASSWORD" in e for e in example_errors), example_errors
    assert any("AUTHN_TOKEN" in e for e in example_errors), example_errors

    # Valid synthetic config passes with matching env and HTTPS URL.
    parsed = check_config.parse_config(valid_config())
    env = {
        "JUDGE_DB_PASSWORD": "synthetic-db-password-0001",
        "JUDGE_REDIS_PASSWORD": "synthetic-redis-password-0002",
    }
    assert check_config.validate_config(parsed, env=env, judge_url="https://judge.internal") == []

    # Every unsafe flag must be rejected when flipped to true.
    for key in check_config.REQUIRED_FALSE:
        bad = dict(parsed)
        bad[key] = "true"
        errors = check_config.validate_config(bad)
        assert any(key in e for e in errors), f"Expected error for {key}=true, got {errors}"

    # Reused secrets and short secrets are rejected.
    reused = dict(parsed)
    reused["AUTHN_TOKEN"] = reused["POSTGRES_PASSWORD"]
    assert any("distinct" in e for e in check_config.validate_config(reused))

    short = dict(parsed)
    short["AUTHN_TOKEN"] = "too-short"
    assert any("AUTHN_TOKEN" in e for e in check_config.validate_config(short))

    # Mismatched env passwords are rejected.
    assert any(
        "JUDGE_DB_PASSWORD" in e
        for e in check_config.validate_config(parsed, env={**env, "JUDGE_DB_PASSWORD": "wrong"})
    )

    # Non-HTTPS or dirty Judge0 URLs are rejected.
    for bad_url in (
        "http://judge.internal",
        "https://",
        "https://user:pass@judge.internal",
        "https://judge.internal?x=1",
        "https://judge.internal#frag",
    ):
        assert check_config.validate_judge_url(bad_url), f"Expected rejection for {bad_url}"

    # The proxy example must fail until its placeholder is replaced with the worker address.
    proxy = (ROOT / "infra" / "judge" / "nginx.conf.example").read_text(encoding="utf-8")
    placeholder = "allow <worker-subnet-or-ip>;"
    assert proxy.count(placeholder) == 1
    assert check_config.validate_proxy(proxy)
    assert check_config.validate_proxy(proxy.replace(placeholder, "allow 192.168.7.4;")) == []
    for bad_rules in (
        "",
        "allow all;",
        "allow 0.0.0.0/0;",
        "allow 8.8.8.8;",
        "allow 192.168.7.4;\n    allow ::/0;",
    ):
        bad_proxy = proxy.replace(placeholder, bad_rules)
        assert check_config.validate_proxy(bad_proxy), f"Expected rejection for {bad_rules!r}"
    no_deny = proxy.replace(placeholder, "allow 192.168.7.4;").replace("    deny all;\n", "")
    assert any("deny all" in e for e in check_config.validate_proxy(no_deny))

    # CLI exit code check with temp file.
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "judge.conf"
        path.write_text(valid_config(), encoding="utf-8")
        assert check_config.main([str(path), "--judge-url", "https://judge.internal"]) == 0
        assert check_config.main([str(path), "--judge-url", "http://judge.internal"]) == 1
        example = str(ROOT / "infra" / "judge" / "nginx.conf.example")
        assert check_config.main([str(path), "--proxy-config", example]) == 1

    print("Judge0 config checker unit tests passed")


if __name__ == "__main__":
    main()
