-- kop.sql (GB-8.07): tiklash vaqtini oʻlchash uchun tarixiy maʼlumot. seed.sql'dan keyin ishga tushiriladi:
--   docker compose exec db psql -f /lab/kop.sql
-- 200 000 ta eski buyurtma (ID 43 dan), har birida ikki qator. Qoldiq (stock) oʻzgarmaydi: bular yetkazilgan buyurtmalar.
INSERT INTO orders (user_id, note, status)
SELECT 1 + i % 2, 'eski buyurtma ' || i, 'yetkazildi'
FROM generate_series(1, 200000) AS i;
INSERT INTO order_items (order_id, product_id, quantity, unit_price)
SELECT o.id, p.id, 1 + o.id % 3, p.price
FROM orders o
JOIN products p ON p.id IN (1 + o.id % 4, 1 + (o.id + 1) % 4)
WHERE o.id > 42;
