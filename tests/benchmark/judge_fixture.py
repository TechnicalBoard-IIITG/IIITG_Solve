"""Loopback Judge0 protocol fixture. Only handles the three triangular test inputs."""

import asyncio
import base64
import os
import ssl
import uuid

from aiohttp import web

outputs = {b"3": b"6", b"7": b"28", b"0": b"0"}
jobs = {}


async def submit(request):
    if request.headers.get("X-Auth-Token") != os.environ["JUDGE0_TOKEN"]:
        raise web.HTTPUnauthorized()
    body = await request.json()
    if body["language_id"] not in (54, 71) or body["enable_network"]:
        raise web.HTTPBadRequest()
    result = outputs[base64.b64decode(body["stdin"])]
    token = uuid.uuid4().hex
    jobs[token] = base64.b64encode(result).decode()
    # Synthetic service times only. Never run the submitted source here.
    await asyncio.sleep(0.060 if body["language_id"] == 54 else 0.025)
    return web.json_response({"token": token}, status=201)


async def poll(request):
    if request.headers.get("X-Auth-Token") != os.environ["JUDGE0_TOKEN"]:
        raise web.HTTPUnauthorized()
    return web.json_response({"status": {"id": 3}, "stdout": jobs[request.match_info["token"]]})


if __name__ == "__main__":
    app = web.Application()
    app.router.add_post("/submissions", submit)
    app.router.add_get("/submissions/{token}", poll)
    tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    tls.load_cert_chain(os.environ["FIXTURE_CERT"], os.environ["FIXTURE_KEY"])
    web.run_app(app, host="127.0.0.1", port=49358, ssl_context=tls, access_log=None)
