# API benchmark protocol

The Python standard-library harness exercises authenticated GET sites, stations, sessions and analytics. It warms each route, then drives a bounded closed-loop workload using independent threads. It records end-to-end HTTP latency for successful reads, p50/p95/p99, mean/max, overall and per-route throughput and error rate; failed requests are counted separately, not hidden. The measured window includes final in-flight requests. There is no coordinated-omission correction, no open-loop load guarantee and no connection pooling. Reported throughput is not maximum system capacity. Do not run against real infrastructure without permission.

```bash
python3 tests/benchmark.py --seconds 30 --concurrency 16 --output benchmark-results/local.json
```

The kind CI runs a short 8-thread benchmark after the fleet failover/scaling smoke, uploads JSON and fails when successful reads are absent or error rate exceeds 1%. The port-forward may pin the client to a single API pod; it does not prove balanced replica throughput. No latency SLO is imposed on shared runners. Compare only runs with identical machine, topology, station count, data history, duration and workload. A final portfolio benchmark should also include charger count, OCPP throughput, Kafka lag, reconnect latency, sustained load and resource usage. No benchmark numbers are claimed before a run completes.

## Fleet matrix

The Fleet performance benchmark workflow runs disposable distributed Compose stacks at 100, 500, 1000 and 2000 virtual stations with Kafka enabled. It measures 60-second sampled fleet behavior and then 30 seconds of authenticated API reads. The fleet JSON contains actual per-container docker stats CPU and memory, PostgreSQL database size, transaction and block counters, outbox backlog, projected and transaction events per second, and Kafka consumer-group lag (null if not available). No maximum capacity claim is made. Samples are sequential and not exactly simultaneous. The short CI workload is not a soak test; use the harness for longer independent runs on a sized host. Shared CI runners may fail at larger scales; report failures as such. Artifacts are preserved even when a test fails after writing them.
