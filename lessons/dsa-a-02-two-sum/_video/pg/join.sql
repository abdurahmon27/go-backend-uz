EXPLAIN (COSTS OFF)
SELECT products.name, order_items.quantity
FROM order_items
JOIN products ON products.id = order_items.product_id;
