-- +goose Up
-- Raqam 00010: 00009 — GB-9.03 darsining idempotency_keys migratsiyasi (bu papka GB-9.02 snapshot'idan, unda u yoʻq).
-- Transactional outbox (GB-9.04): boshqa servisga yuboriladigan xabar (event) buyurtma bilan BITTA transaction'da
-- shu jadvalga yoziladi. Uni alohida jarayon — relay (cmd/relay) — oʻqib, yetkazish servisiga yuboradi va sent_at'ni
-- qoʻyadi. Buyurtma va event birga COMMIT boʻladi yoki birga bekor boʻladi.
-- jobs (GB-9.01) emas, alohida jadval: event'lar bitta buyurtma ichida tartib bilan ketadi va «xato»da tashlab
-- ketilmaydi (bittasi qolib ketsa, keyingilari tartibni buzadi).
CREATE TABLE outbox (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id   bigint      NOT NULL,
    type       text        NOT NULL,
    payload    jsonb       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at    timestamptz
);
-- Partial index: relay faqat yuborilmaganlarni oʻqiydi; yuborilganlar (tozalanguncha) unga kirmaydi.
CREATE INDEX outbox_unsent_idx ON outbox (order_id, id) WHERE sent_at IS NULL;

-- +goose Down
DROP TABLE outbox;
