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
- [x] Both nominal 30-minute and two-hour soak jobs passed (48962851900); log-derived metrics checked, full sample artifacts remain available.
- [x] Certificate reissuance in kind passed (48963076517).
- [x] Bounded read benchmark retry passed (49009974911); console browser checks passed (49010292960); PR #2 merged.
- [x] PR #3 expanded browser checks passed (49011380324); merged at 29af483; main gallery publication passed (49017663772).
- [x] PR #4 browser and application checks passed (49017799537, 49017799631); merged at ae4e6e5.
- [x] Actual eleven screenshot views reviewed; visual corrections submitted for final verification.
- [ ] Final visual QA CI and screenshot gallery from updated source.
- [ ] Publish v0.8.0 through exact-commit release gate with browser verification.

## Release notes candidate

VoltMesh adds split control/gateway/worker services, Redis/gRPC coordination, transactional Kafka processing, optional TimescaleDB, distributed tracing, security hardening, energy-aware planning, simulated charging acknowledgement barriers, auditable billing, shared frontend primitives, Helm/kind deployment and existing-cluster Terraform. The project remains a virtual CSMS engineering demonstration. Release v0.7.0 was published after the release gate passed. Follow-up changes are independently verified.