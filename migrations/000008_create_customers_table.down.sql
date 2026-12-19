DELETE FROM permissions WHERE code IN ('customer.view', 'customer.create', 'customer.update', 'customer.delete');

DROP TABLE IF EXISTS customers CASCADE;
