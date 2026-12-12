# ADR-001 — Separate service entrypoints and Kafka workers

Status: implemented on development branch; CI pending.

Keep the PostgreSQL lease and generation as authoritative fencing; avoid introducing two competing ownership stores. The existing /app/api binary retains PROCESS_ROLE support for the single-container demo. Distributed Compose uses /app/control-api, /app/gateway and /app/worker. Worker roles are scheduler (KAFKA_ROLE=off), relay (outbox producer), and projector (consumer + dead-letter producer). The relay is intentionally serialized by the existing transaction advisory lock. Consumer instances share cg-projection-v1; PostgreSQL deduplication is unchanged and delivery remains at least once. Independent processes permit restarts and scaling without restarting the API. Kafka is still a single broker in local Compose. Redis/gRPC, tracing, and fault injection remain outstanding.
