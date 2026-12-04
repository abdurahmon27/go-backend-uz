-- +goose Up
-- Idempotency-Key (GB-9.03): mijoz bitta niyatga (bitta buyurtmaga) bitta kalit beradi va qayta urinishda shu kalitni
-- yuboradi. Server kalitni shu jadvalda eslab qoladi: birinchi soʻrov bajariladi, takrorga saqlangan javob qaytadi.
-- Kalit foydalanuvchiga bogʻlangan (PRIMARY KEY (user_id, key)): boshqa foydalanuvchi shu kalit bilan
-- sizning javobingizni ololmaydi (IETF draft, Security Considerations: «unique composite key»).
-- Holatlar: jarayonda (kalit egallandi, buyurtma hali yozilmoqda) → tayyor (javob saqlandi, buyurtma bilan bitta COMMIT'da).
-- claim — egallagan soʻrovning tasodifiy belgisi: Finish va Release faqat oʻz belgisi turgan qatorni oʻzgartiradi.
CREATE TABLE idempotency_keys (
    user_id       bigint      NOT NULL REFERENCES users (id),
    key           text        NOT NULL,
    request_hash  bytea       NOT NULL,
    claim         text        NOT NULL,
    status        text        NOT NULL DEFAULT 'jarayonda',
    response_code integer,    response_body bytea,
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL,
    PRIMARY KEY (user_id, key),
    CHECK (status IN ('jarayonda', 'tayyor')),
    CHECK (length(key) BETWEEN 1 AND 255)
);
-- Tozalash (idem.Cleanup: DELETE … WHERE expires_at < now()) jadvalni oxirigacha oʻqimasin.
CREATE INDEX idempotency_keys_expires_idx ON idempotency_keys (expires_at);

-- +goose Down
DROP TABLE idempotency_keys;
