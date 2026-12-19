# Authentication & Security Rules

Guidelines for JWT authentication, refresh token handling, and route protection in Flex Inventory.

## 1. JWT Access & Refresh Token Strategy

### A. Access Token (RS256 JWT)
* Signed with RSA private key (`pkg/jwt`) and includes a `kid` header.
* Keep access token lifetimes short (e.g., 15 minutes).
* Clients send the access token via `Authorization: Bearer <token>`.

### B. Refresh Token Handling
* **Web Clients**: Deliver refresh tokens strictly via `HttpOnly`, `Secure`, `SameSite=Lax` (or `Strict`) cookies. Never expose browser refresh tokens in response bodies when cookie mode is used.
* **Mobile / API Clients**: Back refresh tokens with revocable `refresh_tokens` records in PostgreSQL so compromised sessions can be revoked by administrators.
* Always rotate refresh tokens on `POST /api/v1/auth/refresh` and invalidate the previous token.

### C. Password Storage
* Always hash passwords with **bcrypt** (`pkg/password`).
* Never log, return, or serialize `password_hash` in any API response or lookup endpoint.

## 2. Route Protection Middleware
* Use `middleware.Auth(jwtManager)` to protect authenticated endpoints.
* Retrieve authenticated user metadata cleanly via `pkg/contextutil` (`contextutil.GetUserID(c)`, `contextutil.GetUserRole(c)`).
* Use `middleware.RequireRoles(...)` (with `DEVELOPER` bypass) or permission guards for administrative endpoints.
