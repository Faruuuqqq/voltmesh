# ADR-004 — Best-effort gRPC command wake-ups

API writes commit to PostgreSQL before notifying both configured gateways via the internal Dispatch.Wake protobuf RPC. Wake requests are coalesced in bounded channels and use a 500ms network deadline; no request waits on a gateway. Gateway dispatch still claims and fences commands in PostgreSQL. The 300ms polling loop remains active, so a missed notification is not a lost command. The RPC carries no business payload and returns no device acknowledgement.

The local demo uses a dedicated shared bearer secret and plaintext transport on the private Compose network. Do not expose the RPC port publicly. Production requires mTLS, rotation and discovery rather than static gateway addresses.

Optional trace stack: docker compose -f compose.yaml -f compose.distributed.yaml -f compose.tracing.yaml up --build -d. Jaeger UI: http://localhost:16686. The OpenTelemetry SDK exports API write and gRPC client/server spans plus gateway wake dispatch, with W3C trace context propagated through the internal call. Coalesced or polling-only commands may not have linked traces; Kafka and device transaction tracing are not yet covered. Sampling is 100% for local development; reduce before load testing. No credentials or OCPP payloads are attached as span attributes.

The protobuf contract uses standard Empty messages and a handwritten grpc service descriptor (no generated custom message types). TestAuthenticatedWake checks authorization and actual network delivery. CI and optional Jaeger smoke verification are required.
