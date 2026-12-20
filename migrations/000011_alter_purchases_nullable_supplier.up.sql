ALTER TABLE purchases ALTER COLUMN supplier_id DROP NOT NULL;

ALTER TABLE purchases ADD COLUMN IF NOT EXISTS supplier_name VARCHAR(150) NOT NULL DEFAULT '';

UPDATE purchases p
SET supplier_name = s.name
FROM suppliers s
WHERE p.supplier_id = s.id AND p.supplier_name = '';

CREATE INDEX IF NOT EXISTS idx_purchases_supplier_name ON purchases (supplier_name);
