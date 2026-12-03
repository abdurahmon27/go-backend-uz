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
-- Partial index faqat kutmoqda / ishlanmoqda holatlarini qamraydi.
-- Jismoniy hajm oʻzgarmas emas: eski versiyalar va boʻsh joy ham qolishi mumkin.
CREATE INDEX jobs_ready_idx ON jobs (id) WHERE status IN ('kutmoqda', 'ishlanmoqda');

-- +goose Down
DROP TABLE jobs;
