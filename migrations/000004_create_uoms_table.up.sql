CREATE TABLE IF NOT EXISTS uoms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(30) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,
    allow_decimal BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_uoms_code_active
    ON uoms (UPPER(code))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_uoms_status ON uoms (status);
CREATE INDEX IF NOT EXISTS idx_uoms_deleted_at ON uoms (deleted_at);

-- Seed RBAC permissions for uom module
INSERT INTO permissions (code, module, name, description) VALUES
    ('uom.view', 'uom', 'Lihat Satuan (UoM)', 'Melihat daftar dan detail satuan'),
    ('uom.create', 'uom', 'Tambah Satuan (UoM)', 'Membuat satuan baru'),
    ('uom.update', 'uom', 'Ubah Satuan (UoM)', 'Mengubah data dan status satuan'),
    ('uom.delete', 'uom', 'Hapus Satuan (UoM)', 'Menghapus satuan')
ON CONFLICT (code) DO NOTHING;

-- Seed common digital printing UoMs
INSERT INTO uoms (code, name, description, allow_decimal, status) VALUES
    ('ROLL', 'Roll', 'Satuan gulungan media roll (flexi, vinyl, sticker, banner)', FALSE, 'ACTIVE'),
    ('DUS', 'Dus', 'Satuan kemasan dus', FALSE, 'ACTIVE'),
    ('BOX', 'Box', 'Satuan kemasan box', FALSE, 'ACTIVE'),
    ('LBR', 'Lembar', 'Satuan lembaran (akrilik, PVC board, sticker A3+)', FALSE, 'ACTIVE'),
    ('PACK', 'Pack', 'Satuan kemasan pack', FALSE, 'ACTIVE'),
    ('RIM', 'Rim', 'Satuan rim kertas/media lembar', FALSE, 'ACTIVE'),
    ('BTL', 'Botol', 'Satuan botol tinta atau cairan pembersih', FALSE, 'ACTIVE'),
    ('PCS', 'Pcs', 'Satuan unit/potong consumables (mata ayam, lem, lakban)', FALSE, 'ACTIVE')
ON CONFLICT (UPPER(code)) WHERE deleted_at IS NULL DO NOTHING;
