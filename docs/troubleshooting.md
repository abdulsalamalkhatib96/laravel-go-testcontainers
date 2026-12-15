# Troubleshooting

1. Run docker info as the test user. Start Docker Desktop or Colima before running Go tests. On Colima check the Docker context and set DOCKER_HOST to the actual Unix socket if discovery selects the wrong provider.
2. For remote Docker use an authenticated, encrypted daemon connection and a private data network. TESTCONTAINERS_HOST_OVERRIDE selects a reachable mapped-port host. TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE selects the daemon-side socket for helper containers. These are different settings. Never point either at production.
3. A pull failure can indicate registry quotas, network filtering or an unsupported platform. Try docker pull with the exact tag in COMPATIBILITY.md. Increase Spec.Timeout on cold runners. Do not disable the reaper to mask socket issues.
4. Inspect the failing stage and context deadline before inspecting causes privately. Confirm that service ports are reachable from the test process. Never post raw driver errors, connection URLs or docker inspect output.
5. If migrations reach the wrong connection, stop the test. Check explicit Config, named connections, environment overrides and read replicas. For independent workers use committed data in a dedicated database.
6. After an interrupted run, inspect resources labeled org.testcontainers and confirm ownership by session before any manual removal. Never run global prune on a shared host.
