DELETE FROM permissions WHERE code IN ('sales.view', 'sales.create', 'sales.confirm', 'sales.cancel', 'sales.pay');

DROP TABLE IF EXISTS sales_payments CASCADE;
DROP TABLE IF EXISTS sales_items CASCADE;
DROP TABLE IF EXISTS sales CASCADE;
