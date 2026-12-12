# Portfolio release candidate checklist

- [x] Verify prior application checkpoint (all six jobs, 6bd33c7).
- [x] Kubernetes runtime, pod replacement and API scaling (49511f7).
- [x] Record actual short API benchmark and raw JSON.
- [x] Terraform validate.
- [x] Implement Kafka TLS/SCRAM client and authenticated integration fixture.
- [x] Add cert-manager certificate templates and leaf reload.
- [x] Consolidate shared frontend primitives.
- [x] All Verify, Kubernetes, Terraform, frontend-lock and authenticated Kafka workflows passed on release source 2a01633; merge tree verified identical.
- [x] Verify all four fleet benchmark jobs passed and preserve log-derived summary JSON.
- [ ] Review full resource/lag sample artifacts and repeat on a controlled sustained-load host.
- [ ] Verify cert-manager lifecycle and managed broker against target deployment.
- [ ] Provision actual cloud dependencies only when account, region and budget are approved.
- [x] Merge PR #1, publish v0.7.0 and amd64 OCI image/SBOM (release run 48962851836).
- [x] Publish release notes with exact verified commit and limitations.
- [ ] Review 30-minute and 2-hour soak workflow 48962851900.
- [ ] Verify follow-up PR #2 bounded reads and certificate reissuance tests.

## Release notes candidate

VoltMesh adds split control/gateway/worker services, Redis/gRPC coordination, transactional Kafka processing, optional TimescaleDB, distributed tracing, security hardening, energy-aware planning, simulated charging acknowledgement barriers, auditable billing, shared frontend primitives, Helm/kind deployment and existing-cluster Terraform. The project remains a virtual CSMS engineering demonstration. Release v0.7.0 was published after the release gate passed. Follow-up changes are independently verified.