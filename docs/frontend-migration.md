# Incremental Tailwind / shadcn-style migration

Tailwind v3 with preflight disabled preserves the existing dashboard layout. Local source-owned shadcn-style Button and Card primitives use Radix Slot, CVA, clsx and tailwind-merge. The new primitives are consumed by the charging policy, toolbar and table pagination. Existing CSS remains authoritative for layouts and status badges. This is an incremental migration, not a full replacement of all legacy styles. No generated theme or external UI service is required.
