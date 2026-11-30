-- Ilova uchun oddiy rol (GB-8.06). Server bazasi birinchi marta yaratilganda Postgres image uni oʻzi bajaradi
-- (deploy/compose.yaml: /docker-entrypoint-initdb.d/). Mavjud bazada qoʻlda, bir marta:
--   docker compose exec -T db psql -v ON_ERROR_STOP=1 < app-rol.sql
-- bozor — jadvallar egasi: migratsiyalar shu rol bilan (migrate servisi). bozor_app — ilova: faqat qatorlarni
-- oʻqish va yozish. Ilovada xato yoki SQL injection boʻlsa ham u jadval oʻchira, sxemani oʻzgartira olmaydi.
\getenv parol APP_PASSWORD
CREATE ROLE bozor_app LOGIN PASSWORD :'parol';
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO bozor_app;
ALTER DEFAULT PRIVILEGES FOR ROLE bozor IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO bozor_app;
