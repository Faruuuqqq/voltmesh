# Bounded station reads

GET /api/v1/stations?limit=100&after=STATION_ID returns at most 100 scoped stations, in ascending ID order. The cursor is the last ID of a preceding page; omit after for the first page. Stop when an empty page arrives. The limit must be 1–500. Existing calls without pagination retain the full array response. This is keyset pagination, not a snapshot: concurrent provisioning may change later pages. No authorization or session caching is introduced.

The console throttles full fleet/site refresh to at most once every five seconds from SSE signals and avoids canceling in-flight queries; fallback polling runs every ten seconds if SSE disconnects. Other live data remains refreshed on SSE signals. The dashboard still requests full inventory, so bounded reads are an opt-in API improvement, not a claim that the dashboard is fully paginated.

The comparison job measures legacy full read vs a 100-station page on a single 2,000-station stack. It changes the response workload, not an equivalent full inventory query. No improvement is claimed until measured; compare per-endpoint latency and note sequential test order and shared runner variance.

## Verified comparison

[Run 49009974911](https://github.com/Faruuuqqq/voltmesh/actions/runs/49009974911) passed on `5762a2e`. The first attempt timed out at fleet readiness; the retry reached all 2,000 stations and passed keyset inventory coverage. Two sequential 30-second mixed-route, 8-client runs on the same distributed stack with Kafka enabled:

| Metric | Full inventory | 100-station page |
| --- | ---: | ---: |
| Successful requests | 1213 | 2493 |
| Throughput (req/s) | 39.958 | 82.755 |
| Overall p95 (ms) | 456.065 | 229.423 |
| Station endpoint p95 (ms) | 618.393 | 129.718 |
| HTTP errors | 0 | 0 |

The station endpoint p95 was 79.0% lower for a smaller response, with 2.07x mixed-route throughput. This is not a speedup for an equivalent full inventory retrieval. The console still fetches full inventory; it benefits from refresh throttling rather than from server pagination. Raw log-derived [comparison JSON](../benchmarks/results/bounded-read-5762a2e.json).
