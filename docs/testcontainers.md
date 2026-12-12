# Isolated dependency integration tests

The Testcontainers Python harness provisions disposable PostgreSQL and Redis with dynamic host ports, then runs the existing Go integration tests and race detector against those containers. Both containers are removed when the harness exits, including on test failure. This is not testcontainers-go; Python orchestrates the dependencies and Go remains the test language.

    python -m pip install -r tests/requirements-integration.txt
    python tests/testcontainers_integration.py

Requires Docker and the project's Go toolchain. A separate GitHub Actions job runs this harness. Kafka and TimescaleDB Testcontainers coverage are not included. The gRPC trace propagation test uses an in-memory OpenTelemetry span recorder to check that client and server share the originating trace ID; it does not verify an actual Jaeger deployment.
