DELETE FROM permissions WHERE code IN ('material.view', 'material.create', 'material.update', 'material.delete');

DROP TABLE IF EXISTS brands CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
