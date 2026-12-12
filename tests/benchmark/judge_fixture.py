"""Loopback Judge0 protocol fixture. Only handles the three triangular test inputs."""

import asyncio
import base64
import os
import ssl
import uuid

from aiohttp import web
from fixture import SOURCES

LIMITS = {
    "cpu_time_limit": 4,
    "cpu_extra_time": 0,
    "wall_time_limit": 10,
    "memory_limit": 131072,
    "stack_limit": 8192,
    "max_processes_and_or_threads": 32,
    "max_file_size": 1,
    "enable_network": False,
}
outputs = {b"3": b"6", b"7": b"28", b"0": b"0"}
cases = {
    base64.b64encode(data).decode(): base64.b64encode(result).decode()
    for data, result in outputs.items()
}
jobs = {}


async def submit(request):
    if request.headers.get("X-Auth-Token") != os.environ["JUDGE0_TOKEN"]:
        raise web.HTTPUnauthorized()
    body = await request.json()
    language = {54: "cpp", 71: "python"}.get(body.get("language_id"))
    if (
        not language
        or body.get("stdin") not in cases
        or body.get("enable_network") is not False
        or body
        != {
            **LIMITS,
            "language_id": body["language_id"],
            "stdin": body.get("stdin"),
            "source_code": base64.b64encode(SOURCES[language].encode()).decode(),
        }
        or "Cookie" in request.headers
        or "Authorization" in request.headers
    ):
        raise web.HTTPBadRequest()
    token = uuid.uuid4().hex
    jobs[token] = cases[body["stdin"]]
    # Synthetic service times only. Never run the submitted source here.
    await asyncio.sleep(0.060 if body["language_id"] == 54 else 0.025)
    return web.json_response({"token": token}, status=201)


async def poll(request):
    if request.headers.get("X-Auth-Token") != os.environ["JUDGE0_TOKEN"]:
        raise web.HTTPUnauthorized()
    return web.json_response(
        {"status": {"id": 3}, "stdout": jobs[request.match_info["token"]]}
    )


if __name__ == "__main__":
    app = web.Application()
    app.router.add_post("/submissions", submit)
    app.router.add_get("/submissions/{token}", poll)
    tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    tls.load_cert_chain(os.environ["FIXTURE_CERT"], os.environ["FIXTURE_KEY"])
    web.run_app(app, host="127.0.0.1", port=49358, ssl_context=tls, access_log=None)
