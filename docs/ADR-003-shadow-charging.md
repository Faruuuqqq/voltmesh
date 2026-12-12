# ADR-003 — Persist policy and recalculate in shadow mode

POST /api/v1/sites/{id}/charging-policy saves enabled, strategy, peakW and EVSE preferences after tenant/role validation. GET returns policy and last proposed plan. The worker recomputes every ten seconds using online leased stations with active sessions and the configured site capacity. Site limits are not changed by saving a policy. A database row lock prevents competing scheduler replicas from publishing the same policy concurrently. The dashboard displays and controls the saved shadow policy. No OCPP command is queued from this path; the existing manual plan remains separate.

Before automatic application, introduce a reduction-first acknowledgement barrier, an explicit fail-safe for offline/stale EVSEs, versioned desired-state profiles, and realistic hardware/chaos tests. Shadow mode is not an electrical safety guarantee. Energy targets remain preview-only, because remaining energy must be updated from a durable target and trusted meter baseline.

GET /api/v1/billing-discrepancies returns at most 500 internally computed discrepancies within the caller's tenant/site scope; Admin/Finance/Operator/Manager only. The billing dashboard displays the review list. No automatic ledger adjustment or external settlement reconciliation is implemented.
