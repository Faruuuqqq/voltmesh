<div align="center">

# VoltMesh

**Distributed EV charging infrastructure, built for virtual fleets.**

Go · React · OCPP 2.0.1 subset · PostgreSQL · Kafka · Redis · Kubernetes

[Latest release](https://github.com/Faruuuqqq/voltmesh/releases/latest) · [Quick start](#quick-start) · [Architecture](#architecture) · [Benchmarks](#engineering-evidence) · [Screenshots](docs/screenshots/console/README.md)

[![Verify](https://github.com/Faruuuqqq/voltmesh/actions/workflows/verify.yml/badge.svg?branch=main)](https://github.com/Faruuuqqq/voltmesh/actions/workflows/verify.yml) [![Kubernetes](https://github.com/Faruuuqqq/voltmesh/actions/workflows/kubernetes.yml/badge.svg?branch=main)](https://github.com/Faruuuqqq/voltmesh/actions/workflows/kubernetes.yml) [![Kafka security](https://github.com/Faruuuqqq/voltmesh/actions/workflows/kafka-security.yml/badge.svg?branch=main)](https://github.com/Faruuuqqq/voltmesh/actions/workflows/kafka-security.yml) [![Browser console](https://github.com/Faruuuqqq/voltmesh/actions/workflows/browser-console.yml/badge.svg?branch=main)](https://github.com/Faruuuqqq/voltmesh/actions/workflows/browser-console.yml)

</div>

VoltMesh is a virtual charging station management system (CSMS) that demonstrates how an EV charging network can remain observable, consistent and recoverable under distributed workloads. It connects a React operations console to independently deployable Go services, a simulated OCPP fleet and durable event processing.

> Portfolio engineering demonstration. No real payments, physical charger safety certification or production OCPP certification. Demo credentials are local-only.

![VoltMesh operations console — tested demo fixture](docs/screenshots/console/overview-desktop.png)

[Desktop and mobile screenshot gallery](docs/screenshots/console/README.md)

## Engineering evidence

| Scenario | Verified observation |
| --- | --- |
| 2,000 virtual stations, Kafka enabled | 2,000 minimum online; 556.42 projected events/s; API p95 372.49 ms |
| 1,000 stations, nominal 30-minute soak | 1,000 minimum sampled online; 271.22 projected events/s; post-soak API p95 324.74 ms |
| 500 stations, nominal 2-hour soak | 500 minimum sampled online; 135.11 projected events/s; post-soak API p95 75.79 ms |
| Kubernetes, 20 stations | Gateway replacement and command recovery; API scaled to 2 replicas |
| Kubernetes API microbenchmark | 13,214 successful reads, 880.57 req/s, p95 13.42 ms, 0 HTTP errors |
| Bounded station reads | 100-station page p95 129.72 ms vs 618.39 ms for full 2,000-station inventory; different response sizes |
| Certificate reissuance | Verified fresh mTLS handshake with reissued leaf in kind |

Sources: [short fleet matrix](https://github.com/Faruuuqqq/voltmesh/actions/runs/48960253278), [sustained fleet tests](https://github.com/Faruuuqqq/voltmesh/actions/runs/48962851900), [kind benchmark](https://github.com/Faruuuqqq/voltmesh/actions/runs/48960053647). Each scenario uses its own commit and conditions. Shared runners, sampled connectivity and closed-loop reads are not a production capacity guarantee. The 2,000-station test is short; the soak API measurements were collected after the fleet sampling window.

[Benchmark protocol](docs/benchmarking.md) · [Historical results and raw summaries](docs/benchmark-report.md) · [Bounded-read comparison](docs/read-optimization.md)

## Quick start

Requires Docker Engine or Docker Desktop with Compose v2.

```bash
git clone https://github.com/Faruuuqqq/voltmesh.git
cd voltmesh
docker compose up --build -d
```

Open **http://localhost:8080**, then select **Open demo workspace**. For a local deployment with randomized secrets, use `bash scripts/private-demo.sh` instead. Do not expose the default demonstration credentials publicly.

To run independent control API, gateway, scheduler, relay and projector processes:

```bash
docker compose -f compose.yaml -f compose.distributed.yaml up --build -d
```

To stop the standard stack without deleting persisted data: `docker compose down`.

[Detailed usage and demo workflows (Bahasa Indonesia)](docs/local-demo-guide.md) · [Private/free deployment](docs/free-deployment.md)

## Architecture

```mermaid
flowchart LR
    UI[React console] --> API[Control API]
    API --> Redis[Redis rate limiter]
    API --> DB[(PostgreSQL / TimescaleDB)]
    API -. gRPC wake .-> GW[OCPP gateways]
    SIM[Virtual fleet / SQLite] <-->|WebSocket| GW
    GW --> DB
    SCH[Scheduler] --> DB
    DB --> RELAY[Outbox relay]
    RELAY --> K[Kafka]
    K --> PROJ[Idempotent projector]
    PROJ --> DB
    API -. traces .-> J[Jaeger]
    GW -. traces .-> J
    RELAY -. traces .-> J
    PROJ -. traces .-> J
```

PostgreSQL is the authoritative store for leases, commands, sessions and transactional outbox rows. Redis coordinates API rate limits, gRPC accelerates command dispatch without replacing polling, Kafka delivers events at least once and projections deduplicate event IDs. Device reconnects use generation fencing; the simulator persists offline events in SQLite.

## Capabilities

| Domain | Implementation |
| --- | --- |
| Charging | Virtual OCPP WebSocket fleet, remote commands, telemetry, transactions, reservations |
| Distributed reliability | Service isolation, lease/fencing, durable outbox, idempotent consumers, reconnect and fault tests |
| Energy optimization | Fair, priority, deadline and energy-target planning; optional simulator-only reduction-first dispatch |
| Security | Argon2id, JWT, refresh rotation/revocation, role/tenant scope, TLS/mTLS and Kafka SCRAM |
| Data & observability | PostgreSQL, optional TimescaleDB, hourly rollups, Redis, Kafka, Jaeger, Prometheus and Grafana |
| Operator console | React/TypeScript, TanStack Query, Recharts, live SSE invalidation, station cards/table, dark theme, scenario lab |
| Deployment | Compose, Helm/kind, Terraform for existing Kubernetes clusters, OCI release with SBOM/provenance |

Automatic physical charging control and external payment settlement are not implemented. Default energy scheduling is shadow mode.

## Project structure

```text
cmd/                    Service entrypoints and simulator
internal/               Domain logic, storage, OCPP, security, messaging
database/               SQL migrations and queries
frontend/               React operations console
infrastructure/         Helm, Kubernetes and Terraform
observability/          Prometheus and Grafana
tests/                  Integration, fault and performance checks
benchmarks/results/     Versioned benchmark summaries
docs/                   Architecture, deployment and engineering evidence
```

## Verification and deployment

```bash
make verify
```

The public CI includes desktop/mobile browser verification, race tests, TypeScript build, Compose E2E, Testcontainers, TimescaleDB, Toxiproxy, TLS/SCRAM, Kubernetes and Terraform validation. See the exact workflow run for each result.

- [Architecture and OCPP scope](docs/architecture.md) · [API reference](docs/api.md)
- [Kubernetes lab](docs/kubernetes.md) · [Terraform](docs/cloud-deployment.md)
- [Kafka security](docs/kafka-security.md) · [Certificate lifecycle](docs/certificate-lifecycle.md)
- [Console UX and visual QA](docs/console-ux.md) · [Screenshot gallery](docs/screenshots/console/README.md)
- [Release checklist](docs/release-checklist.md) · [Benchmark report](docs/benchmark-report.md)

## Release

See [GitHub Releases](https://github.com/Faruuuqqq/voltmesh/releases) for published tags and OCI digests. [v0.8.0 release notes](docs/releases/v0.8.0.md) describe the console release candidate; publication is gated by exact-commit CI including Chromium.

[v0.7.0](https://github.com/Faruuuqqq/voltmesh/releases/tag/v0.7.0) points to merge commit `3397adc`. The amd64 OCI image was published to `ghcr.io/faruuuqqq/voltmesh:v0.7.0` by [release CI](https://github.com/Faruuuqqq/voltmesh/actions/runs/48962851836), with SBOM and provenance. Anonymous package pull has not been verified. The image alone is not the full stack.

VoltMesh was previously named ChargeGrid; historical module paths, metrics and local demo accounts remain compatible. No paid cloud resources are provisioned by the repository workflows.
