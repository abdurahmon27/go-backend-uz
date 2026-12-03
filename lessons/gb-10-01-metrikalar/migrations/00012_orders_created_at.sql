-- +goose Up
-- GB-9.06: buyurtmalar roʻyxati sahifalarga boʻlinadi, yangisi birinchi. Tartib — (created_at, id):
-- created_at bir xil boʻlishi mumkin (now() — tranzaksiya boshlangan vaqt: bitta INSERT'dagi hamma qatorga bir xil),
-- id esa noyob, shuning uchun tartib har safar bir xil (tie-breaker).
-- Bor qatorlar ham ALTER vaqtidagi now()'ni oladi (Postgres 11+: jadval qayta yozilmaydi).
ALTER TABLE orders
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
-- Keyset sahifa (WHERE (created_at, id) < ($1, $2) ORDER BY created_at DESC, id DESC LIMIT n) shu index'ni
-- chegaradan boshlab oʻqiydi va n+1 qatorda toʻxtaydi. DESC tartibda index oxiridan oʻqiladi (Index Scan Backward).
-- Ishlab turgan katta jadvalda: CREATE INDEX CONCURRENTLY, alohida, tranzaksiyasiz goose faylida (GB-6.06 README).
CREATE INDEX orders_created_at_id_idx ON orders (created_at, id);

-- +goose Down
DROP INDEX orders_created_at_id_idx;
ALTER TABLE orders DROP COLUMN created_at;
