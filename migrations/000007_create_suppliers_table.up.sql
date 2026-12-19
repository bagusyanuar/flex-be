CREATE TABLE IF NOT EXISTS suppliers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    phone VARCHAR(30) NULL,
    address TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_suppliers_name ON suppliers (name);
CREATE INDEX IF NOT EXISTS idx_suppliers_status ON suppliers (status);
CREATE INDEX IF NOT EXISTS idx_suppliers_deleted_at ON suppliers (deleted_at);

-- Seed RBAC permissions for supplier module
INSERT INTO permissions (code, module, name, description) VALUES
    ('supplier.view', 'supplier', 'Lihat Supplier', 'Melihat daftar dan detail supplier'),
    ('supplier.create', 'supplier', 'Tambah Supplier', 'Membuat data supplier baru'),
    ('supplier.update', 'supplier', 'Ubah Supplier', 'Mengubah data dan status supplier'),
    ('supplier.delete', 'supplier', 'Hapus Supplier', 'Menghapus data supplier')
ON CONFLICT (code) DO NOTHING;
