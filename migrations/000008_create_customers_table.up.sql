CREATE TABLE IF NOT EXISTS customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    phone VARCHAR(30) NULL,
    address TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_customers_name ON customers (name);
CREATE INDEX IF NOT EXISTS idx_customers_status ON customers (status);
CREATE INDEX IF NOT EXISTS idx_customers_deleted_at ON customers (deleted_at);

-- Seed RBAC permissions for customer module
INSERT INTO permissions (code, module, name, description) VALUES
    ('customer.view', 'customer', 'Lihat Customer', 'Melihat daftar dan detail customer'),
    ('customer.create', 'customer', 'Tambah Customer', 'Membuat data customer baru'),
    ('customer.update', 'customer', 'Ubah Customer', 'Mengubah data dan status customer'),
    ('customer.delete', 'customer', 'Hapus Customer', 'Menghapus data customer')
ON CONFLICT (code) DO NOTHING;
