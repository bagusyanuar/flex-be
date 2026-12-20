CREATE TABLE IF NOT EXISTS purchases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    purchase_number VARCHAR(60) NOT NULL,
    supplier_id UUID NOT NULL REFERENCES suppliers(id),
    supplier_invoice_number VARCHAR(100) NULL,
    purchase_date DATE NOT NULL,
    due_date DATE NULL,
    subtotal_amount BIGINT NOT NULL DEFAULT 0,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    total_amount BIGINT NOT NULL DEFAULT 0,
    paid_amount BIGINT NOT NULL DEFAULT 0,
    remaining_amount BIGINT NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    payment_status VARCHAR(20) NOT NULL DEFAULT 'UNPAID',
    notes TEXT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    confirmed_by UUID NULL REFERENCES users(id),
    confirmed_at TIMESTAMPTZ NULL,
    cancelled_by UUID NULL REFERENCES users(id),
    cancelled_at TIMESTAMPTZ NULL,
    cancellation_reason TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_purchases_number_active ON purchases (purchase_number) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_purchases_supplier_id ON purchases (supplier_id);
CREATE INDEX IF NOT EXISTS idx_purchases_date ON purchases (purchase_date);
CREATE INDEX IF NOT EXISTS idx_purchases_status ON purchases (status);
CREATE INDEX IF NOT EXISTS idx_purchases_payment_status ON purchases (payment_status);
CREATE INDEX IF NOT EXISTS idx_purchases_deleted_at ON purchases (deleted_at);

CREATE TABLE IF NOT EXISTS purchase_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    purchase_id UUID NOT NULL REFERENCES purchases(id) ON DELETE CASCADE,
    material_id UUID NOT NULL REFERENCES materials(id),
    uom_id UUID NOT NULL REFERENCES uoms(id),
    qty NUMERIC(14,4) NOT NULL,
    unit_price BIGINT NOT NULL DEFAULT 0,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    subtotal BIGINT NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_purchase_items_purchase_id ON purchase_items (purchase_id);
CREATE INDEX IF NOT EXISTS idx_purchase_items_material_id ON purchase_items (material_id);

CREATE TABLE IF NOT EXISTS purchase_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_number VARCHAR(60) NOT NULL,
    purchase_id UUID NOT NULL REFERENCES purchases(id),
    payment_date DATE NOT NULL,
    amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    payment_method VARCHAR(20) NOT NULL,
    reference_number VARCHAR(100) NULL,
    notes TEXT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_purchase_payments_number ON purchase_payments (payment_number);
CREATE INDEX IF NOT EXISTS idx_purchase_payments_purchase_id ON purchase_payments (purchase_id);
CREATE INDEX IF NOT EXISTS idx_purchase_payments_date ON purchase_payments (payment_date);

-- Seed RBAC permissions for purchase module
INSERT INTO permissions (code, module, name, description) VALUES
    ('purchase.view', 'purchase', 'Lihat Pembelian', 'Melihat daftar, detail pembelian, dan riwayat pembayaran'),
    ('purchase.create', 'purchase', 'Kelola Draft Pembelian', 'Membuat, mengubah, dan menghapus draft pembelian'),
    ('purchase.confirm', 'purchase', 'Konfirmasi Pembelian', 'Mengonfirmasi pembelian dan memposting stok masuk ke inventory'),
    ('purchase.cancel', 'purchase', 'Batalkan Pembelian', 'Membatalkan (void) pembelian yang sudah dikonfirmasi'),
    ('purchase.pay', 'purchase', 'Bayar Hutang Pembelian', 'Mencatat pembayaran hutang pembelian ke supplier')
ON CONFLICT (code) DO NOTHING;
