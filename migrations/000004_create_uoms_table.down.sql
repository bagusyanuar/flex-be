DELETE FROM permissions WHERE code IN ('uom.view', 'uom.create', 'uom.update', 'uom.delete');

DROP TABLE IF EXISTS uoms CASCADE;
