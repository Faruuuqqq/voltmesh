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

## Fleet matrix

The new [fleet benchmark workflow](../.github/workflows/fleet-benchmark.yml) measures 100, 500, 1,000 and 2,000 virtual stations with Kafka enabled. Its first run is [48960253278](https://github.com/Faruuuqqq/voltmesh/actions/runs/48960253278). Do not interpret the configured station counts as proven capacity. Results are published as CI artifacts; the final report must distinguish completed runs from failed or incomplete runs.

Historical V1 results in [benchmarks/README.md](../benchmarks/README.md) use different software and test conditions, including disabled Kafka at 1,000 stations. They are not directly comparable.