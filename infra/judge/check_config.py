"""Preflight check for an isolated Judge0 staging configuration.

Validates a private judge.conf file without printing secret values.
Usage:
  python infra/judge/check_config.py /etc/iiitgsolve/judge.conf
  python infra/judge/check_config.py /etc/iiitgsolve/judge.conf --check-env --judge-url https://judge.internal
  python infra/judge/check_config.py /etc/iiitgsolve/judge.conf --proxy-config /etc/nginx/conf.d/judge.conf
"""
import argparse
import ipaddress
import os
from pathlib import Path
import re
import sys
from urllib.parse import urlsplit

SECRET_KEYS = ("POSTGRES_PASSWORD", "REDIS_PASSWORD", "AUTHN_TOKEN")
PLACEHOLDER_SECRETS = {"", "changeme", "change-me", "password", "example", "secret", "local-development-only"}
REQUIRED_FALSE = (
    "ENABLE_NETWORK",
    "ALLOW_ENABLE_NETWORK",
    "ENABLE_CALLBACKS",
    "ENABLE_ADDITIONAL_FILES",
    "ENABLE_COMPILER_OPTIONS",
    "ENABLE_COMMAND_LINE_ARGUMENTS",
    "ENABLE_WAIT_RESULT",
    "ENABLE_BATCHED_SUBMISSIONS",
)
MIN_LIMITS = {
    "MAX_CPU_TIME_LIMIT": 5,
    "MAX_WALL_TIME_LIMIT": 12,
    "MAX_MEMORY_LIMIT": 262144,
    "MAX_MAX_FILE_SIZE": 65,
    "MAX_MAX_PROCESSES_AND_OR_THREADS": 32,
}
REQUIRED_EXACT = {
    "POSTGRES_HOST": "db",
    "POSTGRES_DB": "judge0",
    "POSTGRES_USER": "judge0",
    "REDIS_HOST": "redis",
    "AUTHN_HEADER": "X-Auth-Token",
}


def parse_config(text: str) -> dict[str, str]:
    values: dict[str, str] = {}
    for lineno, raw in enumerate(text.splitlines(), start=1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if "=" not in line:
            raise ValueError(f"Line {lineno}: expected KEY=VALUE")
        key, val = line.split("=", 1)
        key = key.strip()
        val = val.strip()
        if not key:
            raise ValueError(f"Line {lineno}: empty key")
        values[key] = val
    return values


def validate_judge_url(url: str) -> list[str]:
    parts = urlsplit(url)
    errors: list[str] = []
    if parts.scheme != "https":
        errors.append("JUDGE0_URL must use https")
    if not parts.hostname:
        errors.append("JUDGE0_URL must include a hostname")
    if parts.username is not None or parts.password is not None:
        errors.append("JUDGE0_URL must not contain userinfo")
    if parts.query or parts.fragment:
        errors.append("JUDGE0_URL must not contain query parameters or a fragment")
    return errors


def validate_proxy(text: str) -> list[str]:
    """Check the server-level allow/deny list, one directive per line as in the example."""
    rules = re.findall(r"^\s*(allow|deny)\s+([^;]*?)\s*;", text, re.MULTILINE)
    errors: list[str] = []
    allowed = [target for action, target in rules if action == "allow"]
    if not allowed:
        errors.append("Proxy must allow the worker address")
    for target in allowed:
        try:
            network = ipaddress.ip_network(target, strict=False)
        except ValueError:
            errors.append(f"Proxy allow {target!r} must be the worker IP or subnet")
            continue
        if network.prefixlen == 0 or not network.is_private:
            errors.append(f"Proxy allow {target!r} must be a private worker IP or subnet")
    if not rules or rules[-1] != ("deny", "all"):
        errors.append("Proxy must end its allow list with 'deny all;'")
    return errors


def validate_config(
    values: dict[str, str],
    *,
    env: dict[str, str] | None = None,
    judge_url: str | None = None,
) -> list[str]:
    errors: list[str] = []
    for key, want in REQUIRED_EXACT.items():
        if values.get(key) != want:
            errors.append(f"{key} must be {want!r}")

    for key in SECRET_KEYS:
        val = values.get(key, "")
        if val.lower() in PLACEHOLDER_SECRETS:
            errors.append(f"{key} must be set to a private random value")
        elif len(val) < 16:
            errors.append(f"{key} must be at least 16 characters")

    if len({values.get(k, "") for k in SECRET_KEYS if values.get(k, "")}) != len(
        [k for k in SECRET_KEYS if values.get(k, "")]
    ):
        errors.append("POSTGRES_PASSWORD, REDIS_PASSWORD, and AUTHN_TOKEN must be distinct")

    for key in REQUIRED_FALSE:
        if values.get(key) != "false":
            errors.append(f"{key} must be 'false'")

    for key, minimum in MIN_LIMITS.items():
        raw = values.get(key, "")
        try:
            num = int(raw)
        except ValueError:
            errors.append(f"{key} must be an integer >= {minimum}")
            continue
        if num < minimum:
            errors.append(f"{key} must be >= {minimum}")

    if env is not None:
        if env.get("JUDGE_DB_PASSWORD", "") != values.get("POSTGRES_PASSWORD", ""):
            errors.append("JUDGE_DB_PASSWORD must match POSTGRES_PASSWORD")
        if env.get("JUDGE_REDIS_PASSWORD", "") != values.get("REDIS_PASSWORD", ""):
            errors.append("JUDGE_REDIS_PASSWORD must match REDIS_PASSWORD")

    if judge_url is not None:
        errors.extend(validate_judge_url(judge_url))

    return errors


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Validate an isolated Judge0 configuration file.")
    parser.add_argument("config", type=Path, help="Path to judge.conf")
    parser.add_argument(
        "--check-env",
        action="store_true",
        help="Verify JUDGE_DB_PASSWORD and JUDGE_REDIS_PASSWORD match judge.conf",
    )
    parser.add_argument(
        "--judge-url",
        help="Optional private HTTPS JUDGE0_URL to validate",
    )
    parser.add_argument(
        "--proxy-config",
        type=Path,
        help="Optional nginx proxy file whose allow list to validate",
    )
    args = parser.parse_args(argv)

    try:
        text = args.config.read_text(encoding="utf-8")
        values = parse_config(text)
        proxy = args.proxy_config.read_text(encoding="utf-8") if args.proxy_config else None
    except (OSError, ValueError) as exc:
        print(f"Judge config error: {exc}", file=sys.stderr)
        return 1

    errors = validate_config(
        values,
        env=dict(os.environ) if args.check_env else None,
        judge_url=args.judge_url,
    )
    if proxy is not None:
        errors.extend(validate_proxy(proxy))
    if errors:
        for err in errors:
            print(f"FAIL: {err}", file=sys.stderr)
        return 1

    print("Judge0 staging configuration checks passed")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
