CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NULL,
    name VARCHAR(200) NOT NULL,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    brand_id UUID NULL REFERENCES brands(id) ON DELETE RESTRICT,
    material_type VARCHAR(30) NOT NULL,
    description TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_products_code_active
    ON products (UPPER(code))
    WHERE code IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_products_category_id ON products (category_id);
CREATE INDEX IF NOT EXISTS idx_products_brand_id ON products (brand_id);
CREATE INDEX IF NOT EXISTS idx_products_material_type ON products (material_type);
CREATE INDEX IF NOT EXISTS idx_products_status ON products (status);
CREATE INDEX IF NOT EXISTS idx_products_deleted_at ON products (deleted_at);

CREATE TABLE IF NOT EXISTS materials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    sku VARCHAR(80) NOT NULL,
    variant_name VARCHAR(200) NOT NULL,
    base_uom_id UUID NOT NULL REFERENCES uoms(id) ON DELETE RESTRICT,
    base_sell_price BIGINT NOT NULL DEFAULT 0 CHECK (base_sell_price >= 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    min_stock NUMERIC(14,4) NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
    width_cm NUMERIC(10,2) NULL,
    length_m NUMERIC(10,2) NULL,
    height_cm NUMERIC(10,2) NULL,
    thickness_mm NUMERIC(10,2) NULL,
    gsm INTEGER NULL,
    finish VARCHAR(50) NULL,
    volume_ml INTEGER NULL,
    weight_gr INTEGER NULL,
    color VARCHAR(50) NULL,
    ink_type VARCHAR(50) NULL,
    printhead_type VARCHAR(50) NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_materials_sku_active
    ON materials (UPPER(sku))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_materials_product_id ON materials (product_id);
CREATE INDEX IF NOT EXISTS idx_materials_base_uom_id ON materials (base_uom_id);
CREATE INDEX IF NOT EXISTS idx_materials_status ON materials (status);
CREATE INDEX IF NOT EXISTS idx_materials_deleted_at ON materials (deleted_at);

CREATE TABLE IF NOT EXISTS material_uom_conversions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id UUID NOT NULL REFERENCES materials(id) ON DELETE CASCADE,
    uom_id UUID NOT NULL REFERENCES uoms(id) ON DELETE RESTRICT,
    conversion_factor NUMERIC(14,4) NOT NULL CHECK (conversion_factor > 0),
    sell_price BIGINT NULL CHECK (sell_price IS NULL OR sell_price >= 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    is_default_purchase BOOLEAN NOT NULL DEFAULT FALSE,
    is_default_sales BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_material_uom_conversions_active
    ON material_uom_conversions (material_id, uom_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_material_uom_conversions_material_id ON material_uom_conversions (material_id);
CREATE INDEX IF NOT EXISTS idx_material_uom_conversions_uom_id ON material_uom_conversions (uom_id);
CREATE INDEX IF NOT EXISTS idx_material_uom_conversions_deleted_at ON material_uom_conversions (deleted_at);
