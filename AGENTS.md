# Flex Inventory Backend: Clean Architecture & DDD Guidelines

Flex is a Digital Printing Material Supplier Inventory backend built with Go, Fiber v3, GORM (PostgreSQL), Viper, and Uber Zap.

> **Current Phase Scope (Phase 1 — Single-Tenant Inventory & Supply Operations):**
> - **Business Model**: Single-tenant operation for Phase 1, designed cleanly for future multi-warehouse or multi-tenant expansion via migrations.
> - **Primary Focus**: Digital printing material inventory management (rolls, sheets, inks, consumables, UoM conversions, purchasing, stock movements, and sales/dispatch) powered by **PostgreSQL** and a RESTful API.

## Architecture Overview

```text
├── cmd
│   └── api
│       └── main.go                 # Entry point: process lifecycle only (signals, graceful shutdown)
├── internal
│   ├── bootstrap                   # Central DI wiring: Repository -> Usecase -> Handler, per module
│   ├── config                      # Application configuration (.env, database setup with Viper)
│   ├── middleware                  # Fiber middlewares (Auth, RBAC, Logger, CORS, Recovery)
│   └── modules                     # Domain/Context separation (DDD)
│       └── [module_name]           # e.g., auth, user, material, supplier, purchase, inventory, sales
│           ├── domain              # Layer 1: Core Business (Entities, Repo Interfaces, Errors)
│           ├── usecase             # Layer 2: Application Business Rules & DTOs
│           ├── infrastructure      # Layer 3: GORM implementation, External APIs
│           └── delivery            # Layer 4: Fiber HTTP Handlers & Routes
├── pkg                             # Standardized shared utilities (ptr, validator, response, jwt, etc.)
└── migrations                      # Raw SQL up/down migrations (PostgreSQL)
```

## Companion Repositories

- **Frontend (`flex-fe`)**: Located adjacent to this repository at `../flex-fe` (`/Users/dystopia/projects/made-printing/flex-fe`). Built with Svelte 5, SvelteKit, Tailwind CSS v4, TanStack Query/Table, Axios, and Zod. Consult `../flex-fe` directly when verifying API contract integration, auth/CORS behavior, or frontend UI expectations.

## Critical Agent Instructions

Whenever you are writing, refactoring, or generating code in this repository:
1. **Follow the Rules in `.agents/rules/`**: Read and strictly adhere to all guidelines.
2. **Language Standard**: Keep `AGENTS.md`, `.agents/rules/**`, `.agents/skills/**`, and code comments/docs strictly in **English**.
3. **Domain Layer Independence**: The `domain/` layer must NEVER import `github.com/gofiber/fiber/v3` or `gorm.io/gorm`. It must only contain pure Go domain models, interfaces, and sentinel errors.
4. **Cross-Module Boundaries**: NEVER use cross-module GORM relations or `Preload()` across modules. Usecases must depend on foreign repository interfaces and use minimal summary DTOs with batch fetching (`GetByIDs`).
5. **Use Skill for New Modules**: When asked to add a new entity, module, or feature, execute according to `.agents/skills/go-module-generator/SKILL.md`.
6. **Use Skill for Commits**: When asked to commit changes or create commit messages, execute according to `.agents/skills/conventional-commit/SKILL.md`.
7. **Use Skill for Best Practices & Optimization**: When writing, refactoring, or optimizing database queries, concurrency, or memory, execute according to `.agents/skills/go-best-practices/SKILL.md`.
8. **Use Skill for Tests**: When writing unit or HTTP delivery tests, execute according to `.agents/skills/go-test-generator/SKILL.md`.
9. **Use Skill for Database Migrations**: When altering database schemas or writing SQL migrations, execute according to `.agents/skills/db-migration/SKILL.md`.
10. **Use Skill for API Docs**: When documenting API endpoints or generating Swagger/OpenAPI docs, execute according to `.agents/skills/api-docs-generator/SKILL.md`.
11. **Use Skill for Security**: When performing security audits or hardening endpoints, execute according to `.agents/skills/go-security-audit/SKILL.md`.
12. **Use Skill for Observability**: When implementing health checks, probes, or metrics, execute according to `.agents/skills/observability-health/SKILL.md`.
13. **Use Skill for Shared Utilities (`pkg/`)**: When implementing, refactoring, or consuming utilities, filters, scopes, transactions, or context claims, execute according to `.agents/skills/go-pkg-utils/SKILL.md`.
14. **Financial Precision**: All prices, costs, taxes, discounts, and monetary amounts MUST use `money.Money` (`pkg/money`) stored as `BIGINT` minor units. Never use float for currency calculations!
15. **Single-Tenant Policy**: Phase 1 operates as a **Single-Tenant** system without `organization_id`/`brand_id`/`outlet_id` columns or multi-tenant query filters. Do NOT introduce multi-tenant columns unless explicitly instructed to start a multi-tenant expansion phase. See `.agents/rules/multi-tenancy.md`.
16. **RBAC & Lookup Endpoints**: Strictly adhere to `.agents/rules/rbac-lookup.md` and `.agents/skills/rbac-lookup/SKILL.md`. Decouple administrative management endpoints (`GET /<entities>`) from operational UI comboboxes (`GET /<entities>/lookup`) with zero sensitive data leakage and active status filtering.
17. **No Automatic Docker Commands**: NEVER automatically run Docker or Docker Compose commands (`docker ps`, `docker-compose up/down`, etc.) during task execution. Container and Docker daemon management is handled entirely by the user.

## Skills Index

- [go-module-generator](.agents/skills/go-module-generator/SKILL.md): Scaffolding Clean Architecture + DDD modules.
- [go-pkg-utils](.agents/skills/go-pkg-utils/SKILL.md): Cookbook and recipes for all shared utilities in `pkg/` (ptr, contextutil, gormscope, trx, strutil, response, validator, jwt, logger, password, money, limiter).
- [rbac-lookup](.agents/skills/rbac-lookup/SKILL.md): Role-Based Access Control, scope isolation, and lightweight Lookup endpoints for UI comboboxes.
- [conventional-commit](.agents/skills/conventional-commit/SKILL.md): Standardized git commit messages with domain scope and changelog.
- [go-best-practices](.agents/skills/go-best-practices/SKILL.md): GORM query optimization, memory preallocation, and concurrency safety.
- [go-test-generator](.agents/skills/go-test-generator/SKILL.md): Table-driven unit tests, repository mocking, and Fiber handler tests.
- [db-migration](.agents/skills/db-migration/SKILL.md): Production SQL up/down migrations, zero-downtime DDL, and safe indexing.
- [api-docs-generator](.agents/skills/api-docs-generator/SKILL.md): Swaggo annotations and interactive OpenAPI documentation.
- [go-security-audit](.agents/skills/go-security-audit/SKILL.md): OWASP checklist, SQLi prevention, and log sanitization.
- [observability-health](.agents/skills/observability-health/SKILL.md): Kubernetes liveness/readiness probes and Prometheus metrics.

## Rules & Docs Index

- [PRD.md](docs/prd/PRD.md): Global Product Requirements Document (Phase 1 scope, roadmap, roles, and module breakdown index).
- [multi-tenancy.md](.agents/rules/multi-tenancy.md): Phase 1 Single-Tenant policy and future expansion readiness.
- [rbac-lookup.md](.agents/rules/rbac-lookup.md): Decoupling administrative CRUD from operational lookup endpoints, RBAC matrix, and Fiber route ordering.
- [architecture.md](.agents/rules/architecture.md): Complete guidelines for Directory Structure, Layers, Dependency Inversion, and Cross-Module Composition.
- [naming-convention.md](.agents/rules/naming-convention.md): Rules for naming variables, structs, files, and interfaces across all layers.
- [error-handling.md](.agents/rules/error-handling.md): Guidelines for custom sentinel errors, wrapping, and HTTP status code mapping.
- [data-modeling.md](.agents/rules/data-modeling.md): Entity/schema design conventions (UUID primary keys, soft delete, timestamps).
- [query-optimization.md](.agents/rules/query-optimization.md): GORM query best practices — avoiding N+1, pagination, indexing, and batch fetching.
- [logging.md](.agents/rules/logging.md): Structured logging with Zap — dependency injection, log levels, contextual fields.
- [response.md](.agents/rules/response.md): Standardized JSON response envelope (`pkg/response`) — success, failure, and pagination meta.
- [validation.md](.agents/rules/validation.md): Request DTO validation conventions using `pkg/validator` + `response.ValidateOrFail`.
- [authentication.md](.agents/rules/authentication.md): JWT access & refresh token pattern, HttpOnly cookie handling, and middleware protection.
- [tooling.md](.agents/rules/tooling.md): Tooling policy prohibiting automatic Docker commands and preserving user environment control.
- [graphify.md](.agents/rules/graphify.md): Always-on rule to consult `graphify-out/` knowledge graph when present.
