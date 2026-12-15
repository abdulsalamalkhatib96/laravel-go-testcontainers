# Changelog

## v1.0.0

The v1 API covers isolated fixtures for PostgreSQL, MySQL, Redis, MongoDB, RabbitMQ 4.4.1 and ClickHouse. Startup failure rolls back owned resources. The fixture URL and DSN contain credentials. Use only trusted disposable Docker hosts. Image patch versions may change. The nested ecosystem module is a test consumer and is not a runtime dependency.

- Introduced six service fixtures, protocol probes, typed errors, bounded startup, automatic rollback and dependency-aware suites.
- Added optional single-node MongoDB replica mode and an isolated bridge network.
- Added the experimental Laravel Go v0.3.0 environment adapter, a migration and HTTP example, and Linux integration jobs.
- SQL Server and automated logical isolation for arbitrary shared schemas are deferred.
