---
name: acceptance-test
description: Start a local Netmaker with Docker Compose, run the acceptance and client tests against it, and clean up.
disable-model-invocation: true
---

Run the tests matching `$ARGUMENTS` (a test name or regex), or both packages if it is empty.

1. Check whether a server is already running: `docker ps --filter name=netmaker` and `curl -s http://localhost:8081/api/users/adm/hasadmin`. If one is, ask the user before using it, because the tests create and delete networks, keys, nodes and users on it. Never remove a server you didn't start.
2. Otherwise run `docker compose up -d`, then poll the `hasadmin` URL until it answers (give up after about 60 seconds and show `docker compose logs netmaker`).
3. Provider tests need a Terraform CLI. If `terraform` is not on PATH, tell the user; the SDK may try to download one.
4. Seed the `netmakertest` network, which some tests expect but don't create. This also creates the admin user:
   `go test ./helper/ -run '^TestClient_CreateNetwork$' -count=1`
   Skip this for a run of `TestClient_CreateNetwork` itself.
5. Run the tests, one package at a time:
   - Selected: `TF_ACC=1 go test ./helper/ ./internal/provider/ -run '<regex>' -v -p 1 -count=1 -timeout 120m`
   - All: run `./internal/provider/` first, then `./helper/`, because the helper tests delete `netmakertest`.
6. Interpret failures before blaming the current change:
   - `signal: segmentation fault` from Terraform on Apple Silicon comes from amd64 emulation, not the provider. Rerun the test or check it in CI.
   - In a full helper run, `TestClient_CreateNetwork` may fail because step 4 already created the network. Without step 4, the access key tests run before the network exists.
   - For anything else, offer to compare with a run on `main` against a fresh container.
7. If you started the server, run `docker compose down`. There is no volume, so this discards all test state. Do this even if the tests failed.
8. Report which tests passed, which failed with their errors, and which failures were expected.
