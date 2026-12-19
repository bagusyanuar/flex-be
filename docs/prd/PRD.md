# Product Requirements Document (PRD) Global: Flex Inventory

> **Status Dokumen:** Final (Fase 1 Baseline)  
> **Target Pembaca:** Pemilik Bisnis, Tim Produk, Operasional Gudang, Purchasing, Sales, Finance, dan Tim Pengembang sebagai arah besar pembangunan sistem **Flex Inventory**.

---

## 1. Visi & Latar Belakang Produk

**Flex** adalah sistem manajemen inventori dan operasional distribusi (*Supply & Inventory Management*) yang dirancang khusus untuk **supplier bahan digital printing** (media roll, lembaran/board, tinta, dan *consumables*).

### Masalah di Lapangan yang Ingin Diselesaikan
1. **Stok Fisik vs Catatan Sering Selisih**: Barang keluar-masuk gudang (penerimaan dari supplier, pengiriman ke percetakan, barang rusak/retur) masih dicatat manual atau terpisah di spreadsheet, sehingga stok aktual sulit dipantau *real-time*.
2. **Variasi Satuan & Spesifikasi Bahan Percetakan**: Bahan digital printing memiliki spesifikasi teknis yang khas (lebar roll, panjang, gramatur/ketebalan, *finishing* glossy/matte) serta perbedaan satuan beli vs satuan simpan/jual.
3. **Proses Pembelian & Pengiriman B2B Tidak Terintegrasi**: Alur dari *Purchase Order* (PO) → Penerimaan Barang (GRN) dan *Sales Order* (SO) → Surat Jalan (DO) → *Invoice* sering terputus, sehingga status barang *on-order*, *reserved*, atau sudah dikirim sulit dilacak.
4. **Kebocoran Akses Data Sensitif**: Staf gudang atau sales membutuhkan daftar material/customer untuk operasional harian, tetapi tidak seharusnya melihat harga beli supplier atau data sensitif karyawan.

### Arah Solusi Produk
Flex dibangun secara bertahap agar **cepat dipakai di operasional gudang & distribusi (Fase 1)** dengan pondasi data yang presisi, audit trail yang ketat (*immutable stock ledger*), dan siap berkembang menuju fitur lanjutan seperti HPP/Costing, pemotongan roll (*slitting*), pelacakan *batch/expired* tinta, hingga multi-gudang.

---

## 2. Peta Jalan Pengembangan (Product Roadmap)

| Fase | Fokus Utama | Skala Operasional | Hasil yang Dirasakan Pengguna |
| :--- | :--- | :--- | :--- |
| **Fase 1 (Fokus Saat Ini)** | **Core Inventory, Purchasing & B2B Sales** | **1 Gudang (Single-Tenant)** | Operasional gudang, purchasing, dan penjualan B2B (`SO → Surat Jalan → Invoice`) berjalan terintegrasi dengan kartu stok *real-time*, *stock opname*, dan kontrol hak akses (RBAC). |
| **Fase 2** | **Costing (HPP), Roll Cutting, Batch Tinta & Kredit B2B** | **1 Gudang (Single-Tenant)** | Perhitungan HPP & margin keuntungan, pemotongan/konversi roll (*slitting* & ecer meteran), pelacakan *batch/lot & expired date* tinta, serta kontrol limit kredit & umur piutang/hutang (AR/AP). |
| **Fase 3** | **Ekspansi Multi-Gudang & Multi-Cabang** | **Multi-Gudang / Grup Usaha** | Pengelolaan beberapa gudang/cabang dari satu sistem terpusat, transfer stok antar gudang, dan konsolidasi laporan lintas cabang. |

---

## 3. Pengguna Utama & Perannya (Fase 1)

1. **Pemilik Bisnis / Admin (`OWNER` / `ADMIN`)**
   - Mengelola konfigurasi sistem, data master (material, satuan, supplier, customer), hak akses pengguna, serta memantau seluruh laporan operasional.
2. **Manajer Operasional / Supervisor (`MANAGER` / `SUPERVISOR`)**
   - Menyetujui *Purchase Order* (PO), memverifikasi dan menyetujui hasil *Stock Opname* serta *Stock Adjustment*, dan mengawasi kinerja supplier.
3. **Staf Gudang (`WAREHOUSE`)**
   - Mencatat penerimaan barang dari supplier (*Goods Receipt Note* / GRN), melakukan penyiapan barang (*picking*), menerbitkan/mengonfirmasi pengiriman pada Surat Jalan (DO), dan melakukan *Stock Opname*.
4. **Staf Penjualan (`SALES`)**
   - Mengelola data customer B2B (percetakan/advertising/reseller), membuat *Sales Order* (SO), dan mengecek ketersediaan stok (*available stock*) tanpa melihat harga beli supplier.
5. **Staf Keuangan (`FINANCE`)**
   - Menerbitkan dan mengelola *Invoice* penjualan berdasarkan Surat Jalan/SO, mencatat penerimaan pembayaran customer, serta mengelola tagihan supplier.

---

## 4. Klasifikasi Produk & Satuan (Digital Printing Domain)

Flex mengelompokkan material digital printing ke dalam 3 tipe utama:
1. **Roll Media**
   - Contoh: Flexi (Korea/China/Jerman), Vinyl, Sticker (Ritrama, Oracal, dll.), Albatros, Luster, One Way Vision, Banner/Textile.
   - Atribut khas: Lebar (cm/m), Panjang per roll (m), Gramatur/Ketebalan (gsm/micron), *Finishing* (Glossy/Matte/Backlit/Frontlit).
2. **Sheet / Board Media**
   - Contoh: Akrilik, PVC Board, Impraboard, Sticker A3+, Art Paper/Carton.
   - Atribut khas: Ukuran lembar (cm × cm), Ketebalan (mm), isi per pack/rim.
3. **Ink & Consumables**
   - Contoh: Tinta (Eco-Solvent, UV, DTF, Sublimasi, Solvent), Cleaning Solution, Laminating Film, Mata Ayam/Eyelet, Lem, Lakban.
   - Atribut khas: Volume/berat (ml/liter/gram), warna (CMYK/W/Lc/Lm), tipe printhead/mesin.

> **Catatan Satuan (UoM) Fase 1:**  
> Setiap material memiliki satuan dasar (*base UoM*, misal `Roll`, `Lembar`, `Pack`, `Botol`, `Pcs`) dan mendukung konversi satuan beli/jual standar (misal `1 Dus = 10 Roll`, `1 Box = 20 Botol`). Pemecahan/pemotongan roll fisik (*slitting* & eceran per meter) dijadwalkan pada **Fase 2**.

---

## 5. Ruang Lingkup Fitur Fase 1

### 5.1. Autentikasi & Manajemen Pengguna (`auth`, `user`)
- Login aman menggunakan email/username dan password.
- Pengelolaan pengguna, status aktif/non-aktif, dan pembatasan akses berbasis peran (RBAC).
- Pemisahan endpoint administratif vs endpoint *lookup* ringan untuk kebutuhan *dropdown* operasional UI tanpa kebocoran data sensitif.

### 5.2. Master Data (`material`, `uom`, `supplier`, `customer`)
- **Kategori & Brand**: Pengelompokan hierarki kategori dan merek bahan digital printing.
- **Katalog Material & Varian**: SKU, nama, tipe material (*Roll / Sheet / Ink & Consumable*), spesifikasi teknis (lebar, panjang, gramatur, warna, finishing), stok minimum (*reorder point*), dan harga jual standar.
- **Satuan (UoM) & Konversi**: Definisi satuan dan rasio konversi antar satuan per material.
- **Supplier**: Profil supplier/importir, kontak PIC, termin pembayaran standar, dan daftar material yang dipasok.
- **Customer (B2B)**: Profil percetakan/reseller/advertising, alamat pengiriman, kontak PIC, dan termin pembayaran. *(Fase 1 fokus pada transaksi B2B; tidak melayani transaksi kasir/walk-in).*

### 5.3. Pembelian / Purchasing (`purchase`)
- **Purchase Order (PO)**: Pembuatan PO ke supplier dengan status alur (`DRAFT → SUBMITTED/APPROVED → PARTIAL_RECEIVED / RECEIVED → CANCELLED`).
- **Goods Receipt Note (GRN / Penerimaan Barang)**: Pencatatan barang masuk berdasarkan PO (mendukung penerimaan bertahap/parsial). Saat GRN dikonfirmasi, stok otomatis bertambah ke *Stock Ledger*.

### 5.4. Manajemen Inventori (`inventory`)
- **Stock Summary & Available Stock**: Pemantauan stok fisik (*on-hand*), stok terpesan untuk SO (*reserved*), dan stok siap jual (*available = on-hand - reserved*).
- **Immutable Stock Ledger (Kartu Stok)**: Setiap perubahan stok (GRN masuk, DO keluar, *Stock Adjustment*, *Opname*) tercatat sebagai baris riwayat permanen yang tidak dapat diubah/dihapus.
- **Stock Adjustment & Stock Opname**: Penyesuaian stok rusak/hilang dan penghitungan fisik berkala (*opname*) dengan mekanisme persetujuan (*approval*) oleh Manager/Supervisor.
- **Low Stock Alert**: Penandaan otomatis untuk material yang menyentuh batas minimum stok.

### 5.5. Penjualan & Pengiriman B2B (`sales`)
Alur penjualan Fase 1 menggunakan standar distribusi B2B:
- **Sales Order (SO)**: Pencatatan pesanan dari customer B2B (`DRAFT → CONFIRMED → PARTIAL_DELIVERED / DELIVERED → CANCELLED`). Konfirmasi SO otomatis mengalokasikan (*reserve*) stok.
- **Delivery Order (DO / Surat Jalan)**: Dokumen pengiriman barang ke customer berdasarkan SO (mendukung pengiriman parsial). Saat DO dikirim/dikonfirmasi, stok fisik (*on-hand*) dan alokasi (*reserved*) otomatis berkurang.
- **Invoice & Pembayaran Dasar**: Penerbitan tagihan berdasarkan SO/DO serta pencatatan status pembayaran (*Unpaid / Partial / Paid*).

---

## 6. Ruang Lingkup Fase 2 (Out of Scope di Fase 1)
Fitur-fitur berikut sengaja ditunda ke Fase 2 agar Fase 1 cepat stabil dan digunakan:
1. **HPP & Costing**: Perhitungan HPP (*Moving Average* / *FIFO*), valuasi nilai persediaan, dan laporan margin keuntungan.
2. **Roll Cutting / Slitting & Eceran**: Pemotongan roll besar menjadi beberapa ukuran lebar atau penjualan eceran per meter lari / m².
3. **Batch/Lot & Expired Date**: Pelacakan nomor batch dan tanggal kedaluwarsa khusus tinta dan bahan kimia.
4. **Kredit Limit & Aging AR/AP**: Pemblokiran otomatis SO jika melebihi limit kredit customer, serta laporan umur piutang/hutang.

---

## 7. Indeks Breakdown Modul (`docs/prd/modules/`)

Setiap modul pada Fase 1 akan memiliki dokumen PRD detail di `docs/prd/modules/` yang mencakup *user stories*, aturan bisnis, skema alur status, dan *acceptance criteria*:

| Urutan | Modul | Lokasi Dokumen | Status | Fokus Utama |
| :---: | :--- | :--- | :---: | :--- |
| 1 | `auth` & `user` | [auth-user.md](modules/auth-user.md) | Selesai | Autentikasi JWT (`username` + `HttpOnly` cookie), Manajemen User, Reset Password & Lookup |
| 1b | `rbac` | [rbac.md](modules/rbac.md) | Selesai | Multi-Role (`user_roles`), Permission Checklist (`role_permissions`), & Bypass `ADMINISTRATOR` |
| 2 | `uom` & `material` | [material-uom.md](modules/material-uom.md) | Selesai | Kategori, Brand, Spesifikasi Bahan Printing, UoM & Konversi |
| 3 | `supplier` | [supplier.md](modules/supplier.md) | Selesai | Data Master Supplier (Minimalis) |
| 3b | `customer` | [customer.md](modules/customer.md) | Selesai | Data Master Customer B2B (Minimalis) |
| 4 | `inventory` | `docs/prd/modules/inventory.md` | **Berikutnya** | Stock Ledger, On-Hand/Reserved, Adjustment, Opname |
| 5 | `purchase` | `docs/prd/modules/purchase.md` | Belum Dimulai | Purchase Order (PO) & Goods Receipt Note (GRN) |
| 6 | `sales` | `docs/prd/modules/sales.md` | Belum Dimulai | Sales Order (SO), Surat Jalan (DO), & Invoice B2B |

> **Catatan Progres Tambahan:** Dokumentasi API interaktif (**Modular OpenAPI + Embedded Swagger UI** di `/docs` & `/docs/versions.json`) sudah aktif untuk seluruh modul yang selesai (`auth`, `user`, `rbac`, `uom`, `material`, `supplier`, `customer`).
