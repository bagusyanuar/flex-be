# PRD Modul: Purchase (`purchase`)

> **Status Dokumen:** Draft Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengelola transaksi pembelian langsung (*direct purchase*) dari supplier yang otomatis menambah stok ke modul `inventory`, serta melacak status pembayaran hutang (`UNPAID`, `PARTIAL`, `PAID`) dan riwayat cicilan pembayaran.

---

## 1. Keputusan Desain

1. **Alur Direct Purchase dengan Draft ("Keranjang")**:
   - Status transaksi: `DRAFT → CONFIRMED → CANCELLED`.
   - **`DRAFT`**: Berfungsi sebagai keranjang/simpan sementara di database. Item dikirim secara **batch** (`POST /purchases` & `PUT /purchases/:id`) dan bebas diubah/dihapus sebelum dikonfirmasi. Tidak mengubah stok maupun hutang.
   - **`CONFIRMED`**: Dalam 1 transaksi database (`trx.Manager`), sistem otomatis memanggil `inventory` (`RecordMovements` → `PURCHASE_IN`) sehingga stok langsung bertambah sesuai konversi UoM beli ke `base_uom`.
   - Mendukung opsi `auto_confirm: true` pada `POST /purchases` agar user dapat langsung memposting pembelian dalam 1 request tanpa tahap draft.
   - **`CANCELLED` (Void)**: Membalik mutasi stok melalui `PURCHASE_VOID` di `inventory`. Pembatalan ditolak jika stok saat ini tidak mencukupi untuk dikembalikan atau jika transaksi sudah memiliki pembayaran (`paid_amount > 0`).
2. **Diskon Ganda Opsional (Per Item & Global Nota) — Tanpa Pajak di Fase 1**:
   - Setiap baris `purchase_items` memiliki `discount_amount` (default `0`).
   - Header `purchases` memiliki `discount_amount` untuk diskon global 1 nota (default `0`).
   - Pajak (`tax_amount`) sengaja ditunda dari Fase 1 (dapat ditambahkan kemudian via kolom `tax_amount BIGINT DEFAULT 0` tanpa mengubah struktur inti).
   - Rumus:
     - `item.subtotal = round(qty * unit_price) - item.discount_amount`
     - `purchase.subtotal_amount = SUM(item.subtotal)`
     - `purchase.total_amount = subtotal_amount - header.discount_amount`
   - Seluruh nominal uang menggunakan `money.Money` (`BIGINT` minor units, IDR) dan kuantitas menggunakan `decimal.Decimal` (`NUMERIC(14,4)`).
3. **Pelacakan Hutang Supplier (`UNPAID / PARTIAL / PAID`)**:
   - Header `purchases` menyimpan `paid_amount` dan `remaining_amount` (`total_amount - paid_amount`).
   - `payment_status` dihitung otomatis:
     - `UNPAID` (`paid_amount == 0`)
     - `PARTIAL` (`0 < paid_amount < total_amount`)
     - `PAID` (`paid_amount == total_amount`)
   - Pembayaran dicatat di `purchase_payments` (*append-only* untuk Fase 1) dengan validasi `0 < amount <= remaining_amount` di bawah *row lock* `SELECT ... FOR UPDATE`.
4. **Nomor Dokumen Aman Konkurensi**:
   - Nomor pembelian (`PUR-YYYYMM-XXXX`) dan nomor pembayaran (`PAY-PUR-YYYYMM-XXXX`) menggunakan *retry* terhadap *unique constraint* jika terjadi input bersamaan.

---

## 2. Entitas & Struktur Data

### 2.1. `purchases` (Header Pembelian)
- `id` (UUID v4, PK)
- `purchase_number` (string, unique, e.g. `PUR-202612-0001`)
- `supplier_id` (UUID, opsional/nullable, ref -> `suppliers.id` — kosong jika input *free-text*)
- `supplier_name` (string, wajib, max 150 — *snapshot* nama supplier terdaftar atau input *free-text*)
- `supplier_invoice_number` (string, opsional/nullable — nomor nota/faktur dari supplier)
- `purchase_date` (`date`)
- `due_date` (`date`, opsional/nullable)
- `subtotal_amount`, `discount_amount`, `total_amount` (`bigint`, `money.Money`)
- `paid_amount`, `remaining_amount` (`bigint`, `money.Money`)
- `currency` (`varchar(3)`, default `IDR`)
- `status` (enum: `DRAFT`, `CONFIRMED`, `CANCELLED`)
- `payment_status` (enum: `UNPAID`, `PARTIAL`, `PAID`)
- `notes` (text, opsional)
- `created_by`, `confirmed_by`, `cancelled_by` (UUID `users.id`)
- `confirmed_at`, `cancelled_at` (`timestamptz`, nullable)
- `cancellation_reason` (text, nullable)
- `created_at`, `updated_at`, `deleted_at` (soft delete hanya untuk `DRAFT`)

### 2.2. `purchase_items` (Detail Item Pembelian)
- `id` (UUID v4, PK)
- `purchase_id` (UUID, ref -> `purchases.id`)
- `material_id` (UUID, ref -> `materials.id`)
- `uom_id` (UUID, ref -> `uoms.id`)
- `qty` (`numeric(14,4)`)
- `unit_price`, `discount_amount`, `subtotal` (`bigint`, `money.Money`)
- `currency` (`varchar(3)`, default `IDR`)
- `notes` (text, opsional)

### 2.3. `purchase_payments` (Riwayat Pembayaran Hutang)
- `id` (UUID v4, PK)
- `payment_number` (string, unique, e.g. `PAY-PUR-202612-0001`)
- `purchase_id` (UUID, ref -> `purchases.id`)
- `payment_date` (`date`)
- `amount` (`bigint`, `money.Money`, `> 0`)
- `currency` (`varchar(3)`, default `IDR`)
- `payment_method` (enum: `CASH`, `TRANSFER`, `GIRO`, `OTHER`)
- `reference_number` (string, opsional)
- `notes` (text, opsional)
- `created_by` (UUID `users.id`)
- `created_at` (`timestamptz`)

---

## 3. Daftar Endpoint & Permission Guard (`/api/v1/purchases`)

| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/purchases` | `purchase.view` | Daftar pembelian berpaginasi (`search`, `supplier_id`, `status`, `payment_status`, `date_from`, `date_to`). |
| `GET` | `/api/v1/purchases/:id` | `purchase.view` | Detail pembelian beserta `items` dan riwayat `payments`. |
| `POST` | `/api/v1/purchases` | `purchase.create` | Membuat pembelian baru (`DRAFT`, atau langsung `CONFIRMED` jika `auto_confirm: true` — butuh `purchase.confirm`). |
| `PUT` | `/api/v1/purchases/:id` | `purchase.create` | Mengubah header & mengganti batch `items` (hanya untuk status `DRAFT`). |
| `DELETE` | `/api/v1/purchases/:id` | `purchase.create` | Menghapus draft pembelian (hanya untuk status `DRAFT`). |
| `POST` | `/api/v1/purchases/:id/confirm` | `purchase.confirm` | Mengonfirmasi `DRAFT` -> `CONFIRMED` dan memposting `PURCHASE_IN` ke `inventory`. |
| `POST` | `/api/v1/purchases/:id/cancel` | `purchase.cancel` | Membatalkan `CONFIRMED` -> `CANCELLED` dan memposting `PURCHASE_VOID` ke `inventory`. |
| `POST` | `/api/v1/purchases/:id/payments` | `purchase.pay` | Mencatat pembayaran hutang (`UNPAID` -> `PARTIAL` -> `PAID`). |
