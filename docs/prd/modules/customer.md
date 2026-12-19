# PRD Modul: Customer (`customer`)

> **Status Dokumen:** Draft Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengelola data master pelanggan B2B (*customer*) secara minimalis untuk kebutuhan pencatatan Sales Order (SO), Surat Jalan (DO), dan Invoice pada modul `sales`.

---

## 1. Keputusan Desain

1. **Modul Independen**: `customer` dipisahkan dari `supplier` menjadi modul `internal/modules/customer` karena melayani konteks `sales` (B2B).
2. **Desain Minimalis Fase 1**: Hanya menyimpan identitas dasar pelanggan (`name`, `phone`, `address`, `status`) agar input operasional cepat; fitur limit kredit & aging piutang masuk Fase 2.
3. **Proteksi Hapus**: Menyediakan interface `CustomerUsageChecker` agar customer yang sudah memiliki riwayat Sales Order tidak dapat dihapus.

---

## 2. Entitas: `customers`

- `id` (UUID v4, PK)
- `name` (string, wajib, max 150)
- `phone` (string, opsional/nullable, max 30)
- `address` (text, opsional/nullable)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at` (soft delete)

---

## 3. Daftar Endpoint & Permission Guard (`/api/v1/customers`)

| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/customers` | `customer.view` | Daftar customer berpaginasi (`search`, `status`). |
| `GET` | `/api/v1/customers/lookup` | Authenticated | Daftar ringan customer `ACTIVE` (`id`, `name`) untuk combobox SO/DO. |
| `GET` | `/api/v1/customers/:id` | `customer.view` | Detail customer. |
| `POST` | `/api/v1/customers` | `customer.create` | Membuat customer baru. |
| `PUT` | `/api/v1/customers/:id` | `customer.update` | Mengubah data customer. |
| `PATCH` | `/api/v1/customers/:id/status` | `customer.update` | Mengubah status `ACTIVE`/`INACTIVE`. |
| `DELETE` | `/api/v1/customers/:id` | `customer.delete` | *Soft delete* customer (ditolak jika sudah dipakai di transaksi penjualan). |
