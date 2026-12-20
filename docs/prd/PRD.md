# Product Requirements Document (PRD) Global: Flex Inventory

> **Status Dokumen:** Final (Fase 1 Baseline)  
> **Target Pembaca:** Pemilik Bisnis, Tim Produk, Operasional Gudang, Purchasing, Sales, Finance, dan Tim Pengembang sebagai arah besar pembangunan sistem **Flex Inventory**.

---

## 1. Visi & Latar Belakang Produk

**Flex** adalah sistem manajemen inventori dan operasional distribusi (*Supply & Inventory Management*) yang dirancang khusus untuk **supplier bahan digital printing** (media roll, lembaran/board, tinta, dan *consumables*).

### Masalah di Lapangan yang Ingin Diselesaikan
1. **Stok Fisik vs Catatan Sering Selisih**: Barang keluar-masuk gudang (penerimaan dari supplier, pengiriman ke percetakan, barang rusak/retur) masih dicatat manual atau terpisah di spreadsheet, sehingga stok aktual sulit dipantau *real-time*.
2. **Variasi Satuan & Spesifikasi Bahan Percetakan**: Bahan digital printing memiliki spesifikasi teknis yang khas (lebar roll, panjang, gramatur/ketebalan, *finishing* glossy/matte) serta perbedaan satuan beli vs satuan simpan/jual.
3. **Proses Pembelian, Penjualan & Hutang-Piutang Tidak Terintegrasi**: Transaksi pembelian dari supplier, penjualan ke customer B2B, mutasi stok gudang, serta status pelunasan hutang-piutang (`UNPAID / PARTIAL / PAID`) sering dicatat terpisah sehingga rawan selisih stok maupun tagihan terlewat.
4. **Kebocoran Akses Data Sensitif**: Staf gudang atau sales membutuhkan daftar material/customer untuk operasional harian, tetapi tidak seharusnya melihat harga beli supplier atau data sensitif karyawan.

### Arah Solusi Produk
Flex dibangun secara bertahap agar **cepat dipakai di operasional gudang & distribusi (Fase 1)** dengan pondasi data yang presisi, audit trail yang ketat (*immutable stock ledger*), dan siap berkembang menuju fitur lanjutan seperti HPP/Costing, pemotongan roll (*slitting*), pelacakan *batch/expired* tinta, hingga multi-gudang.

---

## 2. Peta Jalan Pengembangan (Product Roadmap)

| Fase | Fokus Utama | Skala Operasional | Hasil yang Dirasakan Pengguna |
| :--- | :--- | :--- | :--- |
| **Fase 1 (Fokus Saat Ini)** | **Core Inventory, Direct Purchasing & B2B Sales** | **1 Gudang (Single-Tenant)** | Operasional gudang, pembelian langsung masuk stok, penjualan B2B langsung potong stok, pencatatan hutang-piutang (`UNPAID / PARTIAL / PAID`), kartu stok *real-time*, *stock opname*, dan kontrol hak akses (RBAC). |
| **Fase 2** | **Costing (HPP), Roll Cutting, Batch Tinta & Kredit B2B** | **1 Gudang (Single-Tenant)** | Perhitungan HPP & margin keuntungan, pemotongan/konversi roll (*slitting* & ecer meteran), pelacakan *batch/lot & expired date* tinta, serta kontrol limit kredit & umur piutang/hutang (AR/AP). |
| **Fase 3** | **Ekspansi Multi-Gudang & Multi-Cabang** | **Multi-Gudang / Grup Usaha** | Pengelolaan beberapa gudang/cabang dari satu sistem terpusat, transfer stok antar gudang, dan konsolidasi laporan lintas cabang. |

---

## 3. Pengguna Utama & Perannya (Fase 1)

1. **Pemilik Bisnis / Admin (`OWNER` / `ADMIN`)**
   - Mengelola konfigurasi sistem, data master (material, satuan, supplier, customer), hak akses pengguna, serta memantau seluruh laporan operasional.
2. **Manajer Operasional / Supervisor (`MANAGER` / `SUPERVISOR`)**
   - Memverifikasi dan menyetujui hasil *Stock Opname* serta *Stock Adjustment*, memantau pembatalan transaksi, dan mengawasi kinerja supplier.
3. **Staf Gudang (`WAREHOUSE`)**
   - Memantau stok fisik gudang, menyiapkan barang, mencatat *Stock Adjustment* dan *Stock Opname*.
4. **Staf Penjualan (`SALES`)**
   - Mengelola data customer B2B (percetakan/advertising/reseller), membuat transaksi penjualan (*Sales*), dan mengecek ketersediaan stok (*on-hand*) tanpa melihat harga beli supplier.
5. **Staf Keuangan (`FINANCE`)**
   - Mengelola tagihan serta mencatat pembayaran piutang customer dan hutang supplier (`UNPAID / PARTIAL / PAID`) beserta pemantauan jatuh tempo.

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
- **Direct Purchase (Pembelian Langsung Masuk Stok)**: Pencatatan pembelian barang dari supplier (daftar material, qty, UoM beli, harga beli, diskon/pajak, dan tanggal jatuh tempo). Saat transaksi pembelian dikonfirmasi (`COMPLETED`), sistem otomatis mengonversi qty ke *base UoM* dan menambah stok ke *Stock Ledger*.
- **Pembayaran Hutang Supplier (AP)**: Pelacakan status pembayaran hutang (`UNPAID → PARTIAL → PAID`), nominal terbayar (`paid_amount`), sisa hutang (`remaining_amount`), serta riwayat cicilan/pelunasan pembayaran ke supplier.

### 5.4. Manajemen Inventori (`inventory`)
- **Stock Balance (`qty_on_hand`)**: Pemantauan stok fisik aktual (*on-hand*) per material dalam satuan dasar (*base UoM*).
- **Immutable Stock Ledger (Kartu Stok)**: Setiap perubahan stok (Pembelian masuk, Penjualan keluar, *Stock Adjustment*, *Opname*, serta pembatalan/void transaksi) tercatat sebagai baris riwayat permanen yang tidak dapat diubah/dihapus.
- **Stock Adjustment & Stock Opname**: Penyesuaian stok rusak/hilang dan penghitungan fisik berkala (*opname*) dengan mekanisme persetujuan (*approval*) oleh Manager/Supervisor.
- **Low Stock Alert**: Penandaan otomatis untuk material yang menyentuh batas minimum stok (`min_stock`).

### 5.5. Penjualan B2B (`sales`)
Alur penjualan Fase 1 menggunakan pendekatan langsung (*direct sales*) agar operasional cepat:
- **Direct Sales (Penjualan Langsung Potong Stok)**: Pencatatan transaksi penjualan ke customer B2B (daftar material, qty, UoM jual, harga jual, diskon/pajak, dan tanggal jatuh tempo). Saat transaksi dikonfirmasi (`COMPLETED`), sistem otomatis memvalidasi kecukupan stok, mengonversi qty ke *base UoM*, dan memotong stok fisik (*on-hand*) dari *Stock Ledger* dalam satu transaksi database.
- **Pembayaran Piutang Customer (AR)**: Pelacakan status pembayaran piutang (`UNPAID → PARTIAL → PAID`), nominal terbayar (`paid_amount`), sisa piutang (`remaining_amount`), serta riwayat penerimaan pembayaran dari customer.

---

## 6. Ruang Lingkup Fase 2 (Out of Scope di Fase 1)
Fitur-fitur berikut sengaja ditunda ke Fase 2 agar Fase 1 cepat stabil dan digunakan:
1. **HPP & Costing**: Perhitungan HPP (*Moving Average* / *FIFO*), valuasi nilai persediaan, dan laporan margin keuntungan.
2. **Roll Cutting / Slitting & Eceran**: Pemotongan roll besar menjadi beberapa ukuran lebar atau penjualan eceran per meter lari / m².
3. **Batch/Lot & Expired Date**: Pelacakan nomor batch dan tanggal kedaluwarsa khusus tinta dan bahan kimia.
4. **Kredit Limit & Aging AR/AP**: Pemblokiran otomatis penjualan jika melebihi limit kredit customer, serta laporan umur piutang/hutang.
5. **Alur Dokumen Bertahap (PO → GRN & SO → DO → Reserved Stock)**: Pemisahan dokumen pemesanan, penerimaan/pengiriman parsial, dan *stock reservation* jika skala operasional membutuhkan jeda pengiriman.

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
| 4 | `inventory` | [inventory.md](modules/inventory.md) | Selesai | Stock Balance (`on_hand`), Immutable Stock Ledger, Adjustment, Opname |
| 5 | `purchase` | `docs/prd/modules/purchase.md` | **Berikutnya** | Direct Purchase (Auto Stock-In) & Pembayaran Hutang (`UNPAID/PARTIAL/PAID`) |
| 6 | `sales` | `docs/prd/modules/sales.md` | Belum Dimulai | Direct Sales (Auto Stock-Out) & Pembayaran Piutang (`UNPAID/PARTIAL/PAID`) |

> **Catatan Progres Tambahan:** Dokumentasi API interaktif (**Modular OpenAPI + Embedded Swagger UI** di `/docs` & `/docs/versions.json`) sudah aktif untuk seluruh modul yang selesai (`auth`, `user`, `rbac`, `uom`, `material`, `supplier`, `customer`).
