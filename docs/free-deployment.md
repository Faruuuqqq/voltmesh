# No-cost deployment options

For an isolated portfolio demo, Docker Compose on a laptop or an existing Linux machine is the most predictable option. Keep the published API and gateway bound to loopback. Use SSH port forwarding for private remote access; never expose the default demo login, simulator control, broker, database or metrics to the open internet.

## Existing Linux host / Oracle Cloud Always Free

As of December 2026, Oracle's Always Free A1 entitlement is 2 OCPUs and 12 GB memory (subject to regional availability, quota, idle reclamation and terms). Verify your account's allowance before provisioning anything: https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm . Native Arm Docker builds have not yet been verified; the portfolio release image targets amd64. Start with 20 stations and use the base Compose configuration. Do not use credit-based paid resources unintentionally.

```bash
git clone https://github.com/Faruuuqqq/voltmesh.git
cd voltmesh
bash scripts/private-demo.sh
```

For remote access from your laptop, use `ssh -L 8080:127.0.0.1:8080 user@host` and open http://localhost:8080. Keep firewall ports 8080/8081/5432/6379/9092 closed externally. SSH authentication and host security are prerequisites. Secrets and database volumes remain on the host; back up important state.

## Other options

- Render free web instances and Koyeb free instances are suitable only for reduced demos: constrained memory/CPU, sleep, and no suitable full persistent multi-service deployment. Render's free PostgreSQL expires after 30 days. See https://render.com/docs/free and https://www.koyeb.com/docs/reference/instances .
- GitHub Pages can host a static portfolio preview, not this Go backend. GitHub Actions standard runners are free for public repositories, suitable for testing and building, not an always-on hosting service.
- Cloudflare Quick Tunnels lack SSE support, so they are not a full-fidelity VoltMesh live console deployment. For a real public demo, use a protected named tunnel or TLS reverse proxy with access control and no public demo credentials.

No external deployment or cloud account was provisioned. The full distributed architecture needs a persistent host; free resources and conditions can change.
