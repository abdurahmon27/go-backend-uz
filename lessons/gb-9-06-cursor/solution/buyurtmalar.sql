-- buyurtmalar.sql (GB-9.06): sahifalashni oʻlchash uchun koʻp buyurtma — eski tizimdan import qilingan tarix.
-- seed.sql va 00012 migratsiyadan keyin (created_at ustuni kerak):
--   docker compose exec db psql -v n=2000000 -f /lab/buyurtmalar.sql
-- generate_series(1, n) — 1 dan n gacha sonlar, har biri bitta qator (i). Buyurtmalar 2026-yil 1-oktabrdan (UTC)
-- har 1,25 soniyada bittadan (2 mln ≈ 29 kun); ID'lar 43 dan. Qatorlari (order_items) yoʻq: bu dars faqat
-- orders roʻyxatini sahifalaydi.
INSERT INTO orders (user_id, status, created_at)
SELECT 1 + i % 2, 'yetkazildi',
       timestamptz '2026-10-01 00:00:00+00' + i * interval '1.25 seconds'
FROM generate_series(1, :n) AS i;
-- VACUUM: yangi qatorlarni «hamma koʻradi» deb belgilaydi (keyingi oʻqishlar bu ishni qilmaydi);
-- ANALYZE: rejalashtiruvchi statistikasini (pg_class.reltuples va boshqalar) yangilaydi.
VACUUM ANALYZE orders;
