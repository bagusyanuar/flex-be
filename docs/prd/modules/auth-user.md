# PRD Modul: Auth & User (`auth`, `user`)

> **Status Dokumen:** Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengatur autentikasi sesi Web Admin, rotasi token yang aman via *HttpOnly cookie*, pengelolaan akun pengguna, *reset password* oleh admin, dan endpoint *lookup* ringan untuk kebutuhan UI.

---

## 1. Keputusan Desain & Ruang Lingkup Fase 1

1. **Login Menggunakan `username`**:
   - Pengguna masuk ke sistem menggunakan `username` (unik, *case-insensitive*) dan `password`.
   - Field `email` bersifat opsional (profil/kontak) dan tidak wajib saat pembuatan user.
2. **Web Admin Only (`HttpOnly` Cookie)**:
   - *Access token* (RS256 JWT, masa berlaku pendek misal `15m`) dikirim dalam body response dan digunakan via header `Authorization: Bearer <token>`.
   - *Refresh token* disimpan di database (`refresh_tokens` dalam bentuk hash) dan dikirim ke browser **hanya** melalui `HttpOnly`, `SameSite=Lax` (`Secure` di production) cookie — tidak pernah diekspos di JSON response body.
3. **Tanpa Role / RBAC di Tahap Awal**:
   - Pengaturan `role` dan pembatasan akses berbasis peran (*RBAC*) ditunda dan akan diimplementasikan pada scope modul RBAC tersendiri.
   - Seluruh endpoint terproteksi saat ini cukup menggunakan autentikasi JWT (`middleware.Auth`).
4. **Reset Password & Revokasi Sesi**:
   - Admin/`OWNER` dapat mereset password pengguna lain (`PATCH /api/v1/users/:id/reset-password`).
   - Perubahan password, *reset password*, atau penonaktifan akun otomatis mencabut (*revoke*) seluruh *refresh token* aktif milik user tersebut.

---

## 2. Entitas & Aturan Data (`user` & `refresh_token`)

### 2.1. `users`
- `id` (UUID v4, PK)
- `name` (string, wajib, maks 150 karakter)
- `username` (string, wajib, unik, lowercase, alfanumerik/underscore/titik, 3–50 karakter)
- `email` (string, nullable — belum digunakan saat ini)
- `password_hash` (string, wajib, bcrypt — **tidak pernah** dikembalikan di response API)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `last_login_at` (timestamp, nullable)
- `created_at`, `updated_at`, `deleted_at` (soft delete)

### 2.2. `refresh_tokens`
- `id` (UUID v4, PK)
- `user_id` (UUID, FK ke `users.id`)
- `token_hash` (string, SHA-256 hash dari raw refresh token, unik)
- `user_agent` (string, opsional)
- `ip_address` (string, opsional)
- `expires_at` (timestamp)
- `revoked_at` (timestamp, nullable)
- `created_at` (timestamp)

---

## 3. Daftar Endpoint & Alur Bisnis

### 3.1. Modul `auth` (`/api/v1/auth`)

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/login` | Public | Login dengan `username` & `password`. Dilindungi *rate limiter* per IP/username. Mengembalikan `access_token` + info user di JSON, dan memasang `refresh_token` di `HttpOnly` cookie. |
| `POST` | `/api/v1/auth/refresh` | Public (Cookie) | Membaca `refresh_token` dari cookie, memvalidasi di DB, melakukan rotasi (revoke token lama, buat token baru), lalu mengembalikan `access_token` baru & cookie baru. |
| `POST` | `/api/v1/auth/logout` | Public / Auth | Mencabut `refresh_token` di DB (jika ada) dan menghapus cookie `refresh_token`. |
| `GET` | `/api/v1/auth/me` | Authenticated | Mengembalikan profil user yang sedang login berdasarkan claims JWT. |
| `PATCH` | `/api/v1/auth/change-password` | Authenticated | User mengganti password sendiri dengan memverifikasi `current_password`. Mencabut semua *refresh token* aktif user tersebut. |

**Aturan Bisnis `auth`:**
- Jika user berstatus `INACTIVE` atau sudah *soft-deleted*, login dan refresh token **wajib ditolak** (`401` / `403`).
- Jika percobaan login gagal melebihi batas (`AUTH_MAX_LOGIN_ATTEMPTS`), kembalikan `429 Too Many Requests` selama durasi `AUTH_LOCKOUT_DURATION`.
- Saat `POST /api/v1/auth/refresh` mendeteksi token yang sudah pernah di-revoke (indikasi *token reuse*), cabut seluruh token aktif user tersebut sebagai langkah pengamanan.

### 3.2. Modul `user` (`/api/v1/users`)

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/users` | Authenticated | Daftar user berpaginasi (`page`, `per_page`, `search`, filter `status`). |
| `GET` | `/api/v1/users/lookup` | Authenticated | Daftar ringan untuk dropdown UI (`id`, `name`). Hanya status `ACTIVE`, mendukung `search` dan paginasi. |
| `GET` | `/api/v1/users/:id` | Authenticated | Detail user berdasarkan UUID. |
| `POST` | `/api/v1/users` | Authenticated | Membuat akun user baru dengan validasi keunikan `username` dan hashing password (bcrypt). |
| `PUT` | `/api/v1/users/:id` | Authenticated | Memperbarui data profil (`name`, `username`, `email`). |
| `PATCH` | `/api/v1/users/:id/status` | Authenticated | Mengaktifkan atau menonaktifkan user (`ACTIVE` / `INACTIVE`). Jika diubah ke `INACTIVE`, seluruh *refresh token* user otomatis dicabut. |
| `PATCH` | `/api/v1/users/:id/reset-password` | Authenticated | Mereset password user dengan `new_password` baru dan mencabut seluruh *refresh token* aktif user tersebut. |
| `DELETE` | `/api/v1/users/:id` | Authenticated | *Soft delete* user dan mencabut seluruh *refresh token* aktifnya. |

**Aturan Bisnis & Keamanan `user`:**
- **Proteksi Diri Sendiri**: Pengguna **tidak boleh** menonaktifkan atau menghapus akunnya sendiri melalui endpoint manajemen user.
- **Route Ordering Fiber v3**: `GET /users/lookup` wajib didaftarkan **sebelum** `GET /users/:id`.
- **Zero Data Leakage pada Lookup**: `GET /users/lookup` hanya mengembalikan `id` dan `name` (tanpa `username`, `email`, `password_hash`, atau audit timestamps).

---

## 4. Acceptance Criteria (Kriteria Selesai)

1. User dapat login dengan `username` & `password`, menerima `access_token` (RS256) dan cookie `refresh_token` (`HttpOnly`).
2. `POST /api/v1/auth/refresh` merotasi *refresh token* dan menolak token lama yang sudah dipakai.
3. Percobaan login salah berulang kali diblokir sementara oleh `pkg/limiter` (`429`).
4. User terautentikasi dapat CRUD user, mengubah status `ACTIVE`/`INACTIVE`, dan mereset password user.
5. `GET /api/v1/users/lookup` hanya mengembalikan `id` dan `name` untuk user `ACTIVE`.
6. Unit test untuk usecase & delivery handler (`auth` dan `user`) lulus seluruhnya dengan `go test -race ./...`.
