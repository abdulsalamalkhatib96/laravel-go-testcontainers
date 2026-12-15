# v1.0.0 · Authenticated test fixtures

The v1 API covers isolated fixtures for PostgreSQL, MySQL, Redis, MongoDB, RabbitMQ 4.4.1 and ClickHouse. Startup failure rolls back owned resources. The fixture URL and DSN contain credentials. Use only trusted disposable Docker hosts. Image patch versions may change. The nested ecosystem module is a test consumer and is not a runtime dependency.

Install with `go get github.com/abdulsalamalkhatib96/laravel-go-testcontainers@v1.0.0` using a patched Go 1.27.5 or newer compatible toolchain. If upgrading from a pseudo-version, review go.mod and rerun the application tests. The stable contract covers the documented core. The Laravel Go v0.3.0 integration remains experimental while upstream is pre-1.0. This is not an independent security certification.

MIT applies to repository code. Third-party dependencies retain their own licenses.
