# Database Schema Documentation (Phase 1 — Single-Tenant)

Direktori ini berisi dokumentasi skema tabel PostgreSQL untuk **Flex Inventory** dalam format **DBML** (*Database Markup Language*), diorganisasikan per modul dengan **satu file `.dbml` per tabel**, ditambah [schema.dbml](schema.dbml) sebagai gabungan lengkap untuk visualisasi ERD (misalnya di [dbdiagram.io](https://dbdiagram.io)).

---

## Struktur Direktori

```text
docs/databases/
├── README.md
├── schema.dbml                          # Gabungan seluruh tabel Phase 1 (siap import ke dbdiagram.io)
├── user/
│   └── users.dbml                       # Akun pengguna Web Admin
├── rbac/
│   ├── roles.dbml                       # Role dinamis (termasuk sistem ADMINISTRATOR)
│   ├── permissions.dbml                 # Master registry permission (<module>.<action>)
│   ├── role_permissions.dbml            # Checklist permission per role
│   └── user_roles.dbml                  # Multi-role assignment per user
└── auth/
    └── refresh_tokens.dbml              # Sesi refresh token (HttpOnly cookie, rotasi & revokasi)
├── uom/
│   └── uoms.dbml                        # Kamus satuan global (ROLL, DUS, LEMBAR, BOTOL, dll.)
└── material/
    ├── categories.dbml                  # Kategori hierarkis bahan digital printing
    ├── brands.dbml                      # Master merek/brand bahan
    ├── products.dbml                    # Produk induk (Layer 1)
    ├── materials.dbml                   # Varian SKU fisik & spesifikasi teknis (Layer 2)
    └── material_uom_conversions.dbml    # Aturan konversi multi-satuan per varian material
└── supplier/
    └── suppliers.dbml                   # Data master supplier (minimalis Fase 1)
└── customer/
    └── customers.dbml                   # Data master customer B2B (minimalis Fase 1)
└── inventory/
    ├── stocks.dbml                      # Saldo stok fisik (qty_on_hand) per material dalam base_uom
    ├── stock_ledgers.dbml               # Kartu stok append-only (immutable) + snapshot konversi UoM
    ├── stock_adjustments.dbml           # Penyesuaian stok manual (DRAFT -> APPROVED / REJECTED)
    ├── stock_opnames.dbml               # Sesi hitung fisik stok opname
    └── stock_opname_items.dbml          # Detail item per sesi opname (system_qty vs physical_qty)
└── purchase/
    ├── purchases.dbml                   # Header pembelian langsung (DRAFT/CONFIRMED/CANCELLED) & status hutang
    ├── purchase_items.dbml              # Detail item pembelian + diskon per item
    └── purchase_payments.dbml           # Riwayat pembayaran hutang supplier (UNPAID/PARTIAL/PAID)
└── sales/
    ├── sales.dbml                       # Header penjualan langsung (DRAFT/CONFIRMED/CANCELLED) & status piutang
    ├── sales_items.dbml                 # Detail item penjualan + diskon per item
    └── sales_payments.dbml              # Riwayat pembayaran piutang customer (UNPAID/PARTIAL/PAID)
```

---

## Konvensi Skema

1. **Single-Tenant Phase 1**: Belum menggunakan kolom `organization_id`, `brand_id`, atau `outlet_id`. Semua primary key menggunakan `uuid` (`gen_random_uuid()`).
2. **Presisi Keuangan**: Seluruh nominal uang disimpan sebagai `bigint` dalam satuan terkecil (`pkg/money`) berpasangan dengan `currency` (`IDR`).
3. **Soft Delete & Partial Unique Index**: Tabel master/utama menggunakan `deleted_at timestamptz` dengan unique index bersyarat `WHERE deleted_at IS NULL` agar nilai unik (seperti `username` atau `sku`) tetap bisa dipakai ulang setelah data dihapus.
4. **Sinkronisasi Migrasi**: Setiap perubahan skema wajib didokumentasikan di `.dbml` terlebih dahulu sebelum membuat file migrasi SQL di `migrations/`.
