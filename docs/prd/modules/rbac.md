# PRD Modul: Role-Based Access Control (`rbac`)

> **Status Dokumen:** Draft Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengatur sistem hak akses dinamis bergaya *Laravel Spatie* (Multi-Role per User + Permission Checklist per Modul di Frontend) dengan performa tinggi menggunakan *in-memory cache*.

---

## 1. Keputusan Desain

1. **Multi-Role per User (`user_roles`)**:
   - Satu user dapat memiliki **satu atau lebih role** sekaligus (pivot `user_roles`).
   - Hak akses efektif user adalah **gabungan (union)** dari seluruh permission yang dimiliki oleh semua role aktif user tersebut.
2. **Role `ADMINISTRATOR` (Open All Features)**:
   - Role sistem bawaan dengan kode **`ADMINISTRATOR`** (`is_system = true`) otomatis **bypass semua pengecekan permission** (akses penuh ke seluruh fitur, termasuk fitur baru di masa depan tanpa perlu centang manual).
   - Role sistem (`is_system = true`) tidak dapat dihapus atau diubah kode-nya melalui UI.
3. **Permission Hanya Melekat pada Role (Tanpa Direct User Permission)**:
   - Seluruh permission hanya diatur melalui `role_permissions` agar audit hak akses tetap jelas dan tidak membingungkan.
4. **Permission Registry (Backend-Defined)**:
   - Daftar `permissions` didefinisikan oleh backend/seeder dengan format `<module>.<action>` (contoh: `purchase.view`, `purchase.create`, `purchase.approve`, `purchase.cancel`).
   - Frontend membaca daftar permission yang sudah dikelompokkan per `module` untuk dirender sebagai **checklist**, lalu menyimpan pilihan ke `role_permissions`.

---

## 2. Entitas & Aturan Data

### 2.1. `roles`
- `id` (UUID v4, PK)
- `code` (string, wajib, unik untuk record aktif, uppercase snake_case, misal `ADMINISTRATOR`, `WAREHOUSE_SPV`)
- `name` (string, wajib, misal `"Administrator"`, `"Kepala Gudang"`)
- `description` (text, opsional)
- `is_system` (boolean, default `false` — `true` untuk `ADMINISTRATOR`)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at` (soft delete)

### 2.2. `permissions`
- `id` (UUID v4, PK)
- `code` (string, wajib, unik, misal `purchase.cancel`)
- `module` (string, wajib, misal `purchase`, `inventory`, `material`, `user`, `rbac`)
- `name` (string, wajib, label UI, misal `"Batalkan Pembelian"`)
- `description` (text, opsional)
- `created_at`, `updated_at`

### 2.3. `role_permissions`
- `role_id` (UUID, FK ke `roles.id`, PK gabungan)
- `permission_id` (UUID, FK ke `permissions.id`, PK gabungan)
- `created_at` (timestamp)

### 2.4. `user_roles`
- `user_id` (UUID, FK ke `users.id`, PK gabungan)
- `role_id` (UUID, FK ke `roles.id`, PK gabungan)
- `created_at` (timestamp)

---

## 3. Daftar Endpoint & Integrasi

### 3.1. Manajemen Role & Permission (`/api/v1/roles`, `/api/v1/permissions`)

| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/permissions` | `rbac.view` | Daftar seluruh permission dikelompokkan per `module` untuk UI checklist. |
| `GET` | `/api/v1/roles` | `rbac.view` | Daftar role berpaginasi (`search`, `status`). |
| `GET` | `/api/v1/roles/lookup` | Authenticated | Daftar ringan role `ACTIVE` (`id`, `code`, `name`) untuk dropdown assign role ke user. |
| `GET` | `/api/v1/roles/:id` | `rbac.view` | Detail role beserta daftar `permission_ids` / `permissions` yang tercentang. |
| `POST` | `/api/v1/roles` | `rbac.create` | Membuat role custom baru (opsional langsung menyertakan `permission_ids`). |
| `PUT` | `/api/v1/roles/:id` | `rbac.update` | Mengubah nama/deskripsi/status role (kode role sistem tidak bisa diubah). |
| `PUT` | `/api/v1/roles/:id/permissions` | `rbac.update` | Sinkronisasi (*replace*) daftar permission milik role (checklist UI) & invalidate cache. |
| `DELETE` | `/api/v1/roles/:id` | `rbac.delete` | *Soft delete* role non-sistem (`is_system = false` saja). |

### 3.2. Integrasi ke `user` & `auth`
- **`PUT /api/v1/users/:id/roles`** (`user.update`): Mengatur daftar `role_ids` yang dimiliki user (multi-role).
- **`POST /api/v1/users`** & **`GET /api/v1/users/:id`**: Mendukung pengiriman/penampilan daftar `roles` milik user.
- **`POST /api/v1/auth/login`** & **`GET /api/v1/auth/me`**: Mengembalikan daftar `roles` dan daftar `permissions` efektif user (jika punya role `ADMINISTRATOR`, tandai `is_administrator: true` atau kembalikan seluruh permission).
- **Middleware `RequirePermission("purchase.cancel")`**:
  1. Ambil `user_id` dari JWT context.
  2. Cek ke *in-memory permission cache* (fallback query DB jika cache miss).
  3. Jika user memiliki role `ADMINISTRATOR` (aktif), langsung izinkan.
  4. Jika tidak, cek apakah `permission_code` ada pada himpunan permission role aktif user; jika tidak ada, kembalikan `403 Forbidden` (`AUTH_FORBIDDEN_PERMISSION`).

---

## 4. Acceptance Criteria

1. User dapat memiliki lebih dari 1 role melalui `user_roles`.
2. Admin dapat membuat role baru di FE, melihat daftar permission per modul, dan menyimpan checklist permission via `PUT /api/v1/roles/:id/permissions`.
3. Perubahan checklist permission langsung meng-invalidate cache sehingga efeknya langsung berlaku pada request berikutnya.
4. Role `ADMINISTRATOR` otomatis memiliki akses ke seluruh endpoint tanpa perlu checklist manual dan tidak dapat dihapus.
5. `GET /api/v1/roles/lookup` didaftarkan sebelum `GET /api/v1/roles/:id`.
