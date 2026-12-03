# Ranked judging on staging

Provision a separate Linux VM for the judge. Judge0 uses privileged containers for its sandbox. The VM must have no application database, object store or cloud credentials. Deny outbound connections at the host/network firewall, including instance metadata and application networks. Allow ingress only from the application worker through a private TLS reverse proxy to loopback port 2358. The proxy and its certificate are supplied by the staging operator.

Use the dedicated manifest in [infra/judge](../infra/judge/compose.yaml) on that VM. Copy [judge.conf.example](../infra/judge/judge.conf.example) outside the checkout, set private random values for the three blank passwords/token, and restrict read access to the deployment and container service accounts. Export its absolute path as `JUDGE_CONFIG` and export matching `JUDGE_DB_PASSWORD` and `JUDGE_REDIS_PASSWORD`. Review the release and current security advisories before provisioning. Run `docker compose -f infra/judge/compose.yaml up -d` on the isolated host.

Confirm the worker can reach the authenticated private endpoint and that other hosts cannot. Verify the firewall from the execution network using an operator-controlled canary, with compiler and runtime traffic denied. Keep the test record with the deployment. [Judge0 release and host prerequisites](https://github.com/judge0/judge0/releases/tag/v1.13.1) · [Judge0 API](https://ce.judge0.com/).

## Worker and acceptance checks

Configure the application-side worker with a dedicated database login, read-only access to the approved package objects, `JUDGE0_URL` (private HTTPS) and `JUDGE0_TOKEN`. Install the private CA in the worker?s trust store if needed. Keep application credentials on the application side. The default development stack holds submissions in the queue with the endpoint unset.

Each case gets the pinned CPU, memory and output limits, a wall deadline and a process cap. The worker reads stdout privately, normalizes CRLF and one trailing newline, and records a short verdict. A runtime failure at the reported memory ceiling maps to MLE. Judge0 can report other memory failures as generic runtime errors. Each successful case checkpoints its index. Poll retries reuse the saved remote token. If creation succeeds but the token is lost before persistence, a bounded retry can repeat that case remotely. An expired lease cannot finalize the submission. Three failed attempts per case terminate with IE.

On a disposable development database, run `python tests/problem_bank.py` to create the pinned package and ranked receipt. Then run the following from the repository root.

```sh
docker compose -f compose.yaml -f tests/judge.compose.yaml build judge-check
docker compose -f compose.yaml -f tests/judge.compose.yaml run --rm judge-check
```

The check exercises the real queue and object store against a TLS Judge0 protocol fixture. On staging, confirm compiled C++ and Python language IDs 54 and 71 with the authenticated languages endpoint. From the worker network, run `TEST_LIVE_JUDGE=true go test -count=1 -run TestLiveJudge -v ./internal/judge` from `backend/` with the staging URL, token and trusted CA configured. This sends synthetic programs and checks two accepted outputs and a timeout. Finally submit each language through a rostered staging account on an open daily event and refresh its receipt. Record the receipts, firewall results and deployment version before enabling ranked judging for students.
