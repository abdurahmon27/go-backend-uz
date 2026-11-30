-- GB-9.01 videosi: sinov uchun n ta «chek» job'i (buyurtmasiz, faqat navbatni sinash uchun).
-- docker compose exec db psql -v n=200 -f /lab/navbat.sql
INSERT INTO jobs (kind, payload)
SELECT 'chek', jsonb_build_object('order_id', i) FROM generate_series(1, :n) AS i;
