-- Clear all product-related data in FK-safe order
DELETE FROM yogood_tst.type_filler_map;
DELETE FROM yogood_tst.product_type_map;
DELETE FROM yogood_tst.product_prices;
DELETE FROM yogood_tst.order_items;
DELETE FROM yogood_tst.products;
DELETE FROM yogood_tst.fillers;
DELETE FROM yogood_tst.product_types;
DELETE FROM yogood_tst.volumes;
DELETE FROM yogood_tst.categories;

-- Restore state from migration 001
INSERT INTO yogood_tst.categories (name) VALUES
('Йогурты и кисломолочные продукты'),
('Сыры');

INSERT INTO yogood_tst.products (name, category_id, unit_id)
SELECT v.name, c.category_id, u.unit_id
FROM (VALUES
    ('рассыпчатого творога', 'Йогурты и кисломолочные продукты', 'г'),
    ('сыр дилижанский',      'Сыры',              'г'),
    ('творог',               'Йогурты и кисломолочные продукты', 'г'),
    ('ряженка',              'Йогурты и кисломолочные продукты', 'мл'),
    ('йогурт',               'Йогурты и кисломолочные продукты', 'мл')
) AS v(name, cat, unit)
JOIN yogood_tst.categories c ON c.name = v.cat
JOIN yogood_tst.units      u ON u.short_name = v.unit;
