CREATE TABLE IF NOT EXISTS stocks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id UUID NOT NULL REFERENCES materials(id),
    qty_on_hand NUMERIC(14,4) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_stocks_material_id ON stocks (material_id);
CREATE INDEX IF NOT EXISTS idx_stocks_qty_on_hand ON stocks (qty_on_hand);

CREATE TABLE IF NOT EXISTS stock_ledgers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id UUID NOT NULL REFERENCES materials(id),
    movement_type VARCHAR(30) NOT NULL,
    reference_type VARCHAR(30) NOT NULL,
    reference_id UUID NOT NULL,
    reference_number VARCHAR(60) NOT NULL,
    uom_id UUID NOT NULL REFERENCES uoms(id),
    qty_input NUMERIC(14,4) NOT NULL,
    conversion_factor NUMERIC(14,4) NOT NULL,
    base_uom_id UUID NOT NULL REFERENCES uoms(id),
    qty_change NUMERIC(14,4) NOT NULL,
    balance_before NUMERIC(14,4) NOT NULL,
    balance_after NUMERIC(14,4) NOT NULL,
    notes TEXT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stock_ledgers_material_id ON stock_ledgers (material_id);
CREATE INDEX IF NOT EXISTS idx_stock_ledgers_movement_type ON stock_ledgers (movement_type);
CREATE INDEX IF NOT EXISTS idx_stock_ledgers_reference ON stock_ledgers (reference_type, reference_id);
CREATE INDEX IF NOT EXISTS idx_stock_ledgers_created_at ON stock_ledgers (created_at);
CREATE INDEX IF NOT EXISTS idx_stock_ledgers_material_created_at ON stock_ledgers (material_id, created_at);

CREATE TABLE IF NOT EXISTS stock_adjustments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    adjustment_number VARCHAR(60) NOT NULL,
    material_id UUID NOT NULL REFERENCES materials(id),
    direction VARCHAR(10) NOT NULL,
    uom_id UUID NOT NULL REFERENCES uoms(id),
    qty_input NUMERIC(14,4) NOT NULL,
    reason VARCHAR(30) NOT NULL,
    notes TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    created_by UUID NOT NULL REFERENCES users(id),
    approved_by UUID NULL REFERENCES users(id),
    approved_at TIMESTAMPTZ NULL,
    rejection_reason TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_stock_adjustments_number ON stock_adjustments (adjustment_number);
CREATE INDEX IF NOT EXISTS idx_stock_adjustments_material_id ON stock_adjustments (material_id);
CREATE INDEX IF NOT EXISTS idx_stock_adjustments_status ON stock_adjustments (status);
CREATE INDEX IF NOT EXISTS idx_stock_adjustments_created_at ON stock_adjustments (created_at);

CREATE TABLE IF NOT EXISTS stock_opnames (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    opname_number VARCHAR(60) NOT NULL,
    opname_date DATE NOT NULL,
    notes TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    created_by UUID NOT NULL REFERENCES users(id),
    submitted_by UUID NULL REFERENCES users(id),
    submitted_at TIMESTAMPTZ NULL,
    approved_by UUID NULL REFERENCES users(id),
    approved_at TIMESTAMPTZ NULL,
    rejection_reason TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_stock_opnames_number ON stock_opnames (opname_number);
CREATE INDEX IF NOT EXISTS idx_stock_opnames_date ON stock_opnames (opname_date);
CREATE INDEX IF NOT EXISTS idx_stock_opnames_status ON stock_opnames (status);
CREATE INDEX IF NOT EXISTS idx_stock_opnames_created_at ON stock_opnames (created_at);

CREATE TABLE IF NOT EXISTS stock_opname_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    opname_id UUID NOT NULL REFERENCES stock_opnames(id) ON DELETE CASCADE,
    material_id UUID NOT NULL REFERENCES materials(id),
    system_qty NUMERIC(14,4) NOT NULL DEFAULT 0,
    physical_qty NUMERIC(14,4) NOT NULL DEFAULT 0,
    diff_qty NUMERIC(14,4) NOT NULL DEFAULT 0,
    notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_stock_opname_items_opname_material ON stock_opname_items (opname_id, material_id);
CREATE INDEX IF NOT EXISTS idx_stock_opname_items_opname_id ON stock_opname_items (opname_id);
CREATE INDEX IF NOT EXISTS idx_stock_opname_items_material_id ON stock_opname_items (material_id);

-- Seed RBAC permissions for inventory module
INSERT INTO permissions (code, module, name, description) VALUES
    ('inventory.view', 'inventory', 'Lihat Inventory', 'Melihat saldo stok, kartu stok, adjustment, dan opname'),
    ('inventory.adjust', 'inventory', 'Buat Stock Adjustment', 'Membuat pengajuan penyesuaian stok manual'),
    ('inventory.opname', 'inventory', 'Kelola Stock Opname', 'Membuat, mengisi, dan submit sesi stock opname'),
    ('inventory.approve', 'inventory', 'Approve Inventory', 'Menyetujui atau menolak stock adjustment dan stock opname')
ON CONFLICT (code) DO NOTHING;
