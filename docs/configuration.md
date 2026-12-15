# Configuration and isolation

Spec.Service must be one of the six constants. Timeout covers provider discovery, image pull, module startup and probes together. Zero selects two minutes. Some upstream waits have shorter internal limits. Probes retry with bounded backoff and eight-second attempt contexts. ReplicaSet is valid only for MongoDB. The driver connects directly to the mapped host with authSource=admin and replicaSet=rs0 for single-node transactions.

SuiteSpec.Services holds named Nodes with optional DependsOn names. Use lowercase DNS labels, unique within the suite. Parallelism defaults to two. Network creates a dedicated Docker bridge with node aliases. Call Suite.Get by name after startup. Unknown names return nil. Host clients always use mapped addresses.

URL returns a credential-bearing URI. DSN differs for MySQL, where database/sql needs the driver's tcp syntax. ClickHouse uses HTTP with the database query parameter. Each new container gets fresh credentials. PostgreSQL and MongoDB credentials have administrative powers inside their test container. Treat all data as disposable.

## Laravel Go

Use fresh laravel.Options with Config unset and a test-only config.NewEnv. NewTestOptions accepts at most one SQL fixture and one Redis fixture. It supplies DATABASE_URL or REDIS_URL and clears DB_CONNECTION, DB_WRITE_URL and DB_READ_HOSTS. An explicit Config bypasses environment construction. Never inherit production configuration or override these settings later. Select the matching database driver. A Redis URL alone does not switch the cache store.

RefreshDatabase is opt-in. In v0.3.0 it can create a numbered sibling database and needs create-database privileges. Use the disposable PostgreSQL owner for that workflow. The MySQL test user is scoped to its own database. Migrate it directly without RefreshDatabase. Workers and independent connections cannot observe uncommitted test writes. Use a new fixture per test in that case.

For custom integrations pass laraveltest.Env with a map such as `map[string]string{"ORDERS_AMQP_URL": broker.URL()}`. Read that application-defined name in your own driver configuration. The same pattern applies to MongoDB and ClickHouse. No third-party provider is implicitly registered.

Prefer per-test containers. For deliberate parent reuse, generate a fresh Namespace per child for Redis keys, RabbitMQ queues, Mongo databases or SQL tables. Close pools before deleting any owned namespace. Never truncate shared data. Parent teardown removes all residual fixture data.
