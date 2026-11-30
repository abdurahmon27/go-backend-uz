# GB-9.03 · Idempotency key: bitta buyurtma ikki marta yaratilmasin

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #68"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang. `cmd/mijoz` standart kutubxonaning `uuid`
> paketini ishlatadi: u ham Go 1.27 bilan keladi.

9-modulning ("ishonchli backend") uchinchi darsi. GB-9.02'da timeout'dan keyin qayta urinishni oʻrgandik va timeout
«bajarilmadi» degani emasligini koʻrdik: soʻrov serverda bajarilgan, faqat javobi kelmagan boʻlishi mumkin. Bu darsda
shu holat `POST /orders`da: mijoz qayta yuboradi va bozor **ikki buyurtma** yozadi. Yechim — `Idempotency-Key`
sarlavhasi ([IETF httpapi draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/),
amalda [Stripe](https://docs.stripe.com/api/idempotent_requests)):

1. **muammo, haqiqiy qatorlarda**: `cmd/mijoz` (GB-9.02'dagi `retry.Policy` bilan, `http.Client{Timeout: 1s}`) va uning
   ichidagi «sekin tarmoq» proksisi birinchi javobni 1.5 s gacha ushlab turadi → timeout → qayta urinish → buyurtmalar 43 va
   44, choy qoldigʻi 8 → 6;
2. **kalit**: mijoz bitta niyatga bitta UUID yasaydi (urinishlardan **oldin**) va har urinishda
   `Idempotency-Key: "…"` yuboradi;
3. **server** (`internal/idem`, `migrations/00009_idempotency_keys.sql`): `idempotency_keys` jadvali — `PRIMARY KEY
   (user_id, key)`, body'ning SHA-256 hash'i, `claim` (egallagan soʻrovning tasodifiy belgisi), holat (`jarayonda` /
   `tayyor`), javob kodi va body'si, `created_at`, `expires_at`. Ikki qadam:
   - `Begin` — kalitni egallash: `INSERT … ON CONFLICT (user_id, key) DO NOTHING`, **alohida va darhol COMMIT**
     (parallel nusxa uni koʻrsin), natija — `idem.Claim`. Band boʻlsa: hash boshqa → **422**, `jarayonda` → **409**
     (`Retry-After: 1`), `tayyor` → saqlangan javob;
   - `claim.Finish` — javob (201 va body baytlari) **buyurtma bilan bitta transaction'da** (`store.PlaceOrder`, chek
     job'i yonida), faqat oʻz `claim` belgisi turgan qatorga: buyurtma bor — javobi ham bor. Buyurtma xato bilan
     tugasa, `claim.Release` oʻz «jarayonda» qatorini oʻchiradi. Buyurtma ishi `orderTimeout` (20 s) bilan cheklangan.
4. **isbot**: `-kalit` → bitta buyurtma; curl: oʻsha kalit + oʻsha body → oʻsha baytlar, boshqa body → 422; kalitni
   urinish ichida yasash (`-har-safar`) → yana ikki buyurtma; `qulf.sql` + ikki parallel soʻrov → B 409, A 201;
5. **muddat**: tayyor javob 24 soat (`idem.TTL`), «jarayonda» kalit 1 daqiqa (`idem.Lease`), `idem.Cleanup` — worker
   taxminan daqiqada bir marta. **Vazifa**: muddati oʻtgan kalitni `Begin` qaytadan egallasin.

Oldingi darslar: [`gb-9-02-retry`](../gb-9-02-retry) (bu papka uning `solution/`idan boshlanadi: `retry.Policy`,
timeout ≠ bajarilmadi) · [`gb-9-01-job-navbati`](../gb-9-01-job-navbati) (chek job'i buyurtma bilan bitta
transaction'da, lease) · [`gb-7-07-importer`](../gb-7-07-importer) (`ON CONFLICT … DO UPDATE`, `excluded`) ·
[`gb-5-08-ikki-xaridor`](../gb-5-08-ikki-xaridor) (`FOR UPDATE`) · [`gb-6-04-login-session`](../gb-6-04-login-session) (SHA-256, `bytea`) ·
keyingi dars: `gb-9-04` (transactional outbox: buyurtma va xabar birga commit qilinadi).

Farqlarni koʻrish: `diff -ru ../gb-9-02-retry/solution .` — yangi `migrations/00009_idempotency_keys.sql`,
`internal/idem/` (`Claim`, `Begin`, `existing`, `Claim.Finish`, `Claim.Release`, `Cleanup`, `FromRequest`, `CheckKey`,
`Hash`, `Created` + testlar), `cmd/mijoz/`, `qulf.sql` (compose'da `/lab/qulf.sql`), `_video/`; oʻzgargan:
`store.PlaceOrder(ctx, userID, claim, note, items)` (+ `Store.Pool()`), `cmd/api/handlers.go` (`createOrder`,
`orderTimeout`, `writeSaved`), `cmd/api/json.go` (`readBody`), `cmd/api/problem.go` (409 + `Retry-After` / 422 / 400),
`cmd/api/idempotency_test.go` (ketma-ket va 8 ta parallel soʻrov), `cmd/worker` (`cleanup`,
`cleanupEvery`), `cmd/tekshir` (`idempotency_keys` jadvali, 9-migratsiya), `seed.sql` (`TRUNCATE idempotency_keys, …`);
laboratoriya Postgres'i `127.0.0.1:5593` (compose loyihasi `gb903`). Yangi modul yoʻq: `go.mod`/`go.sum` oʻzgarmadi.


## Laboratoriya

```bash
docker compose up -d --wait db
cp .env.example .env && set -a; . ./.env; set +a          # PAROL → bozor-lab; DATABASE_URL (GB-8.01)
export GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations && goose up
docker compose exec db psql -f /lab/seed.sql
go build ./cmd/api && ./api -port 8794                     # 1-terminal
go run ./cmd/mijoz                                          # 2-terminal: kalitsiz → ikki buyurtma
go run ./cmd/mijoz -kalit                                   # bitta buyurtma
go run ./cmd/mijoz -h                                       # bayroqlar
```

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi [`_video/chiqishlar.sh`](_video/chiqishlar.sh) bilan shu kompyuterda: go1.27.4 linux/amd64, `CGO_ENABLED=0`,
`postgres:18-alpine`. Toʻliq chiqish: [`_video/chiqishlar.txt`](_video/chiqishlar.txt). UUID'lar, proksi porti va
`request_id` har yugurishda boshqa.

**1. Muammo.** Seed'dagi buyurtmalar 41 va 42; choy (id 3) qoldigʻi 8.

```console
$ go run ./cmd/mijoz
1-urinish: Post "http://127.0.0.1:34403/orders": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
2-urinish: 201 Created · buyurtma 44
$ docker compose exec db psql -c 'SELECT id, status FROM orders WHERE id > 42'
 id | status
----+--------
 43 | yangi
 44 | yangi
(2 rows)
$ docker compose exec db psql -c 'SELECT name, stock FROM products WHERE id = 3'
 name | stock
------+-------
 choy |     6
(1 row)
```

43 — birinchi urinishniki: server uni ~17 ms da yozgan, javobni proksi 1.5 s ushlab turgan, mijoz 1 s da voz kechgan.
Serverdan qaraganda ikkala soʻrov ham `201` (API log'ida ikki `"status":201` qatori).

**2. Kalit bilan.**

```console
$ go run ./cmd/mijoz -kalit
1-urinish · kalit cd9691f6: Post "http://127.0.0.1:40065/orders": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
2-urinish · kalit cd9691f6: 201 Created · buyurtma 45
$ docker compose exec db psql -c 'SELECT id, status FROM orders WHERE id > 42'
 id | status
----+--------
 43 | yangi
 44 | yangi
 45 | yangi
(3 rows)
$ docker compose exec db psql -c 'SELECT name, stock FROM products WHERE id = 3'
 name | stock
------+-------
 choy |     5
(1 row)
$ docker compose exec db psql -c 'SELECT user_id, key, status, response_code FROM idempotency_keys'
 user_id |                 key                  | status | response_code
---------+--------------------------------------+--------+---------------
       2 | cd9691f6-1d1a-4e6d-8f2f-47de72529bb1 | tayyor |           201
(1 row)
```

Ikkinchi urinish 409 emas: birinchi soʻrov serverda allaqachon tugagan (kalit `tayyor`), faqat javobi yoʻlda edi.

**3. Baytma-bayt va 422.**

```console
$ curl -s -c jar.txt --json '{"email":"jasur@bozor.test","password":"choy-non-qand-27"}' localhost:8794/login; echo
{"id":2,"email":"jasur@bozor.test","role":"xaridor"}
$ curl -s -b jar.txt -H 'Idempotency-Key: "choy-7"' --json '{"items":[{"product_id":3,"quantity":1}]}' localhost:8794/orders
{"id":46,"user_id":2,"status":"yangi","items":[{"product_id":3,"quantity":1,"unit_price":2500000}],"total":2500000}
$ curl -s -b jar.txt -H 'Idempotency-Key: "choy-7"' --json '{"items":[{"product_id":3,"quantity":1}]}' localhost:8794/orders
{"id":46,"user_id":2,"status":"yangi","items":[{"product_id":3,"quantity":1,"unit_price":2500000}],"total":2500000}
$ curl -s -b jar.txt -H 'Idempotency-Key: "choy-7"' --json '{"items":[{"product_id":3,"quantity":2}]}' localhost:8794/orders
{"type":"/problems/idempotency-key-reused","title":"Kalit boshqa soʻrovda ishlatilgan","status":422,"detail":"bu Idempotency-Key boshqa body bilan ishlatilgan: yangi buyurtmaga yangi kalit","request_id":"6NRBAYR6AJNMFZTIBZ4GKVJYX3"}
```

Saqlangan body — `idem.Created` yozgan baytlar (`json.Encoder`, `writeJSON` bilan bir xil); takror javobda `Location`
body'dagi `id`dan tiklanadi. Fingerprint — butun body'ning SHA-256 hash'i (IETF draft 2.4: «Checksum of the entire
request payload»): boʻsh joyi boshqa, maʼnosi bir xil JSON ham «boshqa body» (422). Bu ataylab: mijoz takrorni aynan
oʻsha baytlar bilan yuboradi. Validatsiyadan oʻtmagan soʻrov (400/422 maydonlar) kalitni umuman egallamaydi (Stripe
ham: «If incoming parameters fail validation … we don't save the idempotent result»).

**4. Xato: kalit urinish ichida.**

```console
$ go run ./cmd/mijoz -kalit -har-safar
1-urinish · kalit bff89724: Post "http://127.0.0.1:42993/orders": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
2-urinish · kalit 246c2891: 201 Created · buyurtma 48
$ docker compose exec db psql -c 'SELECT id, status FROM orders WHERE id > 46'
 id | status
----+--------
 47 | yangi
 48 | yangi
(2 rows)
```

**5. Parallel takror → 409.** `qulf.sql` choy qatorini 3 s `FOR UPDATE` bilan ushlaydi: A'ning `UPDATE products …`
kutadi, kaliti esa `jarayonda`. B (0.2 s keyin, oʻsha kalit) darhol 409 oladi.

```console
$ docker compose exec -T db psql -f /lab/qulf.sql > /dev/null & sleep 1; go run ./cmd/mijoz -kalit -parallel; wait
B: 0.2 s · 409 Conflict · shu Idempotency-Key bilan soʻrov hali bajarilmoqda: biroz kutib, oʻsha kalit bilan qayta yuboring
A: 2.0 s · 201 Created · buyurtma 49
```

409'da server `Retry-After: 1` qoʻyadi. GB-9.02'dagi `retry.Retryable` 409'ni qayta urinmaydi (409 — umuman olganda
doimiy xato: masalan, qoldiq yetmasa): kalitli mijoz bu javobni alohida koʻrib, oʻsha kalit bilan qayta yuboradi.

Nega kalit buyurtma transaction'idan **oldin, alohida** commit qilinadi: IETF draft 2.6 parallel takrorga 409 berishni
tavsiya qiladi, buning uchun B «jarayonda» qatorni koʻrishi kerak; yana, soʻrov butun buyurtma davomida bitta kalit
qulfini ushlab turmasin. Kalitni buyurtma bilan bitta transaction'da INSERT qilsak, B commit qilinmagan qatorni
koʻrmaydi, uning `INSERT … ON CONFLICT DO NOTHING`i esa unique indeksda A'ning transaction'i tugashini kutadi (409
oʻrniga osilib turadi, keyin takror javob oladi). Narxi: «jarayonda» qolib ketgan qator (jarayon oʻlsa) — uni Lease va
vazifadagi qaytadan egallash hal qiladi; eski egasini `claim` belgisi toʻxtatadi. Shu kompyuterda oʻlchandi: A
`BEGIN; INSERT …; SELECT pg_sleep(3)` ichida, B'ning INSERT'i 2.4 s kutdi, keyin `INSERT 0 0` (`_video/chiqishlar.txt`, 7-qadam). PostgreSQL hujjati:
«Tables with unique indexes might block if concurrent sessions perform actions that lock or modify rows matching the
unique index values being inserted» ([INSERT](https://www.postgresql.org/docs/18/sql-insert.html)). Javobning oʻzi esa
buyurtma bilan bitta transaction'da (`Finish`): «tayyor» kalit bor — buyurtma ham bor.

**6. Muddat.**

```console
$ docker compose exec db psql -c 'SELECT key, status, expires_at - created_at AS muddat FROM idempotency_keys LIMIT 3'
                 key                  | status |        muddat
--------------------------------------+--------+-----------------------
 cd9691f6-1d1a-4e6d-8f2f-47de72529bb1 | tayyor | 1 day 00:00:00.003018
 choy-7                               | tayyor | 1 day 00:00:00.001812
 bff89724-a1da-4771-8e0f-5fc7039679bf | tayyor | 1 day 00:00:00.001907
(3 rows)
```

Siyosat (IETF draft 2.3: «The resource SHOULD define such expiration policy and publish it in the documentation»):
**bozor'da `POST /orders` uchun TTL buyurtma transactionʻi boshidan 24 soat (Postgres `now()`); Stripe API v1
kalitlarni kamida 24 soatdan keyin oʻchirishga ruxsat beradi. «Jarayonda» kalit 1 daqiqada eskiradi, qator oʻchmaydi:
qayta egallashni vazifadagi Begin qoʻshadi. Kalit
1–255 belgi, koʻrinadigan ASCII (UUID tavsiya etiladi), foydalanuvchiga bogʻlangan; sarlavha ixtiyoriy.**

**Worker ham.** GB-9.01'dagi job'ni yetkazish urinishlari at-least-once (muvaffaqiyat kafolatlanmagan): lease tugasa, chek SMS'i ikkinchi marta ketishi mumkin. Tashqi
servisga job'ning oʻz kaliti (masalan, job ID) borishi kerak; buyurtma va xabarni birga yozish — GB-9.04 (outbox).

## Vazifa

[TASK.md](TASK.md): muddati oʻtgan kalit (`expires_at < now()`) yoʻq kalit hisoblansin — `Begin` uni
`ON CONFLICT … DO UPDATE … WHERE idempotency_keys.expires_at < now()` bilan qaytadan egallasin. Tekshirish:
`docker compose up -d --wait db && go test ./internal/idem`. Javob: `solution/`.

## Cheklovlar (bilib qoʻying)

- Buyurtma ishi `orderTimeout` (20 s, `context.WithTimeout`) bilan cheklangan, Lease (1 daqiqa) undan ancha uzun
  (`WriteTimeout` handler'ni toʻxtatmaydi, shuning uchun alohida muddat). Baribir kechikkan soʻrov boʻlsa, vazifadagi
  `Begin` kalitni yangi soʻrovga beradi va yangi `claim` yozadi: eski soʻrovning `Finish`i `ErrLost` (409) qaytaradi,
  uning buyurtmasi bekor boʻladi, `Release`i yangi egasining qatoriga tegmaydi (`TestBeginExpired` tekshiradi).
- `FromRequest` qoʻshtirnoqsiz qiymatni ham qabul qiladi (Stripe mijozlari shunday yuboradi): `"abc"` va `abc` — bitta
  kalit. Draft 2.1 qiymatni String (qoʻshtirnoqli) deb belgilaydi; qatʼiy server qoʻshtirnoqsizini 400 bilan rad etishi
  mumkin.
- `Cleanup` bitta `DELETE`: katta jadvalda `ctid` subquery ichidagi `LIMIT` bilan partiyalarni tanlab oʻchiring.
- Server javobni yozgan, lekin `COMMIT` xato qaytargan (ulanish uzildi) holda `Release` faqat «jarayonda» qatorni
  oʻchiradi: commit aslida oʻtgan boʻlsa, «tayyor» javob saqlanib qoladi.
- Kalit faqat `POST /orders` uchun; boshqa endpoint'ga qoʻshsangiz, kalitning doirasiga endpoint'ni ham kiriting.

## Manbalar

- IETF, «The Idempotency-Key HTTP Header Field», draft-ietf-httpapi-idempotency-key-header-09 (2026-11-21):
  https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/ — 2.1 (qiymat — Structured Field String),
  2.2 (UUID tavsiya), 2.3 (muddat), 2.4 (fingerprint), 2.6–2.7 (takror, 409, 422), 5 (composite key)
- Stripe API, «Idempotent requests»: https://docs.stripe.com/api/idempotent_requests (V4 UUID, 255 belgi, 24 soat,
  parametrlar solishtiriladi)
- Brandur Leach, «Implementing Stripe-like Idempotency Keys in Postgres» (2017): https://brandur.org/idempotency-keys
  (kalit egasi `locked_at` bilan; bu yerda `claim` belgisi)
- RFC 9110 §9.2.2 Idempotent Methods: https://www.rfc-editor.org/rfc/rfc9110#section-9.2.2
- PostgreSQL 18: `INSERT … ON CONFLICT` https://www.postgresql.org/docs/18/sql-insert.html#SQL-ON-CONFLICT ·
  `SELECT … FOR UPDATE` https://www.postgresql.org/docs/18/sql-select.html#SQL-FOR-UPDATE-SHARE
- Go: `uuid` https://pkg.go.dev/uuid · `crypto/sha256` https://pkg.go.dev/crypto/sha256 · `bytes.Equal`
  https://pkg.go.dev/bytes#Equal · `net/http/httputil.ReverseProxy` https://pkg.go.dev/net/http/httputil#ReverseProxy
