# PRD Modul: Supplier (`supplier`)

> **Status Dokumen:** Draft Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengelola data master pemasok (*supplier*) secara minimalis untuk kebutuhan pencatatan sumber pembelian pada modul `purchase`.

---

## 1. Keputusan Desain

1. **Modul Independen**: `supplier` dipisahkan dari `customer` menjadi modul `internal/modules/supplier` karena masing-masing melayani konteks berbeda (`purchase` vs `sales`).
2. **Desain Minimalis Fase 1**: Hanya menyimpan identitas dasar pemasok (`name`, `phone`, `address`, `status`) tanpa relasi katalog harga supplier atau rekening bank agar input operasional tetap cepat.
3. **Proteksi Hapus**: Menyediakan interface `SupplierUsageChecker` agar supplier yang sudah memiliki riwayat Purchase Order tidak dapat dihapus.

---

## 2. Entitas: `suppliers`

- `id` (UUID v4, PK)
- `name` (string, wajib, max 150)
- `phone` (string, opsional/nullable, max 30)
- `address` (text, opsional/nullable)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at` (soft delete)

---

## 3. Daftar Endpoint & Permission Guard (`/api/v1/suppliers`)

| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/suppliers` | `supplier.view` | Daftar supplier berpaginasi (`search`, `status`). |
| `GET` | `/api/v1/suppliers/lookup` | Authenticated | Daftar ringan supplier `ACTIVE` (`id`, `name`) untuk combobox PO. |
| `GET` | `/api/v1/suppliers/:id` | `supplier.view` | Detail supplier. |
| `POST` | `/api/v1/suppliers` | `supplier.create` | Membuat supplier baru. |
| `PUT` | `/api/v1/suppliers/:id` | `supplier.update` | Mengubah data supplier. |
| `PATCH` | `/api/v1/suppliers/:id/status` | `supplier.update` | Mengubah status `ACTIVE`/`INACTIVE`. |
| `DELETE` | `/api/v1/suppliers/:id` | `supplier.delete` | *Soft delete* supplier (ditolak jika sudah dipakai di transaksi pembelian). |
