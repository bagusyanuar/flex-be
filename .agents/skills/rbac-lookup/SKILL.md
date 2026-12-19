---
name: rbac-lookup
description: >-
  Architectural patterns and implementation recipes for Role-Based Access Control (RBAC),
  role scoping, and lightweight Lookup endpoints for UI comboboxes and dropdowns.
  Use when adding authorization checks, role guards, or UI reference/combobox endpoints.
---

# RBAC & Lookup Endpoints Skill

This skill guides the AI agent when implementing Role-Based Access Control (RBAC) authorization checks and building lightweight, secure Lookup endpoints for UI dropdowns/comboboxes in the Flex Inventory backend.

> [!NOTE]
> Phase 1 operates as a **Single-Tenant** system. Do not add multi-tenant filters (`organization_id`, `brand_id`, `outlet_id`) unless the project explicitly enters a multi-tenant phase.

---

## 1. Core Principle: Decoupling Management from Lookup

In inventory and ERP systems, operational roles (e.g., `WAREHOUSE`, `SALES`) must never be granted broad read access to administrative entity endpoints (such as `GET /users` or `GET /materials`) when those endpoints expose:
1. Sensitive PII and credentials (`password_hash`, `email`, `phone`).
2. Financial/margin data (supplier cost prices, purchase costs, gross margins).
3. Heavy paginated lists containing inactive or archived records.

Instead, every domain that needs to be referenced in dropdowns/comboboxes MUST provide a dedicated, lightweight lookup endpoint (`GET /api/v1/<entities>/lookup`).

---

## 2. Phase 1 Single-Tenant Role Matrix

| Role | Access Level | Authorization Scope |
| :--- | :--- | :--- |
| **`DEVELOPER`** | System Bypass | Full technical access; hidden from UI lookups. |
| **`OWNER` / `ADMIN`** | Full Management | System configuration, master data, pricing, users, RBAC, and financial reports. |
| **`MANAGER` / `SUPERVISOR`** | Operational Management | Purchasing approval, stock opname/adjustment approval, supplier oversight. |
| **`WAREHOUSE`** | Warehouse Operations | Goods receipt (GRN), stock movements, roll/sheet cutting, stock opname, dispatch. |
| **`SALES`** | Sales Operations | Quotations, sales orders, customer management, stock availability checks. |
| **`FINANCE`** | Accounting & Billing | Supplier AP, customer AR, payment reconciliation, cost & margin reports. |

---

## 3. Implementation Recipe: Adding a Lookup Endpoint

When adding a lookup endpoint for an entity (e.g., `User`, `Category`, `Material`, `Supplier`):

### Step 1: Domain Layer (`internal/modules/<domain>/domain/`)
1. Define a minimal lookup domain struct:
   ```go
   // UserLookup represents a lightweight representation for UI dropdowns.
   type UserLookup struct {
       ID   string
       Name string
       Role Role
   }
   ```
2. Add lookup filter criteria:
   ```go
   type UserLookupFilter struct {
       Search string
       Role   *Role
   }
   ```
3. Add method to the repository interface:
   ```go
   type UserRepository interface {
       // ... other methods
       GetLookup(ctx context.Context, filter UserLookupFilter, params response.PaginationParams) ([]*UserLookup, int64, error)
   }
   ```

### Step 2: Infrastructure Layer (`internal/modules/<domain>/infrastructure/`)
1. Implement `GetLookup` with selective column projection and pagination:
   ```go
   func (r *userRepository) GetLookup(ctx context.Context, filter domain.UserLookupFilter, params response.PaginationParams) ([]*domain.UserLookup, int64, error) {
       var models []UserModel
       query := r.db.WithContext(ctx).
           Select("id", "name", "role").
           Where("status = ?", "ACTIVE").
           Where("role != ?", "DEVELOPER")

       if filter.Role != nil {
           query = query.Where("role = ?", *filter.Role)
       }

       if filter.Search != "" {
           query = query.Where("name ILIKE ?", "%"+filter.Search+"%")
       }

       var total int64
       if err := query.Count(&total).Error; err != nil {
           return nil, 0, err
       }

       if err := query.Order("name ASC").Offset(params.Offset()).Limit(params.PerPage).Find(&models).Error; err != nil {
           return nil, 0, err
       }

       results := make([]*domain.UserLookup, len(models))
       for i, m := range models {
           results[i] = &domain.UserLookup{
               ID:   m.ID,
               Name: m.Name,
               Role: domain.Role(m.Role),
           }
       }
       return results, total, nil
   }
   ```

### Step 3: Usecase Layer (`internal/modules/<domain>/usecase/`)
1. Define a minimal `LookupResponse` DTO (only `id`, `name`, and safe operational fields).
2. Map domain lookup entities to `LookupResponse` DTOs.

### Step 4: Delivery Layer (`internal/modules/<domain>/delivery/`)
1. Register `/lookup` **BEFORE** `/:id` in Fiber routes:
   ```go
   group := api.Group("/users", middleware.Auth(jwtManager))
   group.Get("", middleware.RequirePermission(permChecker, "user.view"), h.List)
   group.Get("/lookup", h.GetLookup)
   group.Get("/:id", middleware.RequirePermission(permChecker, "user.view"), h.GetByID)
   ```
2. Return paginated results with `response.SuccessWithMeta`.

---

## 4. Permission Registry & Migration Seeding

Whenever a new module or feature introduces RBAC-protected endpoints:
1. Always seed its `<module>.<action>` permissions (e.g., `<module>.view`, `<module>.create`, `<module>.update`, `<module>.delete`) in the module's SQL `.up.sql` migration using `INSERT INTO permissions (...) VALUES (...) ON CONFLICT (code) DO NOTHING;`.
2. Clean up those seeded permission codes in the matching `.down.sql` migration (`DELETE FROM permissions WHERE code IN (...);`).
3. Ensure `New<Entity>Handler` accepts `permChecker middleware.PermissionChecker` and is wired with `rbacUC` in `internal/bootstrap/bootstrap.go`.
