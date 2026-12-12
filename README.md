# VoltMesh

**Distributed EV Charging Platform — Connect. Charge. Scale.**

VoltMesh is a virtual Charging Station Management System (CSMS) built with Go, React, PostgreSQL and Kafka. It demonstrates event-driven charger communication, concurrent reservations, offline recovery, idempotent simulated billing and smart power allocation using a subset of OCPP 2.0.1.

> **Repository status:** Initial documentation only. The V2 source archive has not yet been imported into this repository. The features below describe the existing V2 project archive, not runnable code in this repository yet.

## Highlights

- WebSocket gateway with virtual charger fleet and durable SQLite offline replay.
- Transactional inbox/outbox, duplicate and out-of-order event handling.
- Reservation concurrency control and simulated billing in IDR.
- Smart charging: max-min fairness, priority and deadline ordering, and manual peak cap.
- Experimental multi-gateway deployment with PostgreSQL ownership leases and fencing.
- React operations console, Prometheus and Grafana configuration.

## Technology stack

Go 1.24 · Chi · PostgreSQL · Apache Kafka · SQLite · React · TypeScript · Vite · WebSocket · Docker Compose · Prometheus · Grafana

## Architecture

```mermaid
flowchart LR
    UI[React Operations Console] --> API[Go API]
    SIM[Virtual Charger Simulator] --> LB[NGINX]
    LB --> GA[OCPP Gateway A]
    LB --> GB[OCPP Gateway B]
    API --> DB[(PostgreSQL)]
    GA --> DB
    GB --> DB
    DB --> W[Outbox Worker]
    W --> K[Apache Kafka]
```

V2 multi-gateway mode is experimental and has not passed full end-to-end integration testing.

## Quick start (after source import)

```bash
docker compose up --build -d
```

Open http://localhost:8080. Docker Engine or Docker Desktop with Compose v2 is required. For local simulation only; do not expose the demo configuration to the internet.

## Engineering evidence

The original V1 benchmark reports a short 1,000-connection run (approximately 99 seconds, Kafka relay disabled), not a sustained production throughput result. V2 smart-charging unit tests were run separately; full V2 build and integration verification remain outstanding.

## Roadmap

- [ ] Import complete V2 source and verify builds.
- [ ] Verify Docker Compose integration and multi-gateway failover.
- [ ] Extend distributed coordination, telemetry storage and dynamic smart charging.
- [ ] Harden authentication, TLS and observability.
- [ ] Validate sustained load with Kafka enabled.
- [ ] Prepare cloud deployment.

## Compatibility

VoltMesh was previously named ChargeGrid. Existing demo credentials, Go module paths, service identifiers, metric names and historical benchmark reports are retained for compatibility.

**Development project:** not certified for production chargers, physical device interoperability or real payments.
