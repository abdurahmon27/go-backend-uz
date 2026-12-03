-- +goose Up
-- GB-9.06 vazifasi: GET /orders (bitta foydalanuvchining buyurtmalari) ham keyset sahifa:
-- WHERE user_id = $1 AND (created_at, id) < ($2, $3) ORDER BY created_at DESC, id DESC LIMIT n.
-- Index'da avval tenglik ustuni (user_id), keyin tartib ustunlari: Postgres user_id qismiga sakraydi va uning
-- ichida chegaradan boshlab n+1 qator oʻqiydi. Eski orders_user_id_idx (faqat user_id) endi ortiqcha: yangi
-- index'ning boshi aynan u.
CREATE INDEX orders_user_created_id_idx ON orders (user_id, created_at, id);
DROP INDEX orders_user_id_idx;

-- +goose Down
CREATE INDEX orders_user_id_idx ON orders (user_id);
DROP INDEX orders_user_created_id_idx;
