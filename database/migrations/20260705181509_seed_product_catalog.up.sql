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

-- Categories
INSERT INTO yogood_tst.categories (name) VALUES
('Йогурты и кисломолочные продукты'),
('Сыры'),
('Десерты'),
('Масло'),
('Другое');

-- Volumes
INSERT INTO yogood_tst.volumes (volume_ml) VALUES
(250),
(450);

-- Product types
INSERT INTO yogood_tst.product_types (name) VALUES
('Пластовой'),                    -- творог
('Рассыпчатый'),                  -- творог
('Пластовой из топленого молока'), -- творог
('Классический (без наполнителя)'), -- йогурт
('С наполнителем'),               -- йогурт
('С семенами чиа'),               -- йогурт
('Классический'),                 -- смузи
('С протеином'),                  -- смузи
('Из козьего молока'),            -- дилижанский сыр
('Из коровьего молока'),          -- дилижанский сыр
('№3 Чесночно-горчичный'),        -- соус
('№1 Дзадзыки'),                  -- соус
('Классическая'),                 -- ряженка
('Питьевая (300 мл)'),            -- ряженка
('Коровье'),                      -- молоко
('Козье'),                        -- молоко
('Топленое коровье');             -- молоко

-- Fillers
INSERT INTO yogood_tst.fillers (name, comment) VALUES
('Абрикос',  'джем'),
('Инжир',    'джем'),
('Клубника', 'джем'),
('Другое',   'Пользователь указал индивидуальный вариант');

-- Products
INSERT INTO yogood_tst.products (name, category_id, unit_id, is_available)
SELECT v.name, c.category_id, u.unit_id, TRUE
FROM (VALUES
    ('Творог',            'Йогурты и кисломолочные продукты', 'г'),
    ('Йогурт',            'Йогурты и кисломолочные продукты', 'мл'),
    ('Ряженка',           'Йогурты и кисломолочные продукты', 'мл'),
    ('Кефир',             'Йогурты и кисломолочные продукты', 'шт'),
    ('Молоко',            'Йогурты и кисломолочные продукты', 'мл'),
    ('Дилижанский сыр',   'Сыры',              'г'),
    ('Моцарелла',         'Сыры',              'г'),
    ('Качотта',           'Сыры',              'г'),
    ('Масло топлёное',    'Масло',             'шт'),
    ('Чиа-пудинг',        'Десерты',           'шт'),
    ('Смузи',             'Десерты',           'шт'),
    ('Маш пророщенный',   'Другое',            'шт'),
    ('Чечевичные вафли',  'Другое',            'шт'),
    ('Жареный нут',       'Другое',            'шт'),
    ('Борщевая заправка', 'Другое',            'шт'),
    ('Соус',              'Другое',            'шт')
) AS v(name, cat, unit)
JOIN yogood_tst.categories c ON c.name = v.cat
JOIN yogood_tst.units      u ON u.short_name = v.unit;

-- Product → Type mapping
INSERT INTO yogood_tst.product_type_map (product_id, type_id)
SELECT p.product_id, t.type_id
FROM (VALUES
    ('Творог',          'Пластовой'),
    ('Творог',          'Рассыпчатый'),
    ('Творог',          'Пластовой из топленого молока'),
    ('Йогурт',          'Классический (без наполнителя)'),
    ('Йогурт',          'С наполнителем'),
    ('Йогурт',          'С семенами чиа'),
    ('Смузи',           'Классический'),
    ('Смузи',           'С протеином'),
    ('Дилижанский сыр', 'Из козьего молока'),
    ('Дилижанский сыр', 'Из коровьего молока'),
    ('Соус',            '№3 Чесночно-горчичный'),
    ('Соус',            '№1 Дзадзыки'),
    ('Ряженка',         'Классическая'),
    ('Ряженка',         'Питьевая (300 мл)'),
    ('Молоко',          'Коровье'),
    ('Молоко',          'Козье'),
    ('Молоко',          'Топленое коровье')
) AS m(product_name, type_name)
JOIN yogood_tst.products      p ON p.name = m.product_name
JOIN yogood_tst.product_types t ON t.name = m.type_name;

-- Type → Filler mapping
INSERT INTO yogood_tst.type_filler_map (type_id, filler_id)
SELECT t.type_id, f.filler_id
FROM (VALUES
    ('С наполнителем', 'Абрикос'),
    ('С наполнителем', 'Инжир'),
    ('С наполнителем', 'Клубника'),
    ('С наполнителем', 'Другое')
) AS m(type_name, filler_name)
JOIN yogood_tst.product_types t ON t.name = m.type_name
JOIN yogood_tst.fillers       f ON f.name = m.filler_name;
