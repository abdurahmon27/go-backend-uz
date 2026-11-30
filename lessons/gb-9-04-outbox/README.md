# GB-9.04 · Transactional outbox: buyurtma va xabar birga commit qilinadi

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #69"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

9-modulning ("ishonchli backend") toʻrtinchi darsi. bozor endi boshqa servisga xabar beradi: **yetkazish servisi**
(kuryerlar; bu kursda soxta, `cmd/yetkazish`, lekin soʻrov haqiqiy HTTP) har yangi buyurtma haqida `order.created`
event'ini olishi kerak. Bu darsda:

1. **dual write** haqiqiy yugurishda (`cmd/dualwrite`): buyurtma Postgres'ga, event yetkazishga — ikki tizim, umumiy
   transaction yoʻq. COMMIT'dan keyin jarayon oʻlsa (`-oldir`: oʻziga SIGKILL) — buyurtma bor, event yoʻq; avval POST,
   keyin COMMIT boʻlsa va orasida oʻlsa — event bor, buyurtma yoʻq;
2. **transactional outbox**: event `outbox` jadvaliga, buyurtma bilan **bitta transaction'da** (`outbox.Add` —
   `store.PlaceOrder` va `store.UpdateNote` ichida); tashqariga yuborish — alohida jarayon, **relay** (`cmd/relay`,
   `outbox.Relay.Once`): `FOR UPDATE SKIP LOCKED` bilan oladi (GB-9.01), POST qiladi, `sent_at` qoʻyadi, COMMIT;
3. **at-least-once**: relay POST'dan keyin, COMMIT'dan oldin oʻlsa (`-oldir`), event **ikki marta** yetadi (haqiqiy
   yugurish: yetkazishda bitta buyurtmaga ikki yozuv);
4. **qabul qiluvchida dedup**: `processed_events (event_id PRIMARY KEY)`, `INSERT … ON CONFLICT DO NOTHING` natija
   bilan **bitta transaction'da**; takror — `200`, lekin hech narsa qilinmaydi (GB-9.03'dagi idempotency key gʻoyasi:
   u yerda kalitni mijoz beradi, bu yerda — event ID);
5. bitta buyurtma event'larining **tartibi** (vazifa), outbox'ni **tozalash** (`outbox.Cleanup`), Chuqurroq:
   **LISTEN/NOTIFY** faqat kechikishni qisqartiradi, kafolat — jadval.

Bu papka GB-9.03'ning idempotency kodini ham oʻz ichiga oladi: `Idempotency-Key`, `idempotency_keys`,
`internal/idem`, buyurtma bilan birga saqlanadigan javob va worker'dagi muddati oʻtgan kalitlarni tozalash.

Oldingi darslar: [`gb-9-03-idempotency`](../gb-9-03-idempotency) (idempotency key, `idempotency_keys`) ·
[`gb-9-02-retry`](../gb-9-02-retry) (timeout ≠ «bajarilmadi») ·
[`gb-9-01-job-navbati`](../gb-9-01-job-navbati) (jobs, `FOR UPDATE SKIP LOCKED`, lease, at-least-once) ·
[`gb-8-08-bozor-v1`](../gb-8-08-bozor-v1) (`realip.go`,
`TRUSTED_PROXY` shu yerdan olindi) · [`gb-5-07-transaction`](../gb-5-07-transaction) (transaction, ROLLBACK) ·
keyingi dars: `gb-9-05` (webhook: HMAC imzo, replay oynasi va takroriy event).

Farqlarni koʻrish: `diff -ru ../gb-9-03-idempotency/solution .` — yangi `migrations/00010_outbox.sql`, `internal/events/`
(`Event{ID, Type, OrderID, Payload}`, `Created`, `NoteChanged`, HTTP `Publisher`), `internal/outbox/` (`Add`, `Claim`,
`Relay{Pool, Pub, Batch, AfterPublish, Sent}.Once`, `Cleanup` + testlar), `cmd/dualwrite/`, `cmd/relay/`,
`cmd/yetkazish/` (+ test), `holat.sql`, `_video/`; `internal/store`: `WriteOrder` (buyurtma yozuvlari berilgan tx ichida,
COMMIT'siz), `PlaceOrder` = `WriteOrder` + `outbox.Add` + `jobs.Enqueue` + `claim.Finish` (kalit boʻlsa), `UpdateNote` endi transaction'da va
`order.note_changed` yozadi; `cmd/api`: GB-8.08'dagi `realip.go` (+ test), `TRUSTED_PROXY`, log'da `ip`; `cmd/tekshir`:
`outbox` jadvali; `seed.sql`: `TRUNCATE outbox, …`; `Dockerfile`: `/relay`; `compose.yaml`: `holat.sql`, `relay` servisi
(`--profile relay`). Laboratoriya Postgres'i `127.0.0.1:5594` (compose loyihasi `gb904`). Yangi modul yoʻq.

**Migratsiyalar.** `00009_idempotency_keys.sql` — GB-9.03, `00010_outbox.sql` — GB-9.04; ikkalasi ham shu papkada.

## Laboratoriya

```bash
docker compose up -d --wait db
cp .env.example .env && set -a; . ./.env; set +a     # PAROL → bozor-lab; DATABASE_URL (GB-8.01)
go run ./_video/tayyorla                              # migratsiyalar + seed.sql (goose kutubxonasi orqali)
go run ./cmd/yetkazish -dedup=false                   # 1-terminal: soxta yetkazish servisi, 127.0.0.1:8795
go run ./cmd/dualwrite -yol commit-publish -oldir     # 2-terminal
docker compose exec db psql -v id=43 -f /lab/holat.sql
go run ./cmd/relay                                    # Ctrl+C bilan toʻxtaydi
```

Hammasini bitta skript bilan: `bash _video/chiqishlar.sh > _video/chiqishlar.txt` (baza qaytadan tayyorlanadi).
Tozalash: `docker compose down -v` (faqat shu papkaning `gb904` konteynerlari va volume'lari).

Relay konteynerda (ixtiyoriy): `go run ./cmd/yetkazish -addr 0.0.0.0:8795` va `docker compose --profile relay up -d --build`.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi [`_video/chiqishlar.sh`](_video/chiqishlar.sh) bilan shu kompyuterda: go1.27.4 linux/amd64, `CGO_ENABLED=0`,
postgres:18-alpine. Toʻliq chiqish: [`_video/chiqishlar.txt`](_video/chiqishlar.txt), yetkazish servisining chiqishi
`_video/yetkazish-1.txt` (dedup'siz) va `_video/yetkazish-2.txt` (dedup bilan), relay'larniki `_video/relay-*.txt`.
Videoda slog qatorlarining `time` va `level` maydonlari `…` bilan qisqartirilgan.

`holat.sql` ikki sonni chiqaradi: `orders`da shu ID'li buyurtma nechta va yetkazish servisining `deliveries`
jadvalida u uchun nechta yozuv bor.

**1. Dual write: COMMIT, keyin POST — orasida SIGKILL.**

```console
$ go run ./cmd/dualwrite -yol commit-publish -oldir; echo "kod: $?"
buyurtma 43: COMMIT
signal: killed
kod: 1
$ docker compose exec db psql -v id=43 -f /lab/holat.sql
 buyurtma | yetkazish
----------+-----------
        1 |         0
(1 row)
```

`signal: killed` — `go run` bola jarayoni SIGKILL bilan oʻlganini aytadi (`os.ProcessState.String`) va oʻzi 1 kodi
bilan chiqadi. Buyurtma bor, yetkazish servisi u haqda hech narsa olmagan.

**2. Teskari tartib: POST, keyin COMMIT — orasida SIGKILL.**

```console
$ go run ./cmd/dualwrite -yol publish-commit -oldir; echo "kod: $?"
buyurtma 44: event yuborildi
signal: killed
kod: 1
$ docker compose exec db psql -v id=44 -f /lab/holat.sql
 buyurtma | yetkazish
----------+-----------
        0 |         1
(1 row)
```

Jarayon oʻldi, ulanish uzildi, Postgres tugamagan transaction'ni bekor qildi: buyurtma 44 yoʻq, yetkazish esa uning
uchun yozuv qildi. (ID 44 qaytib ishlatilmaydi: identity/sequence qiymati ROLLBACK'da qaytmaydi — keyingi buyurtma 45.)

**3. Outbox: o'sha o'lim, event bazada qoladi; relay yuboradi.**

```console
$ go run ./cmd/dualwrite -yol outbox -oldir; echo "kod: $?"
buyurtma 45: COMMIT (event outbox'da)
signal: killed
kod: 1
$ docker compose exec db psql -c 'SELECT id, order_id, type, sent_at FROM outbox'
 id | order_id |     type      | sent_at
----+----------+---------------+---------
  1 |       45 | order.created |
(1 row)
$ go run ./cmd/relay
{"time":"…","level":"INFO","msg":"relay ishga tushdi","url":"http://127.0.0.1:8795/events","listen":true}
{"time":"…","level":"INFO","msg":"event yuborildi","event":1,"type":"order.created","order_id":45,"kechikish":"174ms"}
^C{"time":"…","level":"INFO","msg":"relay toʻxtadi"}
$ docker compose exec db psql -v id=45 -f /lab/holat.sql
 buyurtma | yetkazish
----------+-----------
        1 |         1
(1 row)
```

(`kechikish` bu yerda relay ishga tushishini ham oʻz ichiga oladi: event relay'dan oldin yozilgan.)

**4. Relay POST'dan keyin, COMMIT'dan oldin oʻladi → event ikki marta.**

```console
$ go run ./cmd/dualwrite -yol outbox
buyurtma 46: COMMIT (event outbox'da)
$ go run ./cmd/relay -oldir; echo "kod: $?"
{"time":"…","level":"INFO","msg":"relay ishga tushdi","url":"http://127.0.0.1:8795/events","listen":true}
signal: killed
kod: 1
$ go run ./cmd/relay
{"time":"…","level":"INFO","msg":"relay ishga tushdi",…}
{"time":"…","level":"INFO","msg":"event yuborildi","event":2,"type":"order.created","order_id":46,…}
^C{"time":"…","level":"INFO","msg":"relay toʻxtadi"}
$ docker compose exec db psql -v id=46 -f /lab/holat.sql
 buyurtma | yetkazish
----------+-----------
        1 |         2
(1 row)
```

Yetkazish servisining chiqishi (`_video/yetkazish-1.txt`, `-dedup=false`):

```
yetkazish: 127.0.0.1:8795 tinglayapti · dedup=false
qabul: order.created · buyurtma 44
qabul: event 1 · order.created · buyurtma 45
qabul: event 2 · order.created · buyurtma 46
qabul: event 2 · order.created · buyurtma 46
```

Buyurtma 44'ning event'ida ID yoʻq (`0`, qatorda koʻrsatilmaydi): outbox'siz yoʻlda ID beradigan outbox qatori yoʻq.

**5. Dedup bilan (`go run ./cmd/yetkazish`), oʻsha uch buyruq (buyurtma 47, `relay -oldir`, `relay`).**

```
yetkazish: 127.0.0.1:8795 tinglayapti · dedup=true
qabul: event 3 · order.created · buyurtma 47
takror: event 3 · oʻtkazib yuborildi
```

`holat.sql` 47 uchun: `1 | 1`; `processed_events`da bitta qator, `3`.

**6. Kechikish (Chuqurroq).** Relay ishlab turganda 5 ta buyurtma, orasida 0.1–0.9 s:

| relay | `kechikish` (event yozilgandan POST'gacha) |
|---|---|
| `-listen=false` (navbat boʻsh boʻlsa har 1 s tekshiradi) | 1010, 41, 574, 104, 908 ms |
| `-listen` (standart: `LISTEN outbox`, `outbox.Add`dagi `NOTIFY` COMMIT'dan keyin uygʻotadi) | 13, 13, 14, 13, 13 ms |

Raqamlar har yugurishda boshqa (oldingi yugurishlar: 48 ms … 1.007 s va 8 … 17 ms; 257 … 969 ms va 11 … 14 ms), shakli
oʻsha: soʻrov oraligʻigacha (1 s) va oʻn millisekundlar.

## Kod haqida eslatmalar

- **Relay qulfni COMMIT'gacha ushlaydi** (GB-9.01'dagi lease yoʻq): `Once` bitta transaction'da `Claim` → har event
  uchun POST → `UPDATE … sent_at = now()` → COMMIT. Mijoz har POST javobini 2 s kutadi (`http.Client{Timeout}`); bu butun transaction
  yoki server ishining vaqt chegarasi emas. Relay oʻlsa, ulanish uziladi va Postgres transaction'ni bekor qiladi: qulf yechiladi, `sent_at`
  `NULL`ligicha qoladi — event yana yuboriladi (at-least-once). Uzoq ish uchun bu usul emas, GB-9.01'dagi lease kerak.
- **Bitta POST xato bersa** `Once` toʻxtaydi (`break`): shu paytgacha yuborilganlar COMMIT boʻladi, xato bergan va
  keyingilari keyingi tsiklda. Batch ichida tartib saqlanadi; relay'lar orasidagi tartib — vazifa (TASK.md).
- **Tartib kafolati qayerdan.** Bitta buyurtmaning event'lari orders qatori qulfi ostida yoziladi: `PlaceOrder` qatorni
  yaratadi, `UpdateNote` uni `UPDATE` qiladi (Postgres qator qulfi, GB-5.08). Shuning uchun bitta buyurtmaning keyingi
  event'i oldingisi COMMIT boʻlgandan keyingina yoziladi va `id` tartibi COMMIT tartibiga mos. Boshqa joydan event
  yozsangiz (masalan, qulfsiz), bu kafolat yoʻqoladi.
- **Doimiy rad etish.** Qabul qiluvchi event'ni har safar 4xx bilan rad etsa, u outbox'da qoladi va (vazifadagi tartib
  bilan) shu buyurtmaning keyingi event'larini ham toʻxtatadi. Ishda bunday event'lar alohida koʻriladi (dead letter):
  bu darsda — yoʻq, relay log'ga yozadi va qayta urinaveradi.
- **Tozalash.** `outbox.Cleanup(ctx, pool, keep)` yuborilganiga `keep`dan (relay `-saqlash`, standart 7 kun) koʻp vaqt
  oʻtgan qatorlarni oʻchiradi, yuborilmaganlariga tegmaydi (`NULL < …` rost emas). Relay uni boshlanishda, keyin taxminan soatiga bir marta
  chaqiradi. `processed_events` ham tozalanadi, lekin takror kelishi mumkin boʻlgan muddatdan (relay qayta yuborishi
  mumkin boʻlgan eng uzun vaqt) keyin; bu darsda qabul qiluvchi uni tozalamaydi.
- **LISTEN/NOTIFY — faqat ishora.** `NOTIFY` transaction ichida boʻlsa, faqat COMMIT'dan keyin yetkaziladi; faqat oʻsha paytda
  `LISTEN` qilib turgan seansga boradi. Relay oʻchiq boʻlsa, xabar unga yetmaydi — shuning uchun davriy tekshiruv
  (`-har 1s`) qoladi va kafolat outbox jadvalida.
- **Event ID.** `outbox.id` bozor ichida takrorlanmaydi. Qabul qiluvchi bir nechta manbadan event olsa, kalit
  (manba, id) boʻladi.
- **Outbox'ning boshqa yoʻli.** Relay jadvalni soʻrab turmasdan, Postgres'ning WAL'idan oʻqish mumkin (change data
  capture, masalan Debezium) — bu darsda emas.

## Vazifa

[TASK.md](TASK.md): `outbox.Claim` bitta buyurtmaning keyingi event'ini oldingisi yuborilmaguncha olmasin (`NOT
EXISTS`), ikki relay boʻlganda ham. Tekshirish: `docker compose up -d --wait db && go test ./internal/outbox`.
Javob: `solution/`.

## Manbalar

- Chris Richardson, microservices.io, «Pattern: Transactional outbox» (outbox jadvali biznes yozuvi bilan bitta
  transaction'da; «The Message relay might publish a message more than once»; «a message consumer must be idempotent»;
  xabarlar yuborilgan tartibda): https://microservices.io/patterns/data/transactional-outbox.html
- microservices.io, «Pattern: Idempotent Consumer» («record the IDs of processed messages in the database»):
  https://microservices.io/patterns/communication-style/idempotent-consumer.html
- PostgreSQL 18: NOTIFY («not delivered until and unless the transaction is committed»):
  https://www.postgresql.org/docs/18/sql-notify.html · LISTEN: https://www.postgresql.org/docs/18/sql-listen.html
- PostgreSQL 18: INSERT, ON CONFLICT («ON CONFLICT DO NOTHING simply avoids inserting a row as its alternative action»):
  https://www.postgresql.org/docs/18/sql-insert.html#SQL-ON-CONFLICT
- PostgreSQL 18: SELECT, The Locking Clause (SKIP LOCKED): https://www.postgresql.org/docs/18/sql-select.html#SQL-FOR-UPDATE-SHARE
- PostgreSQL 18: Partial Indexes: https://www.postgresql.org/docs/18/indexes-partial.html ·
  Transactions: https://www.postgresql.org/docs/18/tutorial-transactions.html ·
  Sequence functions (nextval ROLLBACK'da qaytmaydi): https://www.postgresql.org/docs/18/functions-sequence.html
- Go: `os.ProcessState.String` («signal: killed») https://pkg.go.dev/os#ProcessState.String ·
  pgx v5 `Conn.WaitForNotification` https://pkg.go.dev/github.com/jackc/pgx/v5#Conn.WaitForNotification ·
  `pgx.CollectRows` https://pkg.go.dev/github.com/jackc/pgx/v5#CollectRows
- signal(7): SIGKILL ushlab boʻlmaydi: https://man7.org/linux/man-pages/man7/signal.7.html
