# Lifecycle

Start creates a one-node suite. StartSuite validates all service modes and names and builds dependency levels before contacting Docker. Nodes within a level share a concurrency bound. An error cancels siblings, waits for workers and closes acquired resources in reverse topological order, reversing declaration order within each level. A level barrier favors deterministic teardown over minimum latency.

A single test cleanup is registered before acquisition. Each worker owns one preallocated slot and records any partial container returned by its module. The library can only directly terminate handles actually returned by upstream. Keep the Testcontainers reaper enabled for interrupted processes.

Close uses sync.Once, strips caller cancellation and applies a fresh 30-second deadline per resource. A second call returns the original result, including failures. Startup and rollback errors are joined. Use errors.As with *testcontainers.Error and inspect Stage for Configuration, Docker, Pull, Startup, Readiness, Authentication or Cleanup. Driver and module diagnostics may be sensitive. Error strings omit causes, which remain accessible via errors.Unwrap or errors.Is. Pull and authentication classification uses recognizable upstream messages. Unrecognized failures retain their outer stage.

A suite belongs to its parent test. Share it only with subtests using separate namespaces. Never call Close from a subtest that shares its parent's fixture. Register cleanup with t.Cleanup because a parent's defer can run before parallel subtests. No registry, persistent container cache, host mounts or user-supplied cleanup endpoints exist.
