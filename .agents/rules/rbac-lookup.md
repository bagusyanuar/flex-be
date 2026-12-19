# RBAC & Lookup Endpoints Guidelines

This document governs the Role-Based Access Control (RBAC) architecture and UI Reference/Lookup endpoints across Flex Inventory.

---

## 1. The RBAC & Combobox Problem

In a Digital Printing Material Supplier Inventory system:
- **Administrative CRUD Endpoints** (`GET /users`, `GET /materials`, `GET /suppliers`) manage full entities with sensitive data (PII, supplier cost prices, profit margins, audit timestamps, password hashes). These endpoints are strictly restricted to authorized roles (`OWNER`, `ADMIN`, `MANAGER`).
- **Operational Frontend Needs**: Operational staff (warehouse operators, sales reps, finance) constantly need reference data in UI dropdowns/comboboxes:
  - Warehouse staff selecting a material, UoM, or supplier when recording Goods Receipt (GRN) or stock adjustments.
  - Sales staff selecting active materials, categories, or customers when creating quotations/orders.
  - Manager assigning stock opname tasks to active warehouse staff.
- **The Pitfall**: If low-privilege roles call administrative `GET /users` or `GET /materials` (with cost prices), they either get `403 Forbidden` (breaking the UI) or, if permissions are loosened, the system leaks sensitive data.

**The Solution**: Strict architectural decoupling between **Administrative Management Endpoints** and **Lightweight Lookup Endpoints**.

---

## 2. Role Structure (Phase 1: Single-Tenant)

In Phase 1 (Single-Tenant), roles separate administrative/financial control from warehouse and sales operations:

| Role | Access Level | Typical Responsibilities |
| :--- | :--- | :--- |
| **`DEVELOPER`** | System / Bypass | Platform maintenance and full technical access (hidden from UI lookup). |
| **`OWNER` / `ADMIN`** | Full Management | System configuration, master data, pricing & margin rules, user & role management, financial reports. |
| **`MANAGER` / `SUPERVISOR`** | Operational Management | Purchasing approval, stock opname approval, stock adjustment approval, supplier oversight. |
| **`WAREHOUSE`** | Warehouse Operations | Goods receipt (GRN), stock movements, roll/sheet cutting, stock opname execution, order dispatch. |
| **`SALES`** | Sales Operations | Quotations, sales orders, customer management, checking available stock (without supplier cost). |
| **`FINANCE`** | Accounting & Billing | Supplier invoices (AP), customer invoicing (AR), payment reconciliation, cost & margin reports. |

---

## 3. Lookup Endpoint Contract & Security Rules

All lookup endpoints MUST adhere to the following non-negotiable rules:

### A. Endpoint URI Convention
- Must be nested under the plural resource: `GET /api/v1/<resources>/lookup` (e.g. `GET /api/v1/users/lookup`, `GET /api/v1/materials/lookup`, `GET /api/v1/suppliers/lookup`).

### B. Minimal, Safe Payload (Zero Data Leakage)
- **ALLOW**: Primary identifier (`id`), human-readable display label (`name` or `title`), and necessary operational fields (`code`, `sku`, `role`, `base_uom`).
- **STRICTLY FORBIDDEN**:
  - Passwords (`password_hash`).
  - Personal Contact Info / PII (`email`, `phone`, `address`) unless explicitly required by a customer/supplier operational view.
  - Financial & Margin Info (supplier cost prices, purchase prices, gross margins).
  - Audit metadata (`created_at`, `updated_at`, `deleted_at`, `created_by`).

### C. Active Status Filtering by Default
- Lookup queries MUST default to filtering only active records (`status = 'ACTIVE'` or `is_active = true`).
- Deactivated users and archived materials/suppliers must never appear in operational dropdowns.

### D. Pagination & Performance Guardrails
- Lookup endpoints MUST support pagination (`page`, `per_page`) and search (`search`).
- Never return unbounded queries without `LIMIT` to prevent memory exhaustion.
- Standard response uses `response.SuccessWithMeta` emitting nested `meta.pagination`.

---

## 4. Fiber v3 Routing Order (Critical Guardrail)

In Fiber v3, routes are matched sequentially in registration order. Parameterized routes (`/:id`) will greedily match sub-paths if registered first:

```go
// CORRECT: Specific static routes registered BEFORE parameterized routes
userGroup.Get("", h.List)
userGroup.Get("/lookup", h.GetLookup) // Matches /users/lookup
userGroup.Get("/:id", h.GetByID)      // Matches /users/<uuid>

// FATAL BUG: Parameterized route registered first
userGroup.Get("/:id", h.GetByID)      // Greedily captures "lookup" as :id parameter!
userGroup.Get("/lookup", h.GetLookup) // Dead route, never reached
```

---

## 5. Architectural Layer Separation for Lookups

1. **Domain Layer**:
   - Define minimal lookup struct (e.g., `UserLookup`, `MaterialLookup`).
   - Declare `GetLookup(ctx context.Context, filter Filter, params response.PaginationParams) ([]*Lookup, int64, error)` in domain repository interface.
2. **Infrastructure Layer**:
   - Execute selective projection (`.Select("id", "name", "role")`).
   - Enforce active status (`status = 'ACTIVE'`) and exclude hidden system roles (`DEVELOPER`).
   - Do NOT run unnecessary joins or preloads.
3. **Usecase Layer**:
   - Apply role/scope validation and return clean summary DTOs.
4. **Delivery Layer**:
   - Route protected by `middleware.Auth(jwtManager)` to verify authenticated identity.
   - Accessible by operational roles to populate frontend components without permission errors.
