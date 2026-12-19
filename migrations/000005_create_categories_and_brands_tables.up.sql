CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id UUID NULL REFERENCES categories(id) ON DELETE RESTRICT,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_categories_code_active
    ON categories (UPPER(code))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_categories_parent_id ON categories (parent_id);
CREATE INDEX IF NOT EXISTS idx_categories_status ON categories (status);
CREATE INDEX IF NOT EXISTS idx_categories_deleted_at ON categories (deleted_at);

CREATE TABLE IF NOT EXISTS brands (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_brands_code_active
    ON brands (UPPER(code))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_brands_status ON brands (status);
CREATE INDEX IF NOT EXISTS idx_brands_deleted_at ON brands (deleted_at);

-- Seed RBAC permissions for material module (categories, brands, products, materials)
INSERT INTO permissions (code, module, name, description) VALUES
    ('material.view', 'material', 'Lihat Katalog Material', 'Melihat daftar dan detail kategori, merek, produk, dan material'),
    ('material.create', 'material', 'Tambah Katalog Material', 'Membuat kategori, merek, produk, dan material baru'),
    ('material.update', 'material', 'Ubah Katalog Material', 'Mengubah data, status, dan konversi material'),
    ('material.delete', 'material', 'Hapus Katalog Material', 'Menghapus kategori, merek, produk, dan material')
ON CONFLICT (code) DO NOTHING;
