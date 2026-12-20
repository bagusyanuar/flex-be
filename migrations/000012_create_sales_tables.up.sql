CREATE TABLE IF NOT EXISTS sales (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sales_number VARCHAR(60) NOT NULL,
    customer_id UUID NULL REFERENCES customers(id),
    customer_name VARCHAR(150) NOT NULL,
    sales_date DATE NOT NULL,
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

CREATE UNIQUE INDEX IF NOT EXISTS uq_sales_number_active ON sales (sales_number) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_sales_customer_id ON sales (customer_id);
CREATE INDEX IF NOT EXISTS idx_sales_customer_name ON sales (customer_name);
CREATE INDEX IF NOT EXISTS idx_sales_date ON sales (sales_date);
CREATE INDEX IF NOT EXISTS idx_sales_status ON sales (status);
CREATE INDEX IF NOT EXISTS idx_sales_payment_status ON sales (payment_status);
CREATE INDEX IF NOT EXISTS idx_sales_deleted_at ON sales (deleted_at);

CREATE TABLE IF NOT EXISTS sales_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sales_id UUID NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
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

CREATE INDEX IF NOT EXISTS idx_sales_items_sales_id ON sales_items (sales_id);
CREATE INDEX IF NOT EXISTS idx_sales_items_material_id ON sales_items (material_id);

CREATE TABLE IF NOT EXISTS sales_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_number VARCHAR(60) NOT NULL,
    sales_id UUID NOT NULL REFERENCES sales(id),
    payment_date DATE NOT NULL,
    amount BIGINT NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    payment_method VARCHAR(20) NOT NULL,
    reference_number VARCHAR(100) NULL,
    notes TEXT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_sales_payments_number ON sales_payments (payment_number);
CREATE INDEX IF NOT EXISTS idx_sales_payments_sales_id ON sales_payments (sales_id);
CREATE INDEX IF NOT EXISTS idx_sales_payments_date ON sales_payments (payment_date);

-- Seed RBAC permissions for sales module
INSERT INTO permissions (code, module, name, description) VALUES
    ('sales.view', 'sales', 'Lihat Penjualan', 'Melihat daftar, detail penjualan, dan riwayat pembayaran piutang'),
    ('sales.create', 'sales', 'Kelola Draft Penjualan', 'Membuat, mengubah, dan menghapus draft penjualan'),
    ('sales.confirm', 'sales', 'Konfirmasi Penjualan', 'Mengonfirmasi penjualan dan memposting stok keluar dari inventory'),
    ('sales.cancel', 'sales', 'Batalkan Penjualan', 'Membatalkan (void) penjualan yang sudah dikonfirmasi'),
    ('sales.pay', 'sales', 'Terima Pembayaran Piutang', 'Mencatat pembayaran piutang penjualan dari customer')
ON CONFLICT (code) DO NOTHING;
