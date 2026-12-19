DELETE FROM permissions WHERE code IN ('supplier.view', 'supplier.create', 'supplier.update', 'supplier.delete');

DROP TABLE IF EXISTS suppliers CASCADE;
