# Vazifa · GB-9.03: muddati oʻtgan kalitni `Begin` qaytadan egallasin

Videoda `idem.Begin` kalitni shunday egallaydi:

```sql
INSERT INTO idempotency_keys (user_id, key, request_hash, claim, expires_at)
VALUES ($1, $2, $3, $4, now() + $5::interval)      -- $4 = shu soʻrovning belgisi, $5 = Lease (1 daqiqa)
ON CONFLICT (user_id, key) DO NOTHING
```

`DO NOTHING` qatorning muddatiga qaramaydi. Ikki muammo:

1. **Jarayon buyurtma oʻrtasida oʻldi** (deploy, OOM, `kill -9`): kalit «jarayonda» qoldi, Release chaqirilmadi.
   Lease (1 daqiqa) oʻtdi, lekin mijoz oʻsha kalit bilan qayta yuborsa, `Begin` hali ham `ErrInProgress` (409) qaytaradi —
   worker'dagi `Cleanup` qatorni oʻchirguncha (yana bir daqiqagacha), yoki Cleanup ishlamasa, abadiy.
2. **Tayyor javobning muddati (TTL, 24 soat) oʻtgan**, lekin qator hali oʻchirilmagan: oʻsha kalit yangi body bilan
   kelsa, 422 oladi. Muddati oʻtgan kalit — yoʻq kalit: Stripe ham «We generate a new request if a key is reused after
   the original is pruned» deydi.

**Spetsifikatsiya** (`internal/idem/idem.go`, `func Begin`):

```
kalit yoʻq                         → INSERT, c, nil, nil                 (oʻzgarmaydi)
kalit bor, expires_at < now()       → qatorni QAYTADAN EGALLASH, c, nil, nil:
                                       request_hash = excluded.request_hash, claim = excluded.claim,
                                       status = 'jarayonda', response_code = NULL, response_body = NULL,
                                       created_at = now(), expires_at = excluded.expires_at (= now() + Lease)
kalit bor, muddati oʻtmagan         → avvalgidek: saqlangan javob / ErrMismatch (422) / ErrInProgress (409)
```

Bitta SQL buyrugʻida (ikki parallel soʻrovdan faqat bittasi egallasin): `ON CONFLICT … DO UPDATE SET … WHERE …`.
`claim`ni ham yangilash shart: eski egasi (kechikib tirilgan soʻrov) keyin `Finish` qilsa, `ErrLost` olsin va yangi
egasining qatoriga tegmasin — test buni ham tekshiradi.
`existing`, `Finish`, `Release`, `Cleanup` va `internal/idem/idem_test.go`ni oʻzgartirmang.

**Tekshirish** (papkaning ildizida; Postgres kerak):

```bash
docker compose up -d --wait db
go test ./internal/idem
```

Hozir shunday yiqiladi:

```
--- FAIL: TestBeginExpired (0.18s)
    idem_test.go:114: Lease oʻtgan «jarayonda» kalit: Begin → 409 (ErrInProgress); kutilgan nil, nil — kalitni qaytadan egallash. Hozir jarayon oʻlsa, mijoz shu kalit bilan Cleanup'gacha 409 oladi
FAIL
```

Bu birinchi tekshiruv. Uni tuzatgach, test keyingilarini koʻrsatadi: eski egasi `Finish` qilsa — `ErrLost`, TTL
oʻtgan kalit boshqa body bilan — yangi soʻrov (422 emas), egallangan qatorda yangi hash, «jarayonda», `response_code`
NULL va yangi muddat.

`ok` boʻlguncha ishlang. Keyin butun papka: `go test ./...`.

**Ishoralar**

1. GB-7.07'dagi upsert: `ON CONFLICT (name) DO UPDATE SET price = excluded.price`. `excluded` — qoʻshilmoqchi boʻlgan
   qator: `excluded.request_hash`, `excluded.claim`, `excluded.expires_at` (u allaqachon `now() + Lease`).
2. `DO UPDATE`dan keyin `WHERE` yozish mumkin: shart yolgʻon boʻlsa, qator yangilanmaydi va `RowsAffected()` 0 qaytaradi —
   `Begin`ning qolgan qismi (`existing`) oʻzgarmasdan ishlayveradi. Shartda eski qatorga jadval nomi bilan murojaat qiling:
   `idempotency_keys.expires_at` (yolgʻiz `expires_at` — noaniq, chunki `excluded`da ham bor).
3. PostgreSQL hujjati: https://www.postgresql.org/docs/18/sql-insert.html#SQL-ON-CONFLICT («The SET and WHERE clauses
   in ON CONFLICT DO UPDATE have access to the existing row using the table's name … and to the row proposed for
   insertion using the special excluded table»).

Javob: [`solution/internal/idem/idem.go`](solution/internal/idem/idem.go).
