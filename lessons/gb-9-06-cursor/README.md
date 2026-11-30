# GB-9.06 · Cursor pagination: OFFSET nega sekinlashadi

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #71"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

9-modulning ("ishonchli backend") oltinchi darsi. Admin paneldagi `GET /admin/orders` GB-9.05 gacha **hamma**
buyurtmani bitta javobda qaytarardi: 2 000 002 buyurtmada — 116 889 227 bayt JSON, har soʻrov 2,1–2,9 s (oʻlchangan).
Bu darsda roʻyxat sahifalarga boʻlinadi:

1. **Barqaror tartib.** `migrations/00012_orders_created_at.sql`: `orders.created_at timestamptz NOT NULL DEFAULT
   now()` va index `(created_at, id)`. `now()` — tranzaksiya boshlangan vaqt: migratsiyadan oldin bor boʻlgan 41 va 42
   bir xil vaqt oldi. Shuning uchun tartib `created_at DESC, id DESC`: teng vaqtni noyob `id` hal qiladi
   (tie-breaker). PostgreSQL hujjati: LIMIT bilan «ORDER BY … that constrains the result rows into a unique order».
2. **LIMIT/OFFSET va uning narxi.** `OFFSET 500000` index bilan ham 500 020 qatorni oʻqib, 500 000 tasini tashlaydi
   (`EXPLAIN (ANALYZE, BUFFERS)`: `rows=500020`, `shared hit=6087`). Vaqt chuqurlikka taxminan mutanosib oʻsadi
   (`cmd/olchov`). Hujjat: «The rows skipped by an OFFSET clause still have to be computed inside the server».
3. **OFFSET toʻgʻrilik xatosi.** Sahifalar orasida yangi buyurtma qoʻshilsa — oldingi sahifaning oxirgi qatori
   keyingisida yana chiqadi; oʻchirilsa — bitta qator hech qaysi sahifada koʻrinmaydi (haqiqiy yugurish quyida).
4. **Keyset (cursor) pagination.** Chegara — oldingi sahifa oxirgi qatorining `(created_at, id)`'si:
   `WHERE (created_at, id) < ($1, $2) ORDER BY created_at DESC, id DESC LIMIT n` — qator solishtirish (row constructor
   comparison), index'da `Index Cond`, bu yugurishda barcha chuqurliklarda ~0,2–0,3 ms. Faqat `created_at < $1` — xato: teng
   vaqtli qator tushib qoladi (41-buyurtma).
5. **Cursor belgisi** (`internal/cursor`): `"v1:n:<created_at, µs>:<id>"` → base64url (`RawURLEncoding`). Mijoz uni
   oʻzi yasamaydi: `next`/`prev` havolasidan oladi. `Decode` har qismini tekshiradi; buzuq yoki eski versiya → `400`.
   base64 — shifrlash emas: oʻzgartirilgan, lekin toʻgʻri belgi faqat boshqa joydan boshlaydi; nimani koʻrish mumkinligini
   ruxsat (admin mux) va `WHERE` hal qiladi.
6. **API:** `GET /admin/orders?limit=20&cursor=…` → `{"items":[…],"next":"…","prev":"…"}`. `store.OrdersPage` `limit+1`
   qator oʻqiydi (ortiqchasi — «yana bormi?»), `prev` uchun teskari soʻrov (`>` va `ASC`) + `slices.Reverse`.
   `limit` 1–100, standart 20.
7. **Narxi:** istalgan sahifaga sakrash yoʻq (faqat next/prev; «yana yuklash» yoki filtr), tezlik uchun shart va tartibga mos index
   kerak; aniq jami qimmat: `count(*)` barcha koʻrinadigan qatorlarni hisoblaydi (index-only scan ham mumkin).
   Taxmin — `pg_class.reltuples`; VACUUM/ANALYZE va ayrim DDL yangilaydi, eskirishi mumkin.

Sahifadagi buyurtma — yangi tur `store.OrderRow` (`id`, `user_id`, `status`, `created_at`, UTC): faqat `orders`
jadvalining ustunlari. GB-6.08'dagi `store.OrderSummary` (`total` bilan) har buyurtma uchun `order_items`ni qoʻshib
yigʻardi; sahifa esa faqat `orders` index'ida yurishi kerak, shuning uchun alohida tur. Jami summa — `GET /orders/{id}`da.

Oldingi darslar: [`gb-9-05-webhook`](../gb-9-05-webhook) (bu papka uning `solution/`idan boshlanadi) ·
[`gb-6-06-buyurtma-kimniki`](../gb-6-06-buyurtma-kimniki) (`orders_user_id_idx`, egasi SQL shartida) · [`gb-6-08-himoyalangan-bozor`](../gb-6-08-himoyalangan-bozor) (admin mux) ·
[`gb-5-05-pgx-pool`](../gb-5-05-pgx-pool) (pgx, `$1` parametrlari) · keyingi dars: `gb-9-07` (cache-aside).

Farqlarni koʻrish: `diff -ru -x solution -x _video -x README.md -x TASK.md ../gb-9-05-webhook/solution .` — `migrations/00012_orders_created_at.sql`,
`buyurtmalar.sql` (+ `compose.yaml`da mount), `internal/cursor/` (+ test), `internal/store/page.go` (`OrderRow`,
`OrdersPage`; vazifa: `UserOrdersPage`) + `page_test.go`, `store.AllOrders` olib tashlandi, `cmd/api/page.go`
(`pageParams`, `orderPage`, `newOrderPage`) + `page_test.go`, `allOrders` handler, `problem.go` (`cursor.ErrBad`,
`errBadLimit` → 400), `royxat_test.go` (sahifa shakli), `cmd/olchov`, `cmd/tekshir` testi (kamida 12-migratsiya),
portlar (`gb906`: db `127.0.0.1:5596`, tiklash `5696`, `go run ./cmd/api` → `:8806`, yetkazish `8807`, compose api `8808`) —
shuning uchun `.env.example`, `compose.yaml`, `internal/pgtest/pgtest.go` (`LabURL`), `internal/events/events.go`,
`cmd/{dualwrite,relay,tolov,yetkazish}` va `cmd/api/{config,log}_test.go`dagi port raqamlari ham oʻzgargan.

## Vazifa

[TASK.md](TASK.md): `GET /orders` (xaridorning oʻz buyurtmalari) ham keyset bilan — `store.UserOrdersPage`, handler va
`(user_id, created_at, id)` index (`00013`). Tekshirish: `docker compose up -d --wait db && go test ./...`.
Javob: [`solution/`](solution/).

## Laboratoriya

```bash
docker compose up -d --wait db
cp .env.example .env && set -a; . ./.env; set +a     # PAROL → bozor-lab (.env gitga tushmaydi: oʻzingiz yaratasiz)
go run ./_video/tayyorla                              # GB-9.05 holati: migratsiyalar 11-gacha + seed.sql
export GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations   # GB-5.06
goose up                                              # 00012
docker compose exec db psql -v n=2000000 -f /lab/buyurtmalar.sql   # ~40 s, jadval ~130 MB, index ~60 MB
docker compose exec db psql                           # psql seansi: quyidagi SQL'lar
go run ./cmd/olchov                                   # OFFSET va keyset, 21 marta, mediana
go run ./cmd/api                                      # 1-terminal: :8806
```

Hammasini bitta skript bilan: `bash _video/chiqishlar.sh > _video/chiqishlar.txt` (~3 daqiqa; baza qaytadan
tayyorlanadi; «oldin» oʻlchovi uchun `../gb-9-05-webhook/solution` API'sini ham shu bazada ishga tushiradi).
Tozalash: `docker compose down -v` (faqat shu papkaning `gb906` konteynerlari va volume'lari).

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi [`_video/chiqishlar.sh`](_video/chiqishlar.sh) bilan shu kompyuterda, 2026-11-30: go1.27.4 linux/amd64,
`CGO_ENABLED=0`, postgres:18-alpine (PostgreSQL 18.7), goose v3.30.2. Toʻliq chiqish:
[`_video/chiqishlar.txt`](_video/chiqishlar.txt), API log'i — `_video/api.txt`. Vaqtlar umumiy (boshqa ishlar ham
ketayotgan) kompyuterda: vaqtlar va buffer murojaatlari (hit/read/written) yugurishdan yugurishga oʻzgaradi;
qator natijalari shu maʼlumot va amallar ketma-ketligida takrorlanadi.

**1. Migratsiya va 2 mln buyurtma.**

```console
$ goose up
… OK   00012_orders_created_at.sql (11.55ms)
… goose: successfully migrated database to version: 12
$ docker compose exec db psql -v n=2000000 -f /lab/buyurtmalar.sql
INSERT 0 2000000
VACUUM
```

**2. 41 va 42 — bir xil vaqt** (ALTER vaqtidagi `now()`; vaqt har yugurishda boshqa).

```console
=> SELECT id, created_at FROM orders ORDER BY created_at DESC, id DESC LIMIT 3;
   id    |          created_at
---------+-------------------------------
      42 | 2026-11-30 12:42:57.666142+00
      41 | 2026-11-30 12:42:57.666142+00
 2000042 | 2026-10-29 22:26:40+00
```

**3. OFFSET 500 000** (ikkinchi yugurish — kesh issiq; birinchisida `read=1916`, 333 ms).

```console
=> EXPLAIN (ANALYZE, BUFFERS, COSTS OFF) SELECT * FROM orders ORDER BY created_at DESC, id DESC LIMIT 20 OFFSET 500000;
 Limit (actual time=75.484..75.489 rows=20.00 loops=1)
   Buffers: shared hit=6087
   ->  Index Scan Backward using orders_created_at_id_idx on orders (actual time=0.030..62.264 rows=500020.00 loops=1)
         Index Searches: 1
         Buffers: shared hit=6087
 Planning:
   Buffers: shared hit=129
 Planning Time: 0.910 ms
 Execution Time: 75.528 ms
```

PostgreSQL 18'da `EXPLAIN ANALYZE` `BUFFERS`ni oʻzi qoʻshadi (release notes); videoda u aniq yozilgan. `COSTS OFF` —
rejalashtiruvchi taxminlarini (`cost=…`) yashiradi. `Index Searches` — PG 18'da qoʻshilgan qator: index'ga necha marta
kirildi.

**4. Chuqurlik boʻyicha (Go'dan, `pgx`, 21 marta, mediana).**

```console
$ go run ./cmd/olchov -usul offset
 chuqurlik     OFFSET
         0    0.21 ms
     10000    1.58 ms
    500000   43.83 ms
   1000000   94.59 ms
```

Bu yugurishda `EXPLAIN ANALYZE` vaqti kattaroq: tugunlarni oʻlchash qoʻshimcha vaqt oladi (PostgreSQL hujjati, «Caveats»).

**5. OFFSET sahifalar orasida.**

```console
=> SELECT id FROM orders ORDER BY created_at DESC, id DESC LIMIT 3 OFFSET 0;
 42, 41, 2000042
=> INSERT INTO orders (user_id) VALUES (1) RETURNING id;
 2000043
=> SELECT id FROM orders ORDER BY created_at DESC, id DESC LIMIT 3 OFFSET 3;
 2000042, 2000041, 2000040          ← 2000042 yana
=> DELETE FROM orders WHERE id = 2000043;
DELETE 1
=> SELECT id FROM orders ORDER BY created_at DESC, id DESC LIMIT 3 OFFSET 6;
 2000038, 2000037, 2000036          ← 2000039 hech qaysi sahifada yoʻq
```

(psql chiqishi bu yerda bir qatorga yigʻilgan; toʻliq shakli `_video/chiqishlar.txt`da.)

**6. Xato: cursor faqat `created_at`.**

```console
=> SELECT id, created_at FROM orders ORDER BY created_at DESC LIMIT 1;
 42 | 2026-11-30 12:42:57.666142+00
=> SELECT id FROM orders WHERE created_at < '2026-11-30 12:42:57.666142+00' ORDER BY created_at DESC LIMIT 1;
 2000042                            ← 41 tushib qoldi
=> SELECT id FROM orders WHERE (created_at, id) < ('2026-11-30 12:42:57.666142+00', 42) ORDER BY created_at DESC, id DESC LIMIT 1;
 41
```

**7. Keyset, 500 000-qatordan keyin** (chegara: `2026-10-22 16:50:03.75+00`, `1500045` — 500 000-qator).

```console
=> EXPLAIN (ANALYZE, BUFFERS, COSTS OFF) SELECT * FROM orders WHERE (created_at, id) < ('2026-10-22 16:50:03.75+00', 1500045) ORDER BY created_at DESC, id DESC LIMIT 20;
 Limit (actual time=0.032..0.038 rows=20.00 loops=1)
   Buffers: shared hit=5
   ->  Index Scan Backward using orders_created_at_id_idx on orders (actual time=0.031..0.035 rows=20.00 loops=1)
         Index Cond: (ROW(created_at, id) < ROW('2026-10-22 16:50:03.75+00'::timestamp with time zone, 1500045))
         Index Searches: 1
         Buffers: shared hit=5
 Planning:
   Buffers: shared hit=128
 Planning Time: 0.751 ms
 Execution Time: 0.098 ms
$ go run ./cmd/olchov
 chuqurlik     OFFSET     keyset
         0    0.22 ms    0.32 ms
     10000    1.50 ms    0.27 ms
    500000   46.03 ms    0.20 ms
   1000000   88.20 ms    0.26 ms
```

**8. API: sahifalar, orada yangi buyurtma, buzuq belgi.**

```console
$ curl -s -c admin.txt --json '{"email":"admin@bozor.test","password":"qovun-anjir-tut-uzum-31"}' localhost:8806/login
{"id":3,"email":"admin@bozor.test","role":"admin"}
$ curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq '.items[0], .next'
{
  "id": 42,
  "user_id": 2,
  "status": "yangi",
  "created_at": "2026-11-30T12:42:57.666142Z"
}
"/admin/orders?limit=3&cursor=djE6bjoxNzkzMzEyODAwMDAwMDAwOjIwMDAwNDI"
$ N=$(curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq -r .next)
$ docker compose exec db psql -c 'INSERT INTO orders (user_id) VALUES (2) RETURNING id'
 2000044
$ curl -s -b admin.txt "localhost:8806$N" | jq -c '[.items[].id], .prev'
[2000041,2000040,2000039]
"/admin/orders?limit=3&cursor=djE6cDoxNzkzMzEyNzk4NzUwMDAwOjIwMDAwNDE"
$ curl -s -b admin.txt 'localhost:8806/admin/orders?cursor=bozor'
{"type":"about:blank","title":"Bad Request","status":400,"detail":"cursor notoʻgʻri: next/prev havolasini oʻzgartirmay oching","request_id":"3HT6UVW4RMB5LVEUHM2QR4TUU3"}
```

Belgi ichida: `djE6bjoxNzkzMzEyODAwMDAwMDAwOjIwMDAwNDI` → `v1:n:1793312800000000:2000042` (2026-10-29 22:26:40 UTC,
mikrosekundlarda). `prev` havolasi (`v1:p:…`) bilan orqaga: `[42,41,2000042]`.

**9. Jami son: `count(*)` va taxmin.**

```console
=> \timing on
Timing is on.
=> SELECT count(*) FROM orders;
 2000003
Time: 33.836 ms
=> SELECT reltuples::bigint FROM pg_class WHERE relname = 'orders';
 2000002
Time: 0.602 ms
```

`reltuples` — rejalashtiruvchining taxmini, `VACUUM`, `ANALYZE` va baʼzi DDL (masalan, `CREATE INDEX`) yangilaydi:
bu yugurishda oxirgi `INSERT` unda yoʻq; avtomatik yangilash keyin uni hisobga olishi mumkin.
Nom bilan birga sxemani ham cheklang:

```sql
SELECT reltuples::bigint FROM pg_class
WHERE relname = 'orders' AND relnamespace = 'public'::regnamespace;
```

`relnamespace` sxemani bildiradi; `::regnamespace` nomidan OID raqamini oladi. Bu soʻrov ham 2 000 002 qaytardi
(aniqlik tekshiruvida 2.593 ms); yuqoridagi 0.602 ms dastlabki soʻrovdan saqlangan.

## Kod haqida eslatmalar

- **Nega `(created_at, id)`, `id` emas?** Tartib biznes maʼnosida «yangisi birinchi». ID'lar ham koʻpincha shu
  tartibda, lekin import, qayta urinish yoki bir nechta yozuvchi bilan ID tartibi va vaqt tartibi ajralishi mumkin;
  bu yerda import qilingan tarixning ID'lari (43…) 41–42 dan katta, vaqti esa eski. Sahifalash qaysi tartib boʻlsa
  ham bir xil ishlaydi: muhimi — tartib yagona (tie-breaker); tezlikka shart va tartibga mos index kerak.
  Masalan, tenglik bilan cheklangan `user_id` oldinda kelishi mumkin.
- **Index yoʻnalishi.** Index `(created_at, id)` oʻsish tartibida; `ORDER BY created_at DESC, id DESC`ni Postgres uni
  oxiridan oʻqib beradi (`Index Scan Backward`, hujjat: «The index can also be scanned backward»). Aralash tartib
  (`created_at DESC, id ASC`) uchun index ham aralash boʻlishi kerak edi — shuning uchun ikkala ustun bir yoʻnalishda.
- **Mikrosekund.** `timestamptz` mikrosekundgacha saqlanadi; belgi ham `UnixMicro`. Millisekundga yaxlitlash vaqt
  chegarasini siljitadi: pastga boʻlsa qator tushishi, yuqoriga boʻlsa takrorlanishi mumkin; `id` oʻzgarmaydi.
- **`limit+1`.** «Keyingi sahifa bormi?» uchun `count(*)` emas, bitta ortiqcha qator: `more = len(rows) > limit`.
- **`prev`.** Orqaga: `(created_at, id) > chegara ORDER BY created_at, id LIMIT n+1` (chegaraga eng yaqinlari) →
  `slices.Reverse` — ekranda har doim yangisi birinchi. Bu hozirgi bazadan qayta soʻrov, avvalgi sahifa nusxasi emas.
- **Ishlab turgan katta jadvalda** `CREATE INDEX` jadvalga yozishni toʻxtatib turadi; u yerda `CREATE INDEX
  CONCURRENTLY` alohida goose faylida, boshida `-- +goose NO TRANSACTION` bilan: `CONCURRENTLY` tranzaksiya ichida
  ishlamaydi (GB-6.06 README). `ADD COLUMN … DEFAULT now()` esa PostgreSQL
  11+ da jadvalni qayta yozmaydi: qiymat bir marta hisoblanib, metadata'da saqlanadi (ALTER TABLE hujjati) — aynan
  shuning uchun eski qatorlar bir xil vaqt oladi.
- **Kech commit qilingan uzun tranzaksiya.** `now()` — tranzaksiya *boshlangan* vaqt. Uzoq davom etgan tranzaksiya
  commit qilinganda uning qatori allaqachon koʻrsatilgan qatorlardan «eskiroq» boʻlib chiqadi: sahifalar oʻsha joydan
  oʻtib ketgan mijoz uni koʻrmaydi (identity ID ham shunday: u INSERT paytida beriladi, commit paytida emas). Admin
  roʻyxati uchun bu qabul qilinadi; hech narsa tushib qolmasligi shart boʻlgan oqimda (masalan, «yangi event'lar»)
  eng yangi bir necha soniyani qayta oʻqish yoki boshqa mexanizm kerak.
- **Boʻsh sahifa.** Chegaradan keyingi hamma qator oʻchirilgan boʻlsa, javob `{"items":[]}` — havolasiz: mijoz
  oldingi sahifasini allaqachon koʻrsatgan. Chegara qatori oʻchirilsa ham belgi ishlaydi: `WHERE` qiymatlar bilan
  solishtiradi, qator bormi-yoʻqmi muhim emas.
- **Belgidagi vaqt** uchun API 1–9999-yilni qabul qiladi (`Decode`); Postgres oraligʻi kengroq.
  Tekshiruvdan oʻtmagan vaqt → 400 (`TestPageParamsBad`); ixtiyoriy int64 mikrosekund Postgres oraligʻidan ham chiqishi mumkin.
- **Belgi imzolanmagan.** Bu yerda kerak emas: belgi faqat joy, ruxsat tekshiruvi undan oldin. Belgi ichida
  maxfiy yoki ruxsatga taʼsir qiladigan narsa boʻlsa (masalan, filtr), uni HMAC bilan imzolang (GB-6.05, GB-9.05).

## Manbalar

- PostgreSQL 18, LIMIT and OFFSET — https://www.postgresql.org/docs/18/queries-limit.html («The rows skipped by an
  OFFSET clause still have to be computed inside the server; therefore a large OFFSET might be inefficient.»; «it is
  important to use an ORDER BY clause that constrains the result rows into a unique order»).
- PostgreSQL 18, Row Constructor Comparison — https://www.postgresql.org/docs/18/functions-comparisons.html#ROW-WISE-COMPARISON
  («the row elements are compared left-to-right, stopping as soon as an unequal or null pair of elements is found»).
- PostgreSQL 18, Indexes and ORDER BY — https://www.postgresql.org/docs/18/indexes-ordering.html; Multicolumn
  Indexes — https://www.postgresql.org/docs/18/indexes-multicolumn.html.
- PostgreSQL 18, Using EXPLAIN — https://www.postgresql.org/docs/18/using-explain.html (actual time — ms, loops,
  Index Searches, measurement overhead); EXPLAIN — https://www.postgresql.org/docs/18/sql-explain.html (BUFFERS: «A
  hit means that a read was avoided because the block was found already in cache»); Release 18 — «Automatically
  include BUFFERS output in EXPLAIN ANALYZE».
- PostgreSQL 18, pg_class.reltuples — https://www.postgresql.org/docs/18/catalog-pg-class.html («only an estimate
  used by the planner»); Current Date/Time (`now()` — start of current transaction) —
  https://www.postgresql.org/docs/18/functions-datetime.html#FUNCTIONS-DATETIME-CURRENT; ALTER TABLE (ADD COLUMN with
  a non-volatile DEFAULT) — https://www.postgresql.org/docs/18/sql-altertable.html.
- Markus Winand, «We need tool support for keyset pagination» — https://use-the-index-luke.com/no-offset
  (seek method / keyset pagination; «you cannot directly navigate to arbitrary pages»).
- Go `encoding/base64` (`RawURLEncoding`) — https://pkg.go.dev/encoding/base64; RFC 4648 §5 (base64url) —
  https://www.rfc-editor.org/rfc/rfc4648#section-5; Go `time.Time.UnixMicro` — https://pkg.go.dev/time#Time.UnixMicro.
