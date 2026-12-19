# Tenancy & Scope Rules (Phase 1: Single-Tenant)

## 1. Current Phase Decision: Single-Tenant

Flex Inventory **Phase 1** operates as a **Single-Tenant** system for digital printing material supplier inventory management.

* **Do NOT** add `organization_id`, `brand_id`, or `outlet_id` columns to Phase 1 tables unless explicitly instructed to begin multi-tenant or multi-branch expansion.
* **Do NOT** force multi-tenant claims (`organization_id`, `brand_id`, `outlet_id`) on Phase 1 handlers, usecases, or repositories.
* Company identity, tax defaults, and document numbering prefixes are managed via a single company/system settings entity when needed.

## 2. Future Expansion Readiness

All Phase 1 tables MUST use UUID primary keys and versioned SQL migrations (`golang-migrate`) so adding tenant or warehouse scope foreign keys in a later phase remains clean and non-destructive.
