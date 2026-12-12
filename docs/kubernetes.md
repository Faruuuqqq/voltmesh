# Kubernetes deployment foundation

The Helm chart deploys control API, gateway, scheduler, Kafka relay/projector and optional simulator. PostgreSQL/TimescaleDB, Kafka and Redis must already exist; the pre-install/pre-upgrade bootstrap Job serializes migrations per Helm release before rolling workloads. Do not run concurrent release upgrades against the same database. Schema migrations must remain backwards compatible with running pods. By default no synthetic data is seeded, no simulator, public ingress or physical automatic dispatch is enabled. Provision an existing Kubernetes Secret with DATABASE_URL, JWT_SECRET, SIM_KEY and DISPATCH_RPC_SECRET (plus DEVICE_SECRET and DEMO_PASSWORD when seeding/simulating). All secrets must be at least 16 characters where required. Use your own database credentials. No public deployment is performed by this chart alone.

Gateway replicas use Kubernetes Service load balancing; gRPC wakes reach a single backend rather than broadcasting. Durable polling remains authoritative. HPA requires Metrics Server, and CPU is only a starting scaling signal (long-lived WebSocket connections are not redistributed automatically). The optional mTLS secrets contain ca.crt/tls.crt/tls.key, with gateway DNS SAN matching RELEASE-gateway. Ingress TLS requires a preexisting certificate and ingress controller. The application currently needs trusted TLS termination handling for secure browser cookies; do not publicly expose this chart without completing that configuration and a threat review. NetworkPolicy is partial internal ingress protection, not full network isolation. External dependencies are not provisioned by Helm. Simulator storage defaults to ephemeral; optionally reference an existing PVC. Bootstrap demo seeding must be explicitly enabled for isolated demos; no real data is generated or cloud charges incurred by these changes.

## Local kind lab

```bash
kind create cluster --name voltmesh
docker build -t voltmesh:dev .
kind load docker-image voltmesh:dev --name voltmesh
bash scripts/k8s-demo.sh
kubectl -n voltmesh-demo port-forward svc/voltmesh-api 8080:8080
```

The script refuses non-kind contexts and creates random secrets. Demo password is the existing documented local demo password unless overridden. PostgreSQL/Kafka/Redis deployments are disposable and have no PVCs; never store valuable data here. Use a separate terminal for `python3 tests/kubernetes_smoke.py`. Delete the isolated cluster with `kind delete cluster --name voltmesh` when finished. The CI smoke test checks readiness, fleet connectivity, a gateway pod replacement and scaling API to two replicas. It is not a full cloud or HPA load test.
## Initial non-demo administrator

For a fresh non-demo installation, provision a separate Secret containing BOOTSTRAP_ADMIN_EMAIL, BOOTSTRAP_ADMIN_PASSWORD, BOOTSTRAP_ORG_ID and BOOTSTRAP_ORG_NAME and set bootstrapAdminSecret to its name. The bootstrap hook creates the first tenant/admin without synthetic data; it never overwrites existing credentials or adds a new admin when users already exist. Remove the bootstrap secret reference after successful initialization. Workloads receive only their role-specific runtime secret keys. Database URL remains shared because all backend roles access the durable queue and projections; finer database role isolation remains future work.