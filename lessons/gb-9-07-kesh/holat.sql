-- GB-9.04 videosi: buyurtma :id bozor bazasida bormi (orders) va yetkazish servisi u uchun nechta yozuv qilgan
-- (deliveries — cmd/yetkazish jadvali; u ishga tushganda yaratiladi).
--   docker compose exec db psql -v id=43 -f /lab/holat.sql
SELECT (SELECT count(*) FROM orders WHERE id = :id) AS buyurtma,
       (SELECT count(*) FROM deliveries WHERE order_id = :id) AS yetkazish;
