# Security

Use GitHub private vulnerability reporting if available or contact the repository owner privately. Include the affected commit, service and a redacted minimal test. Do not post credentials or raw Docker logs.

This package is for trusted test processes. Docker access can grant host control. Avoid untrusted pull requests on privileged runners, public daemon sockets and production networks. Published ports may be visible outside the runner. Service traffic uses test-only cleartext connections. Firewall the host. Temporary credentials may be visible to Docker administrators. Never log URLs, DSNs, driver causes or container configuration.

Review images separately from Go dependencies. The official Testcontainers modules and Laravel Go use MIT. The MySQL driver uses MPL-2.0, the MongoDB driver Apache-2.0 and pq, go-redis and amqp091-go use permissive licenses with attribution conditions. Dependencies and container images retain their own licenses. No images or dependency source are vendored.
