# Bounded station reads

GET /api/v1/stations?limit=100&after=STATION_ID returns at most 100 scoped stations, in ascending ID order. The cursor is the last ID of a preceding page; omit after for the first page. Stop when an empty page arrives. The limit must be 1–500. Existing calls without pagination retain the full array response. This is keyset pagination, not a snapshot: concurrent provisioning may change later pages. No authorization or session caching is introduced.

The console throttles full fleet/site refresh to at most once every five seconds from SSE signals and avoids canceling in-flight queries; fallback polling runs every ten seconds if SSE disconnects. Other live data remains refreshed on SSE signals. The dashboard still requests full inventory, so bounded reads are an opt-in API improvement, not a claim that the dashboard is fully paginated.

The comparison job measures legacy full read vs a 100-station page on a single 2,000-station stack. It changes the response workload, not an equivalent full inventory query. No improvement is claimed until measured; compare per-endpoint latency and note sequential test order and shared runner variance.