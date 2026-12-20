# PRD Modul: Sales (`sales`)

> **Status Dokumen:** Draft Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengelola transaksi penjualan langsung (*direct sales*) ke customer B2B maupun pembeli lepas (*free-text*) yang otomatis memotong stok fisik di modul `inventory`, serta melacak piutang (`UNPAID`, `PARTIAL`, `PAID`) dan riwayat pembayaran.

---

## 1. Keputusan Desain

1. **Alur Direct Sales dengan Draft ("Keranjang")**:
   - Status transaksi: `DRAFT → CONFIRMED → CANCELLED`.
   - **`DRAFT`**: Berfungsi sebagai keranjang/simpan sementara di database. Item dikirim secara **batch** (`POST /sales` & `PUT /sales/:id`) dan bebas diubah/dihapus sebelum dikonfirmasi. Tidak memotong stok maupun mencatat piutang.
   - **`CONFIRMED`**: Dalam 1 transaksi database (`trx.Manager`), sistem memanggil `inventory` (`RecordMovements` → `SALES_OUT`) sehingga stok fisik berkurang sesuai konversi UoM jual ke `base_uom`. Jika stok salah satu item tidak mencukupi, seluruh transaksi ditolak (`409 Conflict`).
   - Mendukung opsi `auto_confirm: true` pada `POST /sales` agar user dapat langsung memposting penjualan dalam 1 request tanpa tahap draft.
   - **`CANCELLED` (Void)**: Mengembalikan stok melalui `SALES_VOID` di `inventory`. Pembatalan ditolak jika transaksi sudah memiliki pembayaran masuk (`paid_amount > 0`).
2. **Customer Terdaftar atau Free-Text**:
   - `customer_id` bersifat **opsional/nullable**.
   - Jika `customer_id` diisi → validasi customer ada & `ACTIVE`, lalu simpan *snapshot* namanya ke `customer_name`.
   - Jika `customer_id` kosong → wajib mengisi `customer_name` *free-text* (misal untuk pembeli lepas/walk-in).
3. **Harga Jual, Diskon Ganda Opsional & Tanpa Pajak di Fase 1**:
   - `unit_price` per item dikirim eksplisit dari FE (default diambil dari `materials.base_sell_price` / `material_uom_conversions.sell_price`, dapat disesuaikan untuk negosiasi B2B).
   - Diskon opsional tersedia per item (`sales_items.discount_amount`) dan global 1 nota (`sales.discount_amount`), default `0`.
   - Pajak (`tax_amount`) ditunda dari Fase 1 (konsisten dengan `purchase`).
   - Seluruh nominal uang menggunakan `money.Money` (`BIGINT` minor units, IDR) dan kuantitas menggunakan `decimal.Decimal` (`NUMERIC(14,4)`).
4. **Pelacakan Piutang Customer (`UNPAID / PARTIAL / PAID`)**:
   - Header `sales` menyimpan `paid_amount` dan `remaining_amount` (`total_amount - paid_amount`).
   - `payment_status` dihitung otomatis (`UNPAID`, `PARTIAL`, `PAID`).
   - Pembayaran dicatat di `sales_payments` (*append-only*, di-order `payment_date ASC, created_at ASC`) dengan validasi `0 < amount <= remaining_amount` di bawah *row lock* `SELECT ... FOR UPDATE`.
5. **Nomor Dokumen Aman Konkurensi**:
   - Nomor penjualan (`SLS-YYYYMM-XXXX`) dan nomor pembayaran (`PAY-SLS-YYYYMM-XXXX`) menggunakan *retry* terhadap *unique constraint* saat terjadi konkurensi.

---

## 2. Entitas & Struktur Data

### 2.1. `sales` (Header Penjualan)
- `id` (UUID v4, PK)
- `sales_number` (string, unique, e.g. `SLS-202612-0001`)
- `customer_id` (UUID, opsional/nullable, ref -> `customers.id`)
- `customer_name` (string, wajib, max 150 — *snapshot* customer terdaftar atau *free-text*)
- `sales_date` (`date`)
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

### 2.2. `sales_items` (Detail Item Penjualan)
- `id` (UUID v4, PK)
- `sales_id` (UUID, ref -> `sales.id`)
- `material_id` (UUID, ref -> `materials.id`)
- `uom_id` (UUID, ref -> `uoms.id`)
- `qty` (`numeric(14,4)`)
- `unit_price`, `discount_amount`, `subtotal` (`bigint`, `money.Money`)
- `currency` (`varchar(3)`, default `IDR`)
- `notes` (text, opsional)

### 2.3. `sales_payments` (Riwayat Pembayaran Piutang)
- `id` (UUID v4, PK)
- `payment_number` (string, unique, e.g. `PAY-SLS-202612-0001`)
- `sales_id` (UUID, ref -> `sales.id`)
- `payment_date` (`date`)
- `amount` (`bigint`, `money.Money`, `> 0`)
- `currency` (`varchar(3)`, default `IDR`)
- `payment_method` (enum: `CASH`, `TRANSFER`, `GIRO`, `OTHER`)
- `reference_number` (string, opsional)
- `notes` (text, opsional)
- `created_by` (UUID `users.id`)
- `created_at` (`timestamptz`)

---

## 3. Daftar Endpoint & Permission Guard (`/api/v1/sales`)

| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/sales` | `sales.view` | Daftar penjualan berpaginasi (`search`, `customer_id`, `status`, `payment_status`, `date_from`, `date_to`). |
| `GET` | `/api/v1/sales/:id` | `sales.view` | Detail penjualan beserta `items` dan riwayat `payments`. |
| `POST` | `/api/v1/sales` | `sales.create` | Membuat penjualan baru (`DRAFT`, atau langsung `CONFIRMED` jika `auto_confirm: true` — butuh `sales.confirm`). |
| `PUT` | `/api/v1/sales/:id` | `sales.create` | Mengubah header & mengganti batch `items` (hanya untuk status `DRAFT`). |
| `DELETE` | `/api/v1/sales/:id` | `sales.create` | Menghapus draft penjualan (hanya untuk status `DRAFT`). |
| `POST` | `/api/v1/sales/:id/confirm` | `sales.confirm` | Mengonfirmasi `DRAFT` -> `CONFIRMED` dan memposting `SALES_OUT` ke `inventory`. |
| `POST` | `/api/v1/sales/:id/cancel` | `sales.cancel` | Membatalkan `CONFIRMED` -> `CANCELLED` dan memposting `SALES_VOID` ke `inventory`. |
| `POST` | `/api/v1/sales/:id/payments` | `sales.pay` | Mencatat pembayaran piutang (`UNPAID` -> `PARTIAL` -> `PAID`). |
