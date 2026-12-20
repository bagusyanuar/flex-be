DROP INDEX IF EXISTS idx_purchases_supplier_name;

ALTER TABLE purchases DROP COLUMN IF EXISTS supplier_name;
