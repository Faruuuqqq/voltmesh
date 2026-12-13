# Console UX — operations-first refresh

The console retains the existing OCPP, reservations, billing, smart charging and administration workflows. The refresh introduces a teal/slate visual system, a workspace identity in navigation, contextual page descriptions, sticky top controls, accessible navigation state and a connection/freshness strip. The overview adds a per-site power utilization panel using measured draw and configured capacity; values over capacity remain visible instead of being clamped numerically. Loading uses skeletons, failed network reads offer a retry action, and an empty non-demo tenant is explicitly guided toward site provisioning. The layout adapts to mobile and respects reduced-motion preferences.

The browser CI captures actual login, overview desktop, station explorer and overview mobile screenshots; it checks the demo login, site capacity, navigation, search dialog, Escape dismissal and horizontal overflow. Screenshot artifacts are not design mockups. Browser CI is required before claiming the new UI was tested. The dashboard still consumes full inventory; bounded API pagination is an opt-in integration contract, not a paginated dashboard.


## Workspace refinement

Inventory now offers sortable/filterable table and card views, station details summarize EVSEs, reported sessions and connection status, smart charging separates manual previews from persistent shadow policies, billing shows original amounts separately from the reconciliation ledger, and the simulator uses scenario cards, target confirmation and session-local history. Optional dark theme persists in browser storage. Browser coverage expands to each redesigned page, card navigation, theme persistence and mobile viewport. The successful main browser workflow publishes verified fixture screenshots to the [gallery](screenshots/console/README.md), with source commit and run recorded.

## Visual QA before v0.8.0

Reviewed actual overview desktop/mobile, dark theme, card inventory, smart charging, billing and simulation lab screenshots from run 49017663772. The mobile capture showed the closing sidebar overlapping content, and desktop exposed an unnecessary drawer toggle. Corrected closed-drawer visibility and desktop breakpoint, made custom select icons visible in dark theme, compressed empty-table spacing, added context-specific empty states, hid correction input when there is no discrepancy, and aligned energy-target inputs. Browser capture uses reduced motion and asserts the drawer is hidden at mobile width and the menu is hidden on desktop. No production data used.
