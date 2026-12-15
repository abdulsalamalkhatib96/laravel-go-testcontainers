# Laravel Go integration suite

This consumer combines 14 repositories in a single Go dependency graph, pinned in go.mod and go.sum. Only Testcontainers comes from the parent checkout. All sibling packages are downloaded as public Go modules. The nested module keeps the production and test dependency graphs separate.

## Request contract

With Go 1.27.5 or a compatible patched toolchain, run from this directory.

```sh
go mod verify
go mod tidy -diff
go vet -tags integration ./...
go test -race -count=3 ./...
```

The application rejects an unauthenticated request. An Ed25519 access token authenticates an Arabic request. The route resolves Laravel services, reads memory-backed settings, runs native validation, filters a real in-memory SQLite table by tenant and deletion state, calls a scripted AI provider and records OpenTelemetry request and SQLite query metrics. A separate loopback collector checks successful mutual TLS and rejection without a client identity. The gRPC, model states, MongoDB, ClickHouse and SQL Server adapters are registered without opening external connections in this test. It does not contact paid AI providers.

## Docker contracts

Use a disposable, trusted Docker host. This test downloads database images, starts authenticated containers and removes them using Go test cleanup.

```sh
go test -race -tags integration -count=1 -timeout=15m -v -run '^TestServiceContracts$' .
```

The suite passes generated fixture URLs directly into the public drivers. It checks RabbitMQ publish, reservation and acknowledgement, ClickHouse database identity, and a MongoDB write/read. Platform-specific and failure-injection tests remain in the individual repositories. Re-pin the root and adapter modules together after upgrades. Verify both test commands before using a new dependency graph.

The main branch now combines tagged core modules with specific development
revisions for unreleased fixes. The parent Testcontainers module remains a
local replacement so each change tests its own fixture code.

The RabbitMQ contract also starts PostgreSQL 16. It simulates an interruption
after confirmed publication, reconstructs the settings audit repository,
discovers the outstanding target and republishes the same event ID. It checks
two deliveries against one durable, unique PostgreSQL receipt. Applications
must commit their business changes and deduplication record atomically before
acknowledging a message. The driver does not guarantee exactly-once delivery.

The MongoDB contract compares a typed, tenant-scoped, soft-deleting repository
with the validation adapter on the same collection. It checks a visible row,
a different tenant, a deleted row and a missing ID.
