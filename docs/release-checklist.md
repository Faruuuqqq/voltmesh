# Portfolio release candidate checklist

- [x] Verify prior application checkpoint (all six jobs, 6bd33c7).
- [x] Kubernetes runtime, pod replacement and API scaling (49511f7).
- [x] Record actual short API benchmark and raw JSON.
- [x] Terraform validate.
- [x] Implement Kafka TLS/SCRAM client and authenticated integration fixture.
- [x] Add cert-manager certificate templates and leaf reload.
- [x] Consolidate shared frontend primitives.
- [ ] Full latest-commit CI, including browser and authenticated Kafka integration.
- [x] Verify all four fleet benchmark jobs passed and preserve log-derived summary JSON.
- [ ] Review full resource/lag sample artifacts and repeat on a controlled sustained-load host.
- [ ] Verify cert-manager lifecycle and managed broker against target deployment.
- [ ] Provision actual cloud dependencies only when account, region and budget are approved.
- [ ] Merge tested changes; create version tag and publish OCI image/SBOM.
- [ ] Publish release notes with exact verified commit and limitations.

## Release notes candidate

VoltMesh adds split control/gateway/worker services, Redis/gRPC coordination, transactional Kafka processing, optional TimescaleDB, distributed tracing, security hardening, energy-aware planning, simulated charging acknowledgement barriers, auditable billing, shared frontend primitives, Helm/kind deployment and existing-cluster Terraform. The project remains a virtual CSMS engineering demonstration. Do not create a public version tag while required verification is red or pending.