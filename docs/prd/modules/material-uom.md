# PRD Modul: UoM & Material (`uom`, `material`)

> **Status Dokumen:** Draft Final (Fase 1)  
> **Referensi Global:** [PRD.md](../PRD.md)  
> **Tujuan:** Mengelola kamus satuan global (*Unit of Measurement*), konversi multi-satuan per varian material, serta katalog master bahan digital printing dengan pola **2 lapis (`products` + `materials`)** dan kolom spesifikasi teknis yang *type-safe*.

---

## 1. Keputusan Desain

### 1.1. Pemisahan Modul di Codebase
- Implementasi di Go dipisah menjadi **2 modul independen**:
  - `internal/modules/uom`: Mengelola kamus satuan global (`uoms`).
  - `internal/modules/material`: Mengelola `categories`, `brands`, `products` (induk), `materials` (varian SKU), dan `material_uom_conversions`.
- Pemisahan ini menjaga batas antar-modul tetap bersih saat `purchase`, `sales`, dan `inventory` mereferensikan `uom` maupun `material`.

### 1.2. Pola Katalog 2 Lapis (`products` + `materials`)
1. **`products` (Induk / Grup Barang)**:
   - Menyimpan atribut bersama untuk sekelompok varian: `name`, `category_id`, `brand_id`, `material_type` (`ROLL`, `SHEET`, `INK`, `CONSUMABLE`), `description`, dan `status`.
   - Memudahkan pengelompokan di UI master data, konsistensi kategori/merek, dan analitik omzet/stok per produk induk.
2. **`materials` (Varian / SKU Fisik di Gudang)**:
   - Menyimpan entitas fisik yang memiliki `sku` unik, `variant_name`, `base_uom_id`, `base_sell_price` (`money.Money`), `min_stock` (*reorder point*), dan spesifikasi teknis.
   - Seluruh modul transaksi (`inventory`, `purchase`, `sales`) berelasi langsung ke `materials.id`.
   - Untuk barang tunggal (tanpa banyak varian), pembuatan `products` dapat langsung menyertakan 1 atau lebih varian `materials` dalam 1 transaksi database (`POST /api/v1/products`).

### 1.3. Spesifikasi Teknis Relasional (Tanpa JSONB)
- Untuk menjamin *type-safety* penuh dari PostgreSQL hingga Go/GORM serta menghindari risiko *schema mismatch* di masa depan, spesifikasi teknis disimpan sebagai **kolom eksplisit (nullable)** pada tabel `materials`, bukan JSONB.
- Validasi kelengkapan atribut dilakukan di layer Usecase berdasarkan `material_type` milik `products` (seluruh kolom spesifikasi bersifat opsional dan divalidasi `> 0` jika diisi agar tetap fleksibel):
  - **`ROLL`**: `width_cm`, `length_m`, `gsm`, `finish`, `color`.
  - **`SHEET`**: `width_cm`, `height_cm`, `thickness_mm`, `gsm`, `finish`, `color`.
  - **`INK`**: `volume_ml`, `color`, `ink_type`, `printhead_type`.
  - **`CONSUMABLE`**: `weight_gr`, `width_cm`, `length_m`, `color` (sesuai kebutuhan item seperti mata ayam, laminating film, lem, lakban).

### 1.4. Arsitektur Multi-Satuan (`uom` & `material_uom_conversions`)
1. **Kamus Satuan Global (`uoms`)**: Master satuan global (`ROLL`, `DUS`, `BOX`, `LEMBAR`, `PACK`, `RIM`, `BOTOL`, `PCS`, dll.).
2. **Satu `base_uom_id` per Varian (`materials`)**: Satuan terkecil penyimpanan stok di gudang (*Stock Ledger* & *Stock Summary*). `base_uom_id` otomatis valid untuk transaksi dengan faktor `1` tanpa perlu didaftarkan di tabel konversi.
3. **Arah Konversi Tunggal**: Semua baris `material_uom_conversions` mengarah ke `base_uom_id` (`1 <uom> = conversion_factor × <base_uom>`) untuk mencegah *circular conversion* dan selisih pembulatan.
4. **Presisi Tinggi (`NUMERIC(14,4)` + `Decimal`)**: `conversion_factor` (serta `qty` & `base_qty` di transaksi dan `min_stock`) menggunakan `NUMERIC(14,4)` di PostgreSQL dan `shopspring/decimal` di Go/API sejak Fase 1. Validasi bilangan bulat di Fase 1 dikontrol melalui `allow_decimal` (`false` by default) agar ekspansi ke desimal di Fase 2 (*slitting*/eceran) bebas *breaking change*.
5. **Proteksi Perubahan (*Change Protection*)**:
   - **Kunci `base_uom_id`**: Tidak dapat diubah setelah material memiliki saldo stok atau riwayat transaksi (`stock_ledger`, `PO`, `SO`).
   - **Snapshot pada Transaksi**: `conversion_factor` di master boleh diubah jika kemasan supplier berubah; seluruh dokumen transaksi (`PO`, `GRN`, `SO`, `DO`) menyimpan *snapshot* (`uom_id`, `qty`, `conversion_factor`, `base_qty`) saat dibuat.
6. **Default Satuan & Harga Multi-Satuan**: Mendukung `is_default_purchase`, `is_default_sales`, serta `sell_price` opsional (`money.Money`, nullable) per satuan konversi.

### 1.5. Kebijakan Visibilitas Data
- Harga beli supplier tidak disimpan atau diekspos pada master `materials` agar staf `SALES` tetap dapat melihat katalog dan stok tersedia tanpa kebocoran harga modal.

---

## 2. Entitas & Aturan Data

### 2.1. `uoms` (Modul `uom`)
- `id` (UUID v4, PK)
- `code` (string, wajib, unik untuk record aktif, uppercase, misal `ROLL`, `DUS`, `LBR`)
- `name` (string, wajib, misal `"Roll"`, `"Dus"`, `"Lembar"`)
- `description` (text, opsional)
- `allow_decimal` (boolean, default `false`)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at` (soft delete)

### 2.2. `categories` (Modul `material`)
- `id` (UUID v4, PK)
- `parent_id` (UUID, FK self-reference ke `categories.id`, opsional/nullable untuk hierarki kategori)
- `code` (string, wajib, unik untuk record aktif, uppercase)
- `name` (string, wajib, misal `"Media Roll"`, `"Sticker Vinyl"`)
- `description` (text, opsional)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at`

### 2.3. `brands` (Modul `material`)
- `id` (UUID v4, PK)
- `code` (string, wajib, unik untuk record aktif, uppercase)
- `name` (string, wajib, misal `"Ritrama"`, `"Oracal"`, `"China"`)
- `description` (text, opsional)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at`

### 2.4. `products` (Modul `material`)
- `id` (UUID v4, PK)
- `code` (string, opsional/unik jika diisi untuk record aktif)
- `name` (string, wajib, misal `"Sticker Vinyl Ritrama"`, `"Tinta Eco-Solvent DX5"`)
- `category_id` (UUID, FK ke `categories.id`, wajib)
- `brand_id` (UUID, FK ke `brands.id`, opsional/nullable)
- `material_type` (enum: `ROLL`, `SHEET`, `INK`, `CONSUMABLE`, wajib — tidak dapat diubah jika sudah memiliki varian dengan transaksi)
- `description` (text, opsional)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at`

### 2.5. `materials` (Varian SKU — Modul `material`)
- `id` (UUID v4, PK)
- `product_id` (UUID, FK ke `products.id`, wajib)
- `sku` (string, wajib, unik untuk record aktif, uppercase, misal `STK-RIT-127G`)
- `variant_name` (string, wajib, misal `"127cm x 50m Glossy"`, `"Cyan 1L"`)
- `base_uom_id` (UUID, FK ke `uoms.id`, wajib — terkunci setelah ada transaksi/stok)
- `base_sell_price` (`BIGINT` / `money.Money`, wajib, `>= 0`)
- `min_stock` (`NUMERIC(14,4)`, wajib, `>= 0`, default `0`)
- **Spesifikasi Teknis (Eksplisit, Nullable)**:
  - `width_cm` (`NUMERIC(10,2)`, nullable)
  - `length_m` (`NUMERIC(10,2)`, nullable)
  - `height_cm` (`NUMERIC(10,2)`, nullable)
  - `thickness_mm` (`NUMERIC(10,2)`, nullable)
  - `gsm` (`INTEGER`, nullable)
  - `finish` (`VARCHAR(50)`, nullable — misal `GLOSSY`, `MATTE`, `BACKLIT`, `FRONTLIT`, `CLEAR`)
  - `volume_ml` (`INTEGER`, nullable)
  - `weight_gr` (`INTEGER`, nullable)
  - `color` (`VARCHAR(50)`, nullable — misal `CYAN`, `MAGENTA`, `YELLOW`, `BLACK`, `WHITE`)
  - `ink_type` (`VARCHAR(50)`, nullable — misal `ECO_SOLVENT`, `UV`, `DTF`, `SUBLIMATION`, `SOLVENT`)
  - `printhead_type` (`VARCHAR(50)`, nullable — misal `DX5`, `I3200`, `XP600`)
- `status` (enum: `ACTIVE`, `INACTIVE`, default `ACTIVE`)
- `created_at`, `updated_at`, `deleted_at`

### 2.6. `material_uom_conversions` (Modul `material`)
- `id` (UUID v4, PK)
- `material_id` (UUID, FK ke `materials.id`, wajib)
- `uom_id` (UUID, FK ke `uoms.id`, wajib — unik per `(material_id, uom_id)` untuk record aktif, dan tidak boleh sama dengan `materials.base_uom_id`)
- `conversion_factor` (`NUMERIC(14,4)`, wajib, `> 0`)
- `sell_price` (`BIGINT` / `money.Money`, opsional/nullable — harga jual khusus untuk satuan ini)
- `is_default_purchase` (boolean, default `false` — maksimal 1 per material)
- `is_default_sales` (boolean, default `false` — maksimal 1 per material)
- `created_at`, `updated_at`, `deleted_at`

---

## 3. Daftar Endpoint & Permission Guard

> **Aturan Route:** Seluruh endpoint `/lookup` wajib didaftarkan **sebelum** `/:id`, terbuka untuk semua user terautentikasi (`Auth` only), hanya mengembalikan record `ACTIVE`, dan bebas data sensitif.

### 3.1. Modul `uom` (`/api/v1/uoms`)

| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/uoms` | `uom.view` | Daftar UoM berpaginasi (`search`, `status`). |
| `GET` | `/api/v1/uoms/lookup` | Authenticated | Daftar ringan UoM `ACTIVE` (`id`, `code`, `name`, `allow_decimal`). |
| `GET` | `/api/v1/uoms/:id` | `uom.view` | Detail UoM. |
| `POST` | `/api/v1/uoms` | `uom.create` | Membuat UoM baru. |
| `PUT` | `/api/v1/uoms/:id` | `uom.update` | Mengubah data UoM. |
| `PATCH` | `/api/v1/uoms/:id/status` | `uom.update` | Mengubah status `ACTIVE`/`INACTIVE`. |
| `DELETE` | `/api/v1/uoms/:id` | `uom.delete` | *Soft delete* UoM (ditolak jika masih dipakai material aktif). |

### 3.2. Modul `material` (`/api/v1/categories`, `/brands`, `/products`, `/materials`)

#### Categories & Brands
| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/categories` | `material.view` | Daftar kategori berpaginasi (`search`, `status`, `parent_id`). |
| `GET` | `/api/v1/categories/lookup` | Authenticated | Daftar ringan kategori `ACTIVE` (`id`, `parent_id`, `code`, `name`). |
| `POST` | `/api/v1/categories` | `material.create` | Membuat kategori baru. |
| `PUT` | `/api/v1/categories/:id` | `material.update` | Mengubah kategori (mencegah *circular parent*). |
| `PATCH` | `/api/v1/categories/:id/status` | `material.update` | Mengubah status `ACTIVE`/`INACTIVE`. |
| `DELETE` | `/api/v1/categories/:id` | `material.delete` | *Soft delete* kategori (ditolak jika masih dipakai produk/sub-kategori aktif). |
| `GET` | `/api/v1/brands` | `material.view` | Daftar merek berpaginasi (`search`, `status`). |
| `GET` | `/api/v1/brands/lookup` | Authenticated | Daftar ringan merek `ACTIVE` (`id`, `code`, `name`). |
| `POST` | `/api/v1/brands` | `material.create` | Membuat merek baru. |
| `PUT` | `/api/v1/brands/:id` | `material.update` | Mengubah merek. |
| `PATCH` | `/api/v1/brands/:id/status` | `material.update` | Mengubah status `ACTIVE`/`INACTIVE`. |
| `DELETE` | `/api/v1/brands/:id` | `material.delete` | *Soft delete* merek (ditolak jika masih dipakai produk aktif). |

#### Products (Induk) & Materials (Varian SKU + Konversi)
| Method | Endpoint | Permission Guard | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/products` | `material.view` | Daftar produk induk berpaginasi (`search`, `category_id`, `brand_id`, `material_type`, `status`). |
| `GET` | `/api/v1/products/lookup` | Authenticated | Daftar ringan produk `ACTIVE` (`id`, `name`, `material_type`). |
| `GET` | `/api/v1/products/:id` | `material.view` | Detail produk induk beserta daftar variannya (`materials`). |
| `POST` | `/api/v1/products` | `material.create` | Membuat produk induk (mendukung pembuatan 1+ varian `materials` sekaligus secara atomik). |
| `PUT` | `/api/v1/products/:id` | `material.update` | Mengubah produk induk. |
| `PATCH` | `/api/v1/products/:id/status` | `material.update` | Mengubah status produk induk. |
| `DELETE` | `/api/v1/products/:id` | `material.delete` | *Soft delete* produk (ditolak jika masih memiliki varian aktif/transaksi). |
| `GET` | `/api/v1/materials` | `material.view` | Daftar varian SKU datar berpaginasi (`search`, `product_id`, `category_id`, `brand_id`, `material_type`, `status`). |
| `GET` | `/api/v1/materials/lookup` | Authenticated | Daftar ringan varian SKU `ACTIVE` (`id`, `sku`, `product_name`, `variant_name`, `base_uom`, `uoms` konversi, `base_sell_price`) untuk combobox PO/SO/Inventory. |
| `GET` | `/api/v1/materials/:id` | `material.view` | Detail varian SKU lengkap beserta spesifikasi teknis & daftar konversi UoM. |
| `POST` | `/api/v1/materials` | `material.create` | Menambah varian SKU baru ke sebuah produk induk. |
| `PUT` | `/api/v1/materials/:id` | `material.update` | Mengubah data varian SKU & spesifikasi (menolak ubah `base_uom_id` jika sudah ada transaksi/stok). |
| `PUT` | `/api/v1/materials/:id/conversions` | `material.update` | Sinkronisasi daftar `material_uom_conversions` milik varian SKU. |
| `PATCH` | `/api/v1/materials/:id/status` | `material.update` | Mengubah status varian SKU. |
| `DELETE` | `/api/v1/materials/:id` | `material.delete` | *Soft delete* varian SKU (ditolak jika masih memiliki stok/riwayat transaksi). |

---

## 4. Acceptance Criteria

1. Kamus `uoms` dapat dikelola dan tersedia pada `/api/v1/uoms/lookup`.
2. Produk induk (`products`) dapat dibuat beserta satu atau banyak varian (`materials`) dalam satu transaksi atomik, dan varian baru dapat ditambahkan kapan saja.
3. Spesifikasi teknis disimpan dalam kolom eksplisit yang *type-safe* dan divalidasi sesuai `material_type` produk induknya.
4. `base_uom_id` pada varian material terkunci setelah material memiliki stok atau riwayat transaksi.
5. `material_uom_conversions` mendukung konversi arah tunggal dengan `NUMERIC(14,4)`/`Decimal`, penanda default purchase/sales, serta `sell_price` opsional; perubahan konversi tidak mengubah data historis transaksi yang telah di-*snapshot*.
6. Seluruh endpoint `/lookup` terdaftar sebelum `/:id` dan hanya mengembalikan record `ACTIVE`.
