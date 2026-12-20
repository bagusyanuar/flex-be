# PRD Modul: Inventory (`inventory`)

> **Status Dokumen:** Draft Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengelola saldo stok fisik (*on-hand*), kartu stok permanen (*immutable stock ledger*), penyesuaian stok (*stock adjustment*), dan perhitungan fisik (*stock opname*) dengan dukungan multi-satuan (*multi-UoM*).

---

## 1. Keputusan Desain

1. **Normalisasi ke `base_uom`**:
   - Seluruh saldo stok (`stocks.qty_on_hand`) disimpan dalam **`base_uom_id`** milik masing-masing `material` menggunakan presisi `NUMERIC(14,4)` (`shopspring/decimal`).
   - Tidak ada saldo terpisah per satuan alternatif (`DUS`, `BOX`, dll.). Konversi dilakukan otomatis menggunakan `material_uom_conversions.conversion_factor`.
2. **Immutable Stock Ledger + Snapshot Konversi**:
   - Tabel `stock_ledgers` bersifat *append-only* (tidak pernah di-`UPDATE` atau `DELETE`).
   - Setiap entri mencatat baik **input asli transaksi** (`uom_id`, `qty_input`, dan *snapshot* `conversion_factor` saat transaksi) maupun **dampak ternormalisasi** dalam `base_uom` (`base_uom_id`, `qty_change`, `balance_before`, `balance_after`).
3. **Strict Non-Negative Stock & Concurrency Safety**:
   - Stok **tidak boleh minus**. Mutasi keluar (`SALES_OUT`, `ADJUSTMENT_OUT`, `PURCHASE_VOID`) wajib ditolak jika `qty_on_hand < qty_needed`.
   - Seluruh mutasi stok berjalan di dalam transaksi database (`trx.Manager`) dengan *row-level lock* **`SELECT ... FOR UPDATE`** pada `stocks` (diurutkan berdasarkan `material_id` untuk mencegah *deadlock* pada transaksi multi-item).
4. **Validasi `allow_decimal`**:
   - Jika `uom.allow_decimal = false`, input qty pecahan ditolak di layer *usecase*.
5. **Approval Workflow untuk Adjustment & Opname**:
   - `stock_adjustments` menggunakan alur `DRAFT → APPROVED / REJECTED`.
   - `stock_opnames` menggunakan alur `DRAFT → SUBMITTED → APPROVED / REJECTED`.
   - Mutasi ke `stocks` dan `stock_ledgers` **hanya terjadi saat status `APPROVED`**.
6. **Auto-Reverse untuk Pembatalan Transaksi (Void)**:
   - Pembatalan Pembelian (`PURCHASE_VOID`) atau Penjualan (`SALES_VOID`) dilakukan dengan menambah baris mutasi baru di `stock_ledgers`, bukan menghapus/mengedit baris lama.
7. **Kontrak Lintas Modul (`purchase` & `sales`)**:
   - Modul `purchase` dan `sales` tidak boleh mengubah tabel `stocks` atau `stock_ledgers` secara langsung; keduanya memanggil interface/service `inventory` di dalam transaksi DB yang sama.

---

## 2. Entitas & Struktur Data

### 2.1. `stocks` (Saldo Stok Aktual)
- `id` (UUID v4, PK)
- `material_id` (UUID, unique, ref -> `materials.id`)
- `qty_on_hand` (`numeric(14,4)`, default `0`)
- `updated_at` (`timestamptz`)

### 2.2. `stock_ledgers` (Kartu Stok *Immutable*)
- `id` (UUID v4, PK)
- `material_id` (UUID, ref -> `materials.id`)
- `movement_type` (enum: `PURCHASE_IN`, `PURCHASE_VOID`, `SALES_OUT`, `SALES_VOID`, `ADJUSTMENT_IN`, `ADJUSTMENT_OUT`, `OPNAME`)
- `reference_type` (enum: `PURCHASE`, `SALES`, `ADJUSTMENT`, `OPNAME`)
- `reference_id` (UUID dokumen sumber)
- `reference_number` (string, e.g. `PUR-202612-0001` untuk keterbacaan tanpa join silang modul)
- `uom_id` (UUID satuan input transaksi)
- `qty_input` (`numeric(14,4)`, selalu positif)
- `conversion_factor` (`numeric(14,4)`, *snapshot* rasio ke `base_uom`)
- `base_uom_id` (UUID satuan dasar material)
- `qty_change` (`numeric(14,4)`, *signed*: positif untuk masuk, negatif untuk keluar)
- `balance_before` (`numeric(14,4)`)
- `balance_after` (`numeric(14,4)`)
- `notes` (text, opsional)
- `created_by` (UUID `users.id`)
- `created_at` (`timestamptz`)

### 2.3. `stock_adjustments` (Penyesuaian Stok Manual)
- `id` (UUID v4, PK)
- `adjustment_number` (string, unique, e.g. `ADJ-202612-0001`)
- `material_id` (UUID)
- `direction` (enum: `IN`, `OUT`)
- `uom_id` (UUID)
- `qty_input` (`numeric(14,4)`)
- `reason` (string, e.g. `DAMAGED`, `EXPIRED`, `LOST`, `FOUND`, `OTHER`)
- `notes` (text, opsional)
- `status` (enum: `DRAFT`, `APPROVED`, `REJECTED`)
- `created_by`, `approved_by` (UUID, nullable), `approved_at` (`timestamptz`, nullable)
- `created_at`, `updated_at`

### 2.4. `stock_opnames` & `stock_opname_items` (Stock Opname)
- **`stock_opnames`**:
  - `id` (UUID v4, PK), `opname_number` (string, unique, e.g. `OPN-202612-0001`)
  - `opname_date` (`date`), `notes` (text, opsional)
  - `status` (enum: `DRAFT`, `SUBMITTED`, `APPROVED`, `REJECTED`)
  - `created_by`, `submitted_by`, `submitted_at`, `approved_by`, `approved_at`
  - `created_at`, `updated_at`
- **`stock_opname_items`**:
  - `id` (UUID v4, PK), `opname_id` (UUID, ref -> `stock_opnames.id`)
  - `material_id` (UUID)
  - `system_qty` (`numeric(14,4)`, *snapshot* `qty_on_hand` dalam `base_uom`)
  - `physical_qty` (`numeric(14,4)`, hasil hitung fisik dalam `base_uom`)
  - `diff_qty` (`numeric(14,4)`, `physical_qty - system_qty`)
  - `notes` (text, opsional)

---

## 3. Daftar Endpoint & Permission Guard (`/api/v1/inventory`)

| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/inventory/stocks` | `inventory.view` | Daftar saldo stok per material (`search`, `low_stock_only`, `category_id`, `brand_id`). |
| `GET` | `/api/v1/inventory/stocks/:material_id` | `inventory.view` | Detail saldo stok satu material beserta info *base UoM* & konversi. |
| `GET` | `/api/v1/inventory/ledgers` | `inventory.view` | Kartu stok (*immutable ledger*) dengan filter `material_id`, `movement_type`, `date_from`, `date_to`. |
| `GET` | `/api/v1/inventory/adjustments` | `inventory.view` | Daftar pengajuan *stock adjustment*. |
| `POST` | `/api/v1/inventory/adjustments` | `inventory.adjust` | Membuat *draft stock adjustment*. |
| `POST` | `/api/v1/inventory/adjustments/:id/approve` | `inventory.approve` | Menyetujui adjustment & memposting mutasi ke stok/ledger. |
| `POST` | `/api/v1/inventory/adjustments/:id/reject` | `inventory.approve` | Menolak *draft adjustment*. |
| `GET` | `/api/v1/inventory/opnames` | `inventory.view` | Daftar sesi *stock opname*. |
| `GET` | `/api/v1/inventory/opnames/:id` | `inventory.view` | Detail sesi *stock opname* beserta item-itemnya. |
| `POST` | `/api/v1/inventory/opnames` | `inventory.opname` | Membuat *draft stock opname* (memuat snapshot `system_qty`). |
| `PUT` | `/api/v1/inventory/opnames/:id` | `inventory.opname` | Mengisi/update `physical_qty` pada draft opname. |
| `POST` | `/api/v1/inventory/opnames/:id/submit` | `inventory.opname` | Submit opname untuk direview Manager/Supervisor. |
| `POST` | `/api/v1/inventory/opnames/:id/approve` | `inventory.approve` | Menyetujui opname & memposting selisih ke stok/ledger. |
| `POST` | `/api/v1/inventory/opnames/:id/reject` | `inventory.approve` | Menolak opname. |
