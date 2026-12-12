# No-prize beta launch record

**Decision — hold.** No institutional approval reference, live deployment or real event results have been provided. Keep a copy of this record in the restricted operations workspace. Do not put names, email addresses, source code, secrets or private evidence in Git.

## Evidence required before opening

| Owner | Required record | Status |
| --- | --- | --- |
| Institutional IT and roster custodian | Approved identity method, sender, eligibility source and correction process | Pending |
| Privacy and integrity leads | Notice, retention, holds, incident contact, response windows and independent appeals | Pending |
| Contest lead | Published rules, accommodation process, named staff, coordinator training and student volunteer rehearsal | Pending |
| Content lead | Independent approvals for the opening week, Sunday draws, spare versions and conflicts | Pending |
| Platform and independent reviewer | Release commit, image digests, schema version, TLS, rate limits, access review, live judge isolation, 90-minute staging load and off-host restore | Pending |
| Authorised launch owner | Approval reference, decision time in IST, rollback owner, gateway opening time | Pending |

## Test report

The [load report](benchmark.md), [encrypted recovery drill](recovery.md) and [mock Sunday findings](mock-sunday.md) document local tests and their limitations. On 13 December 2026 IST a fresh local beta-mode run used PostgreSQL 17, restricted service grants, a production frontend build, headless Chromium via Brave, the Go API and worker, private local object storage and a TLS judge simulator. The driver used synthetic accounts with preverified sessions and moved the fixture clock. Each appeal ended in an independent overturn.

| Synthetic division | Language | Slots | Receipts | Accepted generations | Distinct solves | Ledger / eligible points | Mismatches |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Junior | Python | 4 | 1 | 2 | 1 | 100 / 100 | 0 |
| Senior | C++ | 4 | 1 | 2 | 1 | 100 / 100 | 0 |

Both closed events returned reconciled reports at revision 4 with zero queued jobs, internal judge errors or open cases. The coordinator downloaded both reports. Students received 403. Returning the fixture to its original window and cancelling it produced zero net points and an unreconciled cancelled state. The simulator never executed student code. The local run did not exercise live mail delivery or the deployment gateway.

To repeat, follow the [mock Sunday setup](mock-sunday.md). On a fresh migrated local database pre-create the three restricted login roles and apply the beta grant wrapper instead of the development grants. Start the API with `CLOSED_BETA=true`, a clearly synthetic `BETA_APPROVAL_REF` confined to the test environment, a loopback `SMTP_ADDRESS`, and local mail, mock runs and plaintext storage disabled. Use `MOCK_REQUIRE_BETA=true python tests/benchmark/mock_sunday.py`. Use a fresh target for each test.

## Live event sign-off

Complete one row per event from the [coordinator report](closed-beta.md#administrator-manual). Attach the saved JSON privately. Enter the revision, report timestamp, receipt count, solve count, ledger and eligible totals, outstanding exceptions, appeal expiry and final decision. Recheck after any change.

| Division | Event ID and date | Report and revision | Counts and points | Review and appeal outcome | Coordinator and sign-off time |
| --- | --- | --- | --- | --- | --- |
| Junior | Pending | Pending | Pending | Pending | Pending |
| Senior | Pending | Pending | Pending | Pending | Pending |

A successful event report checks arithmetic and known case states at one instant. Confirm complete participation records, appeal expiry and operational evidence separately. Keep the no-prize decision in effect.
