# VoltMesh benchmark evidence

## Kubernetes baseline — 12 December 2026

[CI run 48960053647](https://github.com/Faruuuqqq/voltmesh/actions/runs/48960053647), commit `49511f7`, 20 virtual stations, Kafka enabled, kind, 8 closed-loop HTTP clients, 15.006 s after gateway pod replacement and API scaling to 2 replicas. The port-forward may pin reads to one API pod. This is a short isolated CI observation, not a maximum-capacity or production claim.

| Metric | Observed |
| --- | ---: |
| Requests | 13214 |
| Successful | 13214 |
| Errors | 0 |
| Requests/s | 880.569 |
| p50 (ms) | 8.645 |
| p95 (ms) | 13.419 |
| p99 (ms) | 16.949 |

| Endpoint | Requests/s | p95 (ms) |
| --- | ---: | ---: |
| sites | 220.109 | 11.724 |
| stations | 220.176 | 15.421 |
| sessions | 220.242 | 12.697 |
| analytics | 220.042 | 11.259 |

The smoke test observed changed connection generations for 8 stations, recovered all 20 connections, and acknowledged a remote command on a recovered station. It scaled the API deployment to two replicas. HPA behavior was not load tested.

Raw JSON: [kind-49511f7.json](../benchmarks/results/kind-49511f7.json).

## Fleet matrix — 12 December 2026

All four jobs passed in [CI run 48960253278](https://github.com/Faruuuqqq/voltmesh/actions/runs/48960253278), commit `a54ed2f`. Each job used an independent 4-logical-CPU runner, two gateway services, Kafka relay and projector, 5-second meter interval, no synthetic history, short fleet sampling and a subsequent 30-second API benchmark (8 clients). Runner platforms differed. No controlled saturation, long soak or repeatability claim.

| Stations | Minimum online | Sample seconds | Transaction events/s | Projected events/s | Peak outbox pending | API requests/s | API p95 (ms) | HTTP errors |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 100 | 100 | 59.289 | 24.085 | 27.459 | 0 | 1106.833 | 13.38 | 0 |
| 500 | 500 | 57.361 | 114.538 | 134.673 | 192 | 165.538 | 107.898 | 0 |
| 1000 | 1000 | 49.368 | 248.562 | 314.475 | 86 | 68.477 | 301.019 | 0 |
| 2000 | 2000 | 57.922 | 483.063 | 556.421 | 249 | 49.054 | 372.494 | 0 |

All sampled station counts were maintained. Projection rate reached 556.421 events/s at 2,000 stations while p95 read latency rose to 372.494 ms. The event projection rate includes more than transaction events. The workload size of fleet reads grows with station count; CPU, database contention and response size are possible contributors, not measured causal conclusions. Next work: profile query plans and response sizes, introduce bounded pagination or incremental dashboard reads, and rerun a controlled sustained test. Raw container CPU/RAM, database statistics, lag samples and full fleet JSON are in the workflow artifacts; checked-in summary JSON below is reconstructed from runner log output, not the full sampled data.

- [100 station summary](../benchmarks/results/fleet-100-a54ed2f-summary.json)
- [500 station summary](../benchmarks/results/fleet-500-a54ed2f-summary.json)
- [1000 station summary](../benchmarks/results/fleet-1000-a54ed2f-summary.json)
- [2000 station summary](../benchmarks/results/fleet-2000-a54ed2f-summary.json)

Historical V1 results in [benchmarks/README.md](../benchmarks/README.md) use different software and test conditions, including disabled Kafka at 1,000 stations. They are not directly comparable.

## Sustained fleet tests — 12 December 2026

Both jobs passed on commit `b6971a5` in [run 48962851900](https://github.com/Faruuuqqq/voltmesh/actions/runs/48962851900). Distributed Compose with Kafka, 4 logical CPUs, meter interval 5s, no synthetic history. Nominal durations 30 minutes and two hours; the actual first-to-last sample spans are below. API benchmark ran afterward, not concurrently. Sampled minimum online does not prove uninterrupted connectivity between samples.

| Stations | Sample span (s) | Minimum online | Transaction events/s | Projected events/s | Peak outbox | API req/s | p95 ms | HTTP errors |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1000 | 1783.901 | 1000 | 236.914 | 271.219 | 246 | 67.947 | 324.743 | 0 |
| 500 | 7169.596 | 500 | 118.407 | 135.112 | 296 | 208.746 | 75.793 | 0 |

Log-derived summaries: [1,000 stations](../benchmarks/results/soak-1000-b6971a5-summary.json), [500 stations](../benchmarks/results/soak-500-b6971a5-summary.json). Raw sampled resource metrics remain in the workflow artifacts. No controlled production capacity guarantee.
