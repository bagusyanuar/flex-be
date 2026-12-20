DELETE FROM permissions WHERE code IN ('purchase.view', 'purchase.create', 'purchase.confirm', 'purchase.cancel', 'purchase.pay');

DROP TABLE IF EXISTS purchase_payments CASCADE;
DROP TABLE IF EXISTS purchase_items CASCADE;
DROP TABLE IF EXISTS purchases CASCADE;
