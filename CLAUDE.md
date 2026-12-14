# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Terraform provider for Netmaker, built on `terraform-plugin-sdk/v2` (not plugin-framework).

## Testing

- The only test that runs without a server is `go test ./internal/provider/ -run '^TestProvider$'`. It validates all schemas and registrations; run it with `make lint` after every change.
- `make lint` reports only issues added since `main`. Use it rather than a globally installed `golangci-lint`, which may be too old for the local Go version.
- `TF_ACC` does not gate anything: the `TestAcc*` tests use `resource.UnitTest`, and `helper/` tests make real HTTP calls. `go test ./...` and `make test` always hit a live Netmaker.
- The tests hardcode `http://localhost:8081` and the admin credentials; `NETMAKER_*` env vars don't redirect them. Start the server with `docker compose up -d`. The first client to connect creates the admin user.
- Tests share server state and fixture names across both packages. Use `-p 1 -count=1`, and don't add `t.Parallel()`.
- Some tests depend on objects that other tests create, so failures may predate your change. Compare with a run on `main` before blaming it.
- CI never starts a Netmaker server and doesn't run the `helper/` tests.

## Architecture

- `helper/` is both the HTTP client and the Terraform schema mapping (schema, schema-to-model, model-to-schema), one file per API entity. `node.go` also covers egress and ingress.
- `internal/provider/` holds thin CRUD functions that call `helper`, plus registration in `provider.go`.
- The `github.com/gravitl/netmaker` module is used only for its `models` structs.
- `Create<X>Schema()` is shared by the resource and the data source for networks and access keys. Changing it changes both.
- A new network field must be added in every mapping in `helper/network.go`: schema, `CreateNetworkFromSchemaData`, `SetNetworkSchemaData`, `FlattenNetworkData`, `mapFiels` and `mapFielsRevert`.
- Configuring the provider has a side effect: `NewClient` creates an admin with the supplied credentials if the server has none.

## Conventions

- Attribute names are lowercase and run together, mirroring the Netmaker JSON (`netid`, `addressrange`), not snake_case.
- Netmaker flags such as `islocal` are `"yes"`/`"no"` strings, not booleans.
- `docs/` is generated. Edit schema `Description`s or `examples/`, then run `go generate` (needs `terraform` on PATH).

## Versions

- Netmaker 0.9.0 is legacy and the project is moving to a newer release. Upgrade the module in `go.mod` and the server image in `docker-compose.yaml` together.
- Go 1.15 in `go.mod` and Terraform 0.12-0.14 in CI are outdated, not compatibility requirements.

## Setup

- `make install` defaults to `darwin_amd64`. On Apple Silicon use `make install OS_ARCH=darwin_arm64`.

## Workflow

- Work on a `feat/`, `fix/`, `docs/` or `chore/` branch and open a PR into `main`.
- Fix existing bugs in code you are already changing. Report bugs you notice elsewhere instead of fixing them.
