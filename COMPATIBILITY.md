# Compatibility

Development target as of 2026-12-15. Go 1.27.0 minimum, 1.27.5 development toolchain. Testcontainers Go core and six official modules v0.45.0. Direct module versions are locked in go.mod and checksums in go.sum.

The official [framework source](https://github.com/laravel/go-framework/tree/v0.3.0) at dd3169b0f6b76af4b5de96b4a7ca2f7c3ba928a8 declares **go.laravel.com v0.3.0**. A separate application compiled and ran laraveltest.New with Env on Linux amd64 before adapter development. The adapter is experimental. Verify the [CI run](https://github.com/abdulsalamalkhatib96/laravel-go-testcontainers/actions) for live service results.

| Engine image | Published TCP port | Required probe |
| --- | --- | --- |
| postgres:16.14 | 5432 | SELECT 1 and current database |
| mysql:8.4.9 | 3306 | SELECT 1 and current database, utf8mb4 |
| redis:7.4.9 | 6379 | PING, SET, GETDEL |
| mongo:7.0.32 | 27017 | authenticated primary ping, optional rs0 |
| rabbitmq:4.4.1 | 5672 | AMQP confirm, delivery and ack |
| clickhouse/clickhouse-server:25.8.18.1 | 8123 | HTTP SELECT 1 and current database |

Ports are container-side. Host ports are assigned dynamically. Registry metadata lists Linux amd64 and arm64 for these tags. Runtime CI targets Linux amd64 only. macOS jobs cover Go tests and integration code compilation. Image tags may be republished. No digest or vulnerability guarantee is implied.

SQL Server is deferred pending runner and license validation. No external reuse, automatic shared-schema management, MongoDB failover testing, ClickHouse native protocol or production service management. There are no performance claims. Pin the resolved pseudo-version before adoption. Review this matrix, compare exported APIs, and rerun real application tests on every upgrade.

## Observed timings

The [initial workflow](https://github.com/abdulsalamalkhatib96/laravel-go-testcontainers/actions/runs/49523921642) on GitHub-hosted Ubuntu 24.04 with Go 1.27.5 and the race detector recorded these passing service test durations. Its separate Laravel example failed on JSON binding and was corrected in 5b21aef. These are Go package test times, including acquisition and teardown. Runner image cache state was uncontrolled. The replica test followed the standalone test on the same runner.

| Test | Seconds |
| --- | ---: |
| PostgreSQL | 12.349 |
| MySQL | 23.383 |
| Redis | 9.141 |
| MongoDB standalone | 21.754 |
| MongoDB replica transaction and unique index | 7.307 |
| RabbitMQ | 13.782 |
| ClickHouse | 21.111 |

This single observation cannot establish cold versus warm performance, memory use, reuse savings or flake rate. These remain unmeasured.

## Verification record

[Run 49524596287](https://github.com/abdulsalamalkhatib96/laravel-go-testcontainers/actions/runs/49524596287) at 5b21aef passed all six real-service jobs and the examples job on Linux, including the corrected Laravel PostgreSQL migration, POST request, row assertion and resource checks. A separate consumer resolved v0.0.0-20261215110022-5b21aef5662b and compiled the README test. No release tag is implied.

Local Linux checks passed with Go 1.27.5 using go mod verify, go mod tidy -diff, go vet -tags integration ./..., go test -race -count=25 ./..., go test -fuzz FuzzNetworkAlias -fuzztime 5s . and govulncheck -tags integration ./... (v1.11.0). Unit-only statement coverage was 39.2% for core and 60% for the adapter. Real-service checks ran on GitHub-hosted Docker, separately from those coverage figures. Local Docker was unavailable and a selected Redis integration test failed explicitly as designed.

The unit test matrix passed on Ubuntu 24.04 and macOS with Go 1.27.0 and 1.27.5. The vulnerability check runs on Linux with 1.27.5.
