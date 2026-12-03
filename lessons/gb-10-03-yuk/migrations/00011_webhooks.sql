-- +goose Up
-- Kiruvchi webhook'lar (GB-9.05): toʻlov provayderi bozor'ga POST /webhooks/payments yuboradi.
-- Provayder bir xabarni bir necha marta yuborishi mumkin (javob kelmasa yoki kechiksa — qayta urinadi, xabarning
-- webhook-id'si oʻsha). processed_webhooks — qabul qilingan ID'lar: PRIMARY KEY — bir ID ikkinchi marta yozilmaydi.
-- ID va ishning oʻzi (jobs'dagi «tolov» job'i) BITTA transaction'da yoziladi (GB-9.04'dagi processed_events gʻoyasi).
-- Qatorlar provayder qayta urinishi mumkin boʻlgan muddatdan (bir necha kun) uzoq saqlanadi, keyin oʻchiriladi.
CREATE TABLE processed_webhooks (
    id          text        PRIMARY KEY,
    received_at timestamptz NOT NULL DEFAULT now()
);
-- Tozalash (store.CleanupWebhooks: DELETE … WHERE received_at < now() - …) jadvalni oxirigacha oʻqimasin.
CREATE INDEX processed_webhooks_received_idx ON processed_webhooks (received_at);

-- +goose Down
DROP TABLE processed_webhooks;
