-- DSA-B.02, Chuqurroq: Postgres JOIN'ni uch usulda bajara oladi: Nested Loop, Hash Join (DSA-A.02) va Merge Join.
-- Uchinchisini koʻrish uchun shu sessiyada qolgan ikkitasini oʻchiramiz (faqat laboratoriya uchun; ishda bunday qilinmaydi).
-- EXPLAIN — GB-11.06.
SET enable_hashjoin = off;
SET enable_nestloop = off;
EXPLAIN (COSTS OFF)
SELECT orders.id, order_items.quantity
FROM orders
JOIN order_items ON order_items.order_id = orders.id;
