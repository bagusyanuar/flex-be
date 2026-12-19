---
name: api-docs-generator
description: >-
  Generate and maintain modular OpenAPI 3.0 YAML specifications and embedded Swagger UI
  for Fiber v3 REST APIs. Use when documenting new modules, updating endpoints/DTOs,
  or configuring interactive API docs.
---

# API Documentation Generator (Modular OpenAPI + Embedded Swagger UI)

This skill guides maintaining modular OpenAPI 3.0 YAML specifications under `docs/openapi/` and serving an interactive Swagger UI via Go `embed.FS` in Fiber v3 — keeping Go handlers clean and dependency-free.

---

## 1. Directory Structure

```text
docs/openapi/
├── embed.go             # //go:embed index.html common.yaml modules/*.yaml
├── index.html           # Swagger UI (swagger-ui-dist) with per-module dropdown selector
├── common.yaml          # Shared response envelopes (pkg/response), PaginationMeta, BearerAuth
└── modules/
    ├── auth.yaml        # Auth endpoints & DTOs
    ├── user.yaml        # User management & lookup
    ├── rbac.yaml        # Roles, permissions, and user role assignments
    ├── uom.yaml         # UoM dictionary & lookup
    └── material.yaml    # Categories, brands, products, material SKUs, and conversions
```

---

## 2. Adding Documentation for a New Module

Whenever a new module (e.g., `partner`, `inventory`, `purchase`, `sales`) is implemented:

### Step 1: Create `docs/openapi/modules/<module>.yaml`
1. Use OpenAPI `3.0.3` with `servers: [{ url: /api/v1 }]`.
2. Reference shared components from `../common.yaml`:
   - Security: `$ref: '../common.yaml#/components/securitySchemes/BearerAuth'`
   - Pagination: `$ref: '../common.yaml#/components/schemas/PaginationMeta'`
   - Errors: `$ref: '../common.yaml#/components/responses/Unauthorized'`, `Forbidden`, `NotFound`, `Conflict`, `ValidationError`
3. Document **every** route in the module's handler:
   - Include exact query parameters (`page`, `per_page`, `search`, `status`, etc.).
   - Mark `/lookup` endpoints as authenticated (`BearerAuth`) without admin permission requirements.
   - Document required RBAC permission codes in the endpoint `description` (e.g., `Permission: material.create`).

### Step 2: Register Module & Version in `docs/openapi/versions.json`
`docs/openapi/index.html` dynamically reads `/docs/versions.json` to populate the topbar module selector and uses clean `?module=<name>` URLs.
1. Add the module version entry to `docs/openapi/versions.json`:
```json
"<module>": {
  "label": "06 - Partner (Supplier & Customer)",
  "version": "1.0.0",
  "spec": "/docs/modules/<module>.yaml"
}
```
2. Whenever an existing module's endpoints or DTOs change, bump `info.version` in `modules/<module>.yaml` and `version` in `versions.json` (SemVer: `MINOR` for backward-compatible additions, `MAJOR` for breaking changes).

### Step 3: Verify Embedded Serving
`docs/openapi/embed.go` automatically embeds `modules/*.yaml`.
`internal/bootstrap/bootstrap.go` serves:
- `GET /docs` -> `index.html`
- `GET /docs/common.yaml` -> `common.yaml`
- `GET /docs/versions.json` -> `versions.json` (machine-readable per-module version manifest)
- `GET /docs/modules/:name` -> `modules/<name>`
- `GET /swagger` & `GET /swagger/*` -> redirect to `/docs`

---

## 3. Documentation Checklist

- [ ] Does every endpoint match the exact Fiber route, HTTP method, and DTO field names?
- [ ] Are monetary fields documented as `integer` (`int64` minor units, e.g., IDR)?
- [ ] Are `Decimal` quantities (`conversion_factor`, `min_stock`, `qty`) documented as `string` (decimal string)?
- [ ] Are `/lookup` endpoints documented with their minimal safe projections?
- [ ] Is the new module added to `urls` in `docs/openapi/index.html`?
