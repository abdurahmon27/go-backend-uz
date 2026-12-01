\i /lab/bozor.sql
EXPLAIN (COSTS OFF)
SELECT product_id, count(*)
FROM order_items
GROUP BY product_id;
