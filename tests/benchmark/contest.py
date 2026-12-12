"""Exercise the actual API and queue on a new, isolated contest fixture."""

import argparse
import asyncio
import hashlib
import json
import math
import os
import sys
import time
import uuid
from collections import Counter, defaultdict

import aiohttp
import psutil
import psycopg
from fixture import seed

SOURCES = {
    "python": "n = int(input())\nprint(n * (n + 1) // 2)\n",
    "cpp": "#include <iostream>\nint main(){int n;std::cin>>n;std::cout<<n*(n+1)/2;}\n",
}


def stats(values):
    if not values:
        return {"count": 0}
    ordered = sorted(values)
    return {
        "count": len(values),
        **{f"p{p}_ms": round(ordered[math.ceil(p * len(values) / 100) - 1], 2) for p in (50, 95, 99, 100)},
    }


class Contest:
    def __init__(self, http, args):
        self.http = http
        self.args = args
        self.timings = defaultdict(list)
        self.errors = Counter()
        self.cpu = []
        self.ram = []

    async def student(self, index, token, start):
        headers = {"Cookie": "iiitgsolve_session=" + token}
        language = "python" if index % 5 < 3 else "cpp"
        source = SOURCES[language]
        session = str(uuid.uuid4())
        seq = 0

        async def request(label, path, body=None, key=None):
            begin = time.monotonic()
            try:
                async with self.http.request(
                    "GET" if body is None else "POST",
                    "/api/v1/" + path,
                    json=body,
                    headers={**headers, **({"Idempotency-Key": key} if key else {})},
                    allow_redirects=False,
                ) as response:
                    if response.status != (202 if key else 200):
                        self.errors[f"{label} HTTP {response.status}"] += 1
                        await response.read()
                        return None
                    return await response.json()
            except (aiohttp.ClientError, TimeoutError, ValueError) as exc:
                self.errors[f"{label} {type(exc).__name__}"] += 1
                return None
            finally:
                self.timings[label].append(1000 * (time.monotonic() - begin))

        # Stagger sign-in and contest entry, then hold everyone at the start barrier.
        await asyncio.sleep(index / 50)
        me = await request("me", "me")
        if not me:
            return
        headers["X-CSRF-Token"] = me["csrf"]
        listing = await request("contests", "contests")
        if not listing:
            return
        contest = listing["contests"][0]
        if not await request(
            "register",
            f"contests/{contest['id']}/register",
            {"accepted": True, "policy_id": contest["policy_id"]},
        ):
            return
        listing = await request("contests", "contests")
        if not listing:
            return
        target = listing["contests"][0]["problems"][(index // 2) % 4]["id"]
        if not await request("problem", f"events/{target}/problem"):
            return
        if not await request(
            "session",
            "replay/sessions",
            {"id": session, "event_id": target, "notice_version": 1, "accepted": True},
        ):
            return
        self.ready += 1
        await start.wait()
        for tick in range(self.args.minutes * 12):
            # A synchronized standings refresh at entry, then spread the polls across five seconds.
            offset = 0 if tick == 0 else (index * 137 % self.args.users) * 4 / self.args.users
            await asyncio.sleep(max(0, self.started + tick * 5 + offset - time.monotonic()))
            board = "contests" if tick % 2 == 0 else "standings"
            await request(board, board)
            submit = (
                tick % 3 == 0 and (index - (tick // 3) * self.args.burst) % self.args.users < self.args.burst
            )
            if tick % 2 and not submit:
                continue
            key = str(uuid.uuid4())
            events = [
                {"kind": "snapshot", "model": language, "source": source.rstrip()},
                {
                    "kind": "edit",
                    "model": language,
                    "changes": [{"offset": len(source.rstrip()), "delete_length": 0, "text": "\n"}],
                },
            ]
            if submit:
                events.append({"kind": "submit", "model": language, "attempt": key})
            for i, event in enumerate(events, 1):
                event.update(seq=seq + i, elapsed_ms=tick * 5000 + i)
            ack = await request(
                "batch", f"replay/{session}/batches", {"first_seq": seq + 1, "events": events}
            )
            seq += len(events)
            if not ack or ack["last_seq"] != seq:
                self.errors["missing acknowledgement"] += 1
                continue
            if submit:
                receipt = await request(
                    "submit",
                    "submissions",
                    {
                        "event_id": target,
                        "language": language,
                        "source": source,
                        "replay": {
                            "session_id": session,
                            "last_ack": seq,
                            "source_sha256": hashlib.sha256(source.encode()).hexdigest(),
                        },
                    },
                    key,
                )
                if receipt:
                    await request("receipt", "submissions/" + receipt["id"])

    async def sample(self):
        psutil.cpu_percent()
        while True:
            await asyncio.sleep(1)
            self.cpu.append(psutil.cpu_percent())
            self.ram.append(psutil.virtual_memory().used / 2**30)

    async def run(self, tokens):
        barrier = asyncio.Event()
        self.ready = 0
        students = [asyncio.create_task(self.student(i, token, barrier)) for i, token in enumerate(tokens)]
        monitor = asyncio.create_task(self.sample())
        while self.ready + sum(task.done() for task in students) < len(tokens):
            await asyncio.sleep(0.1)
        print(f"Active participants: {self.ready}/{len(tokens)}", file=sys.stderr, flush=True)
        self.started = time.monotonic()
        barrier.set()
        await asyncio.gather(*students)
        if self.ready:
            await asyncio.sleep(max(0, self.started + self.args.minutes * 60 - time.monotonic()))
        monitor.cancel()
        await asyncio.gather(monitor, return_exceptions=True)


async def main(args):
    with psycopg.connect(autocommit=True) as db:
        tokens = seed(db, args.users, args.minutes)
        timeout = aiohttp.ClientTimeout(total=20)
        async with aiohttp.ClientSession(
            os.environ["BENCH_API"], timeout=timeout, connector=aiohttp.TCPConnector(limit=args.users)
        ) as http:
            run = Contest(http, args)
            await run.run(tokens)
        elapsed = time.monotonic() - run.started
        deadline = time.monotonic() + 120
        while (
            db.execute("SELECT EXISTS(SELECT FROM submission_outbox)").fetchone()[0]
            and time.monotonic() < deadline
        ):
            await asyncio.sleep(1)
        waits = [ms for (ms,) in db.execute("SELECT wait_ms FROM judge_queue_wait")]
        totals = db.execute("""SELECT count(*),count(*) FILTER (WHERE state='AC'),
            count(*) FILTER (WHERE language='python'),count(*) FILTER (WHERE r.status='match'),
            (SELECT count(*) FROM contest_awards),(SELECT count(*) FROM submission_outbox)
            FROM submissions s LEFT JOIN replay_checks r ON r.submission_id=s.id""").fetchone()
        expected = args.minutes * 4 * args.burst
        api = stats([ms for samples in run.timings.values() for ms in samples])
        queue = stats(waits)
        passed = (
            run.ready == args.users
            and not run.errors
            and elapsed <= args.minutes * 60 + 2
            and totals == (expected, expected, expected * 3 // 5, expected, min(expected, args.users), 0)
            and len(waits) == expected
            and queue["p95_ms"] < 30000
            and api["p95_ms"] < 300
        )
        report = {
            "active": run.ready,
            "minutes": args.minutes,
            "burst": args.burst,
            "seconds": round(elapsed, 2),
            "errors": dict(run.errors),
            "api": api,
            "routes": {name: stats(v) for name, v in run.timings.items()},
            "queue": queue,
            "outcomes": dict(zip(["receipts", "AC", "python", "matched", "awards", "pending"], totals)),
            "host_cpu_mean_pct": round(sum(run.cpu) / max(1, len(run.cpu)), 1),
            "host_cpu_peak_pct": max(run.cpu, default=0),
            "host_ram_peak_gib": round(max(run.ram, default=0), 2),
            "passed": passed,
        }
        print(json.dumps(report, indent=2))
        if not passed:
            raise SystemExit(1)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--minutes", type=int, default=1, choices=range(1, 91), metavar="1-90")
    parser.add_argument("--smoke", action="store_true", help="20 students and four bursts of five")
    args = parser.parse_args()
    args.users, args.burst = (20, 5) if args.smoke else (500, 25)
    asyncio.run(main(args))
