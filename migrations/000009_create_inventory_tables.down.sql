DELETE FROM permissions WHERE code IN ('inventory.view', 'inventory.adjust', 'inventory.opname', 'inventory.approve');

DROP TABLE IF EXISTS stock_opname_items CASCADE;
DROP TABLE IF EXISTS stock_opnames CASCADE;
DROP TABLE IF EXISTS stock_adjustments CASCADE;
DROP TABLE IF EXISTS stock_ledgers CASCADE;
DROP TABLE IF EXISTS stocks CASCADE;
