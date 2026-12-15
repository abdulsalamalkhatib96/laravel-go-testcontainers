# laravel-go-testcontainers

Authenticated, per-test services backed by the official Testcontainers Go modules. The core works in regular Go tests. The experimental Laravel Go adapter passes connection URLs into laraveltest without changing process variables.

**Development snapshot.** No release tag yet. Use only with isolated, trusted Docker hosts. See [compatibility](COMPATIBILITY.md) for exact versions and limitations.

## First test

Install Go 1.27 and start Docker. In a clean directory run

```sh
go mod init example.com/fixture-demo
go get github.com/abdulsalamalkhatib96/laravel-go-testcontainers@main
```

Save this as postgres_test.go and run `go test -v -count=1 .`.

```go
package demo

import (
    "database/sql"
    "testing"

    tc "github.com/abdulsalamalkhatib96/laravel-go-testcontainers"
)

func TestDatabase(t *testing.T) {
    f := tc.Require(t.Context(), t, tc.Spec{Service: tc.Postgres})
    pool, err := sql.Open("postgres", f.DSN())
    if err != nil {
        t.Fatal(err)
    }
    t.Cleanup(func() { pool.Close() })
    if err := pool.PingContext(t.Context()); err != nil {
        t.Fatal(err)
    }
}
```

Start returns a fixture and an error. Require calls Fatal and belongs on the test goroutine. Register application and pool cleanup **after** acquiring the fixture. Go runs these callbacks in reverse order. Never log URL or DSN. Use RedactedURL.

## Laravel Go

Pass the result of `laravel.NewTestOptions(f)` as variadic options to `laraveltest.New`. Use the [order test](examples/laravel/orders_test.go) for a migration, API request and database assertion. See [configuration](docs/configuration.md) before using RefreshDatabase. A [multi-service example](examples/multi/suite_test.go) demonstrates dependency order, a private bridge and namespaced Redis keys.

## Repository checks

```sh
go test ./...
go test -race ./...
go vet ./...
go mod tidy -diff
INTEGRATION_REQUIRED=1 go test -tags integration -count=1 -p 1 ./...
```

The integration build tag selects live tests. Every selected test requires Docker unconditionally. The environment flag records CI intent and does not select tests by itself. No SQLite or simulated service fallback is used.

[Lifecycle and errors](docs/architecture.md) · [Troubleshooting](docs/troubleshooting.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

RabbitMQ fixtures now use 4.4.1 to exercise the queue driver's quorum delivery contract. Startup panics in provider workers cancel pending starts and trigger reverse-order cleanup of acquired fixtures. See [MIT license](LICENSE).

See the [14-repository Laravel Go integration suite](ecosystem/README.md) for the pinned application and live Docker contracts.
