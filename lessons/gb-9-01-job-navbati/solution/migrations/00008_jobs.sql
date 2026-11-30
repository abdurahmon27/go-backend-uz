-- +goose Up
-- Fon ishlari navbati (GB-9.01): bajarilishi kerak boʻlgan ish xotirada emas, bazada yoziladi.
-- Holatlar: kutmoqda → ishlanmoqda (worker oldi, locked_at = lease boshi) → bajarildi | xato.
CREATE TABLE jobs (
    id        bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind      text        NOT NULL,
    payload   jsonb       NOT NULL,
    status    text        NOT NULL DEFAULT 'kutmoqda',
    attempts  integer     NOT NULL DEFAULT 0,
    run_at    timestamptz NOT NULL DEFAULT now(),
    locked_at timestamptz,
    locked_by text,
    CHECK (status IN ('kutmoqda', 'ishlanmoqda', 'bajarildi', 'xato'))
);
-- Worker'ning soʻrovi faqat bajarilmagan job'larni qidiradi: indeks ham faqat shularni saqlaydi (partial index),
-- bajarilganlar koʻpaygani bilan u kattalashmaydi.
CREATE INDEX jobs_ready_idx ON jobs (id) WHERE status IN ('kutmoqda', 'ishlanmoqda');

-- +goose Down
DROP TABLE jobs;
