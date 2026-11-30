-- GB-9.03: choy qatorini 3 soniya qulflaydi (GB-5.08: FOR UPDATE). Shu vaqt ichida POST /orders choyning qoldigʻini
-- kamaytira olmaydi va kutadi: server «sekin». Ishlatish (409 tajribasi, README):
--   docker compose exec -T db psql -f /lab/qulf.sql > /dev/null &
BEGIN;
SELECT stock FROM products WHERE id = 3 FOR UPDATE;
SELECT pg_sleep(3);
COMMIT;
