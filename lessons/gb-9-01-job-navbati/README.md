# GB-9.01 · Xotiradagi job yoʻqoladi: Postgres'da durable job va `SKIP LOCKED`

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #66"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

9-modulning ("ishonchli backend") birinchi darsi. GB-8.03'da buyurtma cheki goroutine'da ketardi va server toʻxtashda
uni muddatgacha kutardi (`a.bg.Go` + `waitBG`); ish shu muddat ichida tugashi kerak. `kill -9` (SIGKILL), xotira tugashi,
server oʻchishi yoki Shutdown muddati tugashida chek yoʻqoladi va buni hech kim bilmaydi: buyurtma bazada, chekning izi
yoʻq. Chek yuborish bu yerda simulyatsiya: kutish va `chek yuborildi` log qatori. Bu darsda:

1. yoʻqolishni haqiqatda koʻrish: `./buyurtma.sh 8791 && pkill -9 -x api` → `201`, log'da `chek yuborildi` yoʻq,
   `kod: 137` (128 + 9), buyurtma esa bazada;
2. **jobs jadvali** (`migrations/00008_jobs.sql`): `kind`, `payload jsonb`, `status`, `attempts`, `run_at`, `locked_at`,
   `locked_by`; `jobs.Enqueue` buyurtma bilan **bitta transaction'da** (`PlaceOrder`): ikkalasi yoki hech biri;
3. **`SELECT … FOR UPDATE SKIP LOCKED`**: ikki psql seansida, keyin Go'da (`jobs.Claim`) va alohida jarayon `cmd/worker`;
   ikki worker, 201 job: A 100, B 101, hammasida `attempts = 1`;
4. tez-tez uchraydigan xato: qulfsiz `SELECT` → bir xil job ikki marta olinadi (haqiqiy sonlar);
5. **lease**: worker B job'ni olib oʻldi (`kill -9`) → job `ishlanmoqda`da qoldi → `locked_at < now() - lease` boʻlgach
   worker A uni oladi (`attempts = 2`). Bu **at-least-once**: GB-9.03 (idempotency key) va GB-9.04 (outbox) shunga quriladi.

Oldingi darslar: [`gb-8-07-zaxira-tiklash`](../gb-8-07-zaxira-tiklash) (bu papka uning `solution/`idan boshlanadi) ·
[`gb-8-03-graceful-shutdown`](../gb-8-03-graceful-shutdown) (chek goroutine'da, `waitBG`, SIGKILL) ·
[`gb-5-08-ikki-xaridor`](../gb-5-08-ikki-xaridor) (`FOR UPDATE`, ikki psql seansi) ·
[`gb-5-07-transaction`](../gb-5-07-transaction) · [`gb-7-04-worker-errgroup`](../gb-7-04-worker-errgroup) (xotiradagi worker'lar) ·
keyingi dars: `gb-9-02` (retry: backoff, jitter, retry budget). Bu papka gb-8-07 snapshot'idan boshlanadi (GB-8.08 — bozor v1 — parallel yozilmoqda).

Farqlarni koʻrish: `diff -ru ../gb-8-07-zaxira-tiklash/solution .` — yangi `migrations/00008_jobs.sql`,
`internal/jobs/` (`jobs.go`, `jobs_test.go`), `cmd/worker/` (`main.go`, `worker_test.go`), `navbat.sql`, `buyurtma.sh`
(GB-8.03'dan); `internal/store/orders.go`da `PlaceOrder` job'ni ham yozadi; `cmd/api`dan chek (`receipt.go`, `bg`,
`waitBG`, `TestReceiptOwned`, GB-8.03'ning `TestWaitBG…` vazifasi) olib tashlandi — API endi fon ishini oʻzi qilmaydi;
`Dockerfile` ikki binary quradi (`/api`, `/worker`), `compose.yaml`da `worker` servisi va `/lab/navbat.sql`;
`cmd/tekshir` `jobs` jadvalini ham sanaydi (migratsiya 8); `seed.sql` `jobs`ni ham tozalaydi. Laboratoriya Postgres'i
`127.0.0.1:5591` (compose loyihasi `gb901`), API videoda `:8791`.

## Laboratoriya

```bash
docker compose up -d --wait db
cp .env.example .env                    # PAROL → bozor-lab
set -a; . ./.env; set +a                # DATABASE_URL muhitga (GB-8.01)
export GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations   # GB-5.06
goose up
docker compose exec db psql -f /lab/seed.sql
go build ./cmd/api && go build ./cmd/worker
```

`go build ./cmd/api ./cmd/worker` (ikki paket bitta buyruqda) binary **yozmaydi**, faqat kompilyatsiyani tekshiradi:
ikki binary uchun ikki buyruq yoki `go build -o . ./cmd/...`.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi `_video/chiqishlar.sh` bilan shu kompyuterda qayta ishga tushirilgan: go1.27.4 linux/amd64, `CGO_ENABLED=0`,
Docker Engine 29.8.1, Compose 5.4.0, PostgreSQL 18.7 (`postgres:18-alpine`). Toʻliq chiqish:
[`_video/chiqishlar.txt`](_video/chiqishlar.txt) (log'dagi vaqt soniyagacha qisqartirilgan). Skript terminallarni fon
jarayonlari bilan takrorlaydi; 1-bosqichdagi «eski» API — GB-8.07'ning kodi (`../gb-8-07-zaxira-tiklash/solution`).

**1. Chek xotirada: `kill -9`.**

```console
$ ./api -port 8791; echo "kod: $?"                       # 1-terminal (GB-8.07'ning API'si)
…
{"time":"11:07:15","level":"INFO","msg":"soʻrov",…,"method":"POST","path":"/orders","status":201,…}
kod: 137
$ ./buyurtma.sh 8791 && pkill -9 -x api                   # 2-terminal
POST /orders → 201
$ docker compose exec db psql -c 'SELECT id, status FROM orders ORDER BY id DESC LIMIT 1'
 id | status
----+--------
 43 | yangi
(1 row)
```

`chek yuborildi` qatori yoʻq: `sendReceipt` 2 soniya kutardi, jarayon esa birinchi millisekundlarda oʻldi. `137` =
128 + 9: jarayonni 9-signal (SIGKILL) oʻldirdi (shell shunday yozadi). SIGKILL'ni dastur ushlay olmaydi: `defer`,
Shutdown, `waitBG` — hech biri ishlamaydi. Xuddi shu natija: xotira tugab yadro jarayonni oʻldirsa (OOM killer), server
oʻchsa yoki `docker stop` 10 soniyadan keyin SIGKILL yuborsa ham tugamagan ish yoʻqoladi. Shutdown muddati
(`shutdownTimeout`) tugashi SIGKILL emas: dastur oʻzi chiqadi, qolgan goroutine'lar kutilmaydi.

**2. jobs jadvali.**

```sql
CREATE TABLE jobs (
    id        bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind      text        NOT NULL,                       -- ish turi: 'chek'
    payload   jsonb       NOT NULL,                       -- ish uchun maʼlumot: {"order_id": 44}
    status    text        NOT NULL DEFAULT 'kutmoqda',    -- kutmoqda → ishlanmoqda → bajarildi | xato
    attempts  integer     NOT NULL DEFAULT 0,             -- necha marta olingan
    run_at    timestamptz NOT NULL DEFAULT now(),         -- qachondan bajarish mumkin
    locked_at timestamptz,                                -- worker qachon olgan (lease boshi)
    locked_by text,                                       -- qaysi worker
    CHECK (status IN ('kutmoqda', 'ishlanmoqda', 'bajarildi', 'xato'))
);
CREATE INDEX jobs_ready_idx ON jobs (id) WHERE status IN ('kutmoqda', 'ishlanmoqda');
```

`jsonb` — Postgres JSON'ni tekshirib, ikkilik (decomposed binary) shaklda saqlaydi: qayta tahlil qilmasdan
oʻqiladi (kalitlar tartibi, boʻsh joylar va takroriy kalitlar saqlanmaydi). `timestamptz` — aniq lahza, UTC'da
saqlanadi (GB-6.04). **Partial** indeks faqat `kutmoqda` / `ishlanmoqda` holatlarini qamraydi; jismoniy hajmi
oʻzgarmas emas: eski versiyalar va boʻsh joy qolishi mumkin. Kelajakdagi `run_at` yoki band qatorlar baribir
koʻrib oʻtiladi: navbat katta boʻlsa, `EXPLAIN` bilan oʻlchang.

`PlaceOrder` (`internal/store/orders.go`), `COMMIT`dan oldin:

```go
err = jobs.Enqueue(ctx, tx, "chek", jobs.Receipt{OrderID: o.ID})
```

`Enqueue` `pgx.Tx` oladi, pool emas: job buyurtma bilan birga yoziladi yoki birga bekor boʻladi (`TestPlaceOrderEnqueuesReceipt`:
qoldiq yetmagan buyurtmadan keyin `jobs`da qator yoʻq). Job'ni `COMMIT`dan **keyin** alohida yozish — xato: ikkisi orasida
jarayon oʻlsa, yana yoʻqoladi.

```console
$ goose up
… OK   00008_jobs.sql (5.63ms)
… goose: successfully migrated database to version: 8
$ ./buyurtma.sh 8791 && pkill -9 -x api
POST /orders → 201
$ docker compose exec db psql -c 'SELECT id, kind, payload, status, attempts FROM jobs'
 id | kind |     payload      |  status  | attempts
----+------+------------------+----------+----------
  1 | chek | {"order_id": 44} | kutmoqda |        0
(1 row)
```

**3. `FOR UPDATE SKIP LOCKED`: ikki psql seansi** (`_video/sessions.py`, har seans — alohida `docker compose exec -T db psql`).

```console
$ docker compose exec db psql -v n=200 -f /lab/navbat.sql      # sinov uchun 200 ta job (psql oʻzgaruvchisi n)
INSERT 0 200
[A] BEGIN;
[A] SELECT id FROM jobs ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED;     → 1
[B] BEGIN;
[B] SELECT id FROM jobs ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED;     → 2   (1 qulflangan: oʻtkazib yuborildi)
[B] ROLLBACK; BEGIN;
[B] SELECT id FROM jobs ORDER BY id LIMIT 1 FOR UPDATE;                 → kutadi (2 s javob yoʻq)
[A] ROLLBACK;                                                            → B: 1
```

Hujjat (PostgreSQL 18, SELECT, «The Locking Clause»): *«With SKIP LOCKED, any selected rows that cannot be immediately
locked are skipped. Skipping locked rows provides an inconsistent view of the data, so this is not suitable for general
purpose work, but can be used to avoid lock contention with multiple consumers accessing a queue-like table.»* Yaʼni:
oddiy soʻrovlar uchun emas (natija «hamma qator» emas), navbat jadvali uchun — mos. `LIMIT 1` qaytgan qatorlarni
sanaydi: B'da band 1 oʻtkazildi va 2 qaytdi (*«If a LIMIT is used, locking stops once enough rows have been returned»*).
Qulf transaction oxirigacha turadi (*«Row-level locks are released at transaction end»*). `NOWAIT` esa kutish oʻrniga
xato beradi.

`jobs.Claim` (`internal/jobs/jobs.go`) bitta transaction'da: `SELECT … FOR UPDATE SKIP LOCKED` tayyor job'ni qulflaydi,
`UPDATE … SET status = 'ishlanmoqda', locked_at = now(), locked_by = $2, attempts = attempts + 1` uni band qiladi,
`COMMIT`. Qulf qisqa (millisekundlar), ish esa transaction'dan **tashqarida** bajariladi: uzoq ish ulanishni va
transaction'ni ochiq ushlab turmaydi.

**4. Ikki worker** (1- va 2-terminal; `-ish 50ms` — bitta chek 50 ms, sinov tez boʻlsin):

```console
$ go build ./cmd/worker && ./worker -nom A -ish 50ms
{"time":"11:07:22","level":"INFO","msg":"worker ishga tushdi","worker":"A","lease":"30s"}
{"time":"11:07:22","level":"INFO","msg":"job olindi","worker":"A","job":1,"kind":"chek","attempts":1}
{"time":"11:07:22","level":"INFO","msg":"chek yuborildi","worker":"A","job":1,"order_id":44,"attempts":1}
…
^C{"time":"11:07:28","level":"INFO","msg":"worker toʻxtadi","worker":"A"}
$ docker compose exec db psql -c 'SELECT locked_by, status, attempts, count(*) FROM jobs GROUP BY locked_by, status, attempts ORDER BY locked_by'
 locked_by |  status   | attempts | count
-----------+-----------+----------+-------
 A         | bajarildi |        1 |   100
 B         | bajarildi |        1 |   101
(2 rows)
```

201 job (1 haqiqiy buyurtma + 200 sinov) 5.5 soniyada; log'da `chek yuborildi`: A 100, B 101. Job'ni ikki worker
olganida `attempts` 2 boʻlardi (har `Claim` uni oshiradi, `UPDATE` qatorni qulflaydi, ikki oshirish yoʻqolmaydi).

**5. Xato: qulfsiz `SELECT`** (`FOR UPDATE SKIP LOCKED` qatori olib tashlangan; skript buni vaqtincha qiladi):

```console
$ docker compose exec db psql -c 'TRUNCATE jobs'
$ docker compose exec db psql -v n=200 -f /lab/navbat.sql
$ docker compose exec db psql -c 'SELECT locked_by, status, attempts, count(*) FROM jobs GROUP BY locked_by, status, attempts ORDER BY locked_by, attempts'
 locked_by |  status   | attempts | count
-----------+-----------+----------+-------
 A         | bajarildi |        1 |     4
 B         | bajarildi |        1 |     4
 B         | bajarildi |        2 |   192
(3 rows)
```

200 job uchun 392 chek (A 196, B 196). A va B bir xil eng kichik `id`ni oʻqiydi (A hali `COMMIT` qilmagan, B uni
`kutmoqda` koʻradi); A `UPDATE` qiladi (qator qulflanadi), B'ning `UPDATE`i A'ning `COMMIT`ini kutadi va keyin oʻsha
qatorni yana yangilaydi (`WHERE id = $1` hali toʻgʻri; READ COMMITTED). Son har safar boshqa:
[`_video/xato-urinishlar.sh`](_video/xato-urinishlar.sh) yana olti marta ishga tushirdi
([`xato-urinishlar.txt`](_video/xato-urinishlar.txt)): 60, 110, 122, 194, 160, 160 job ikki marta. Bitta worker bilan
test buni koʻrsatmaydi.

**6. Worker oʻldi: lease.**

```console
$ ./worker -nom B -lease 10s; echo "kod: $?"                                   # 1-terminal
{"time":"11:07:39",…,"msg":"worker ishga tushdi","worker":"B","lease":"10s"}
{"time":"11:07:41",…,"msg":"job olindi","worker":"B","job":402,"kind":"chek","attempts":1}
kod: 137
$ docker compose exec db psql -v n=1 -f /lab/navbat.sql && sleep 1.5 && pkill -9 -x worker   # 2-terminal
INSERT 0 1
$ docker compose exec db psql -c 'SELECT id, status, attempts, locked_by FROM jobs'
 id  |   status    | attempts | locked_by
-----+-------------+----------+-----------
 402 | ishlanmoqda |        1 | B
(1 row)
$ ./worker -nom A -lease 10s                                                    # 1-terminal
{"time":"11:07:42",…,"msg":"worker ishga tushdi","worker":"A","lease":"10s"}
{"time":"11:07:51",…,"msg":"job olindi","worker":"A","job":402,"kind":"chek","attempts":2}
{"time":"11:07:53",…,"msg":"chek yuborildi","worker":"A","job":402,"order_id":1,"attempts":2}
```

`Claim`ning `WHERE`i: `(status = 'kutmoqda' AND run_at <= now()) OR (status = 'ishlanmoqda' AND locked_at < now() -
$1::interval)`. `$1` — qayta olayotgan worker'ning lease qiymati, Go'dagi `time.Duration` (pgx uni `interval`ga aylantiradi). Vaqtni Postgres'ning `now()`i
hisoblaydi: worker'lar soatining farqi rol oʻynamaydi.

**At-least-once.** B chekni yuborib, `Done`ga ulgurmay oʻlsa, A uni yana yuborishi mumkin. Takror bajarilish mumkin; muvaffaqiyat kafolatlanmaydi:
`MaxAttempts` chegarasida job `xato` holatida qolishi mumkin. Shuning uchun ish idempotent boʻlsin (GB-9.03: idempotency key); boshqa tizimga
xabar yuborish — transactional outbox (GB-9.04), u shu jadval va shu worker ustiga quriladi.

**Lease uzunligi — kafolat emas.** Lease odatdagi ishdan ancha uzun boʻlsin: aks holda sogʻ worker ishlayotgan job'ni
boshqasi olib ketadi (chek ikki marta). `cmd/worker` `-lease` `-ish`dan qisqa yoki teng boʻlsa ishga tushmaydi. Lekin
haqiqiy ish cheksiz choʻzilishi mumkin (tashqi servis javob bermadi, GC pauzasi, tarmoq): lease buni toʻxtatmaydi.
Vazifadagi `Done` tekshiruvi (`attempts` — olish belgisi, fencing token) faqat **jadvaldagi qatorni** himoya qiladi:
kech qolgan worker uni buzolmaydi. Allaqachon yuborilgan chekni esa qaytarib boʻlmaydi — shuning uchun GB-9.03
(idempotency). Uzun ishlar uchun worker ish davomida `locked_at`ni yangilab turadi (heartbeat) — bu darsda yoʻq.

**Zaharli job.** Har safar worker'ni yiqitadigan job (panic, xotira tugashi) lease orqali qaytaverardi. Ikki himoya:
`handle` panic'ni `recover` bilan xatoga aylantiradi (job `Fail`), `Claim` esa `attempts` `MaxAttempts`dan (5) oshgan job'ni
`xato` holatiga oʻtkazadi va `ErrGaveUp` qaytaradi (`TestClaimGivesUp`).

## Chuqurroq

- **Bajarilgan job'larni tozalash.** `bajarildi` qatorlar jadvalda qoladi; vaqti-vaqti bilan oʻchiring
  (`DELETE FROM jobs WHERE status = 'bajarildi' AND locked_at < now() - interval '7 days'`) yoki arxivga koʻchiring.
- **Soʻrash oʻrniga uygʻotish.** Worker har soniyada `Claim` qiladi (`pollEvery`). `LISTEN`/`NOTIFY` bilan yangi job
  kelganda Postgres worker'ni uygʻotadi; soʻrash baribir zaxira sifatida qoladi (bildirishnoma yoʻqolishi mumkin).
- **Boshqa yoʻl: transaction ish davomida ochiq.** `BEGIN; SELECT … FOR UPDATE SKIP LOCKED; <ish>; UPDATE … 'bajarildi';
  COMMIT` — ulanish uzilgani aniqlangach, Postgres transaction'ni bekor qilib qulfni yechadi (lease kerak
  emas); uzilish darhol aniqlanishi shart emas. Narxi: har ishlayotgan job — bitta band ulanish va uzoq ochiq transaction (VACUUM eski qator versiyalarini
  tozalay olmaydi). Qisqa ishlar uchun mos; bu darsdagi lease usuli — tashqi servisga boradigan ishlar uchun.
- **Tayyor kutubxonalar.** Go'da Postgres ustidagi navbatlar shu gʻoyada: masalan, River (`riverqueue/river`). Ichini
  bilish uchun avval oʻzingiz yozing.
- **Retry.** `Fail` job'ni 1 daqiqadan keyin qaytaradi, 5 urinishdan keyin `xato` (lease orqali qaytganlari ham — `Claim`). Qachon va necha marta — GB-9.02
  (exponential backoff, jitter, retry budget).

## Vazifa

[TASK.md](TASK.md): `Done` boshqa olishga oʻtgan job uchun eski natijani yozmasin (`ErrLeaseLost`).
Lease oʻtganining oʻzi yetarli emas: belgi — status va `attempts`.

```bash
docker compose up -d --wait db
go test ./internal/jobs        # starter: FAIL TestDoneLeaseLost; javob: solution/
go test ./...                  # butun papka (Postgres kerak; testlar oʻz sxemasida, internal/pgtest)
```

Tozalash: `docker compose down -v`, `rm -f api worker`.

## Papka

```
gb-9-01-job-navbati/
  migrations/00008_jobs.sql    jobs jadvali + partial index
  internal/jobs/jobs.go        Enqueue, Claim (FOR UPDATE SKIP LOCKED + lease), Done (VAZIFA), Fail
  internal/jobs/jobs_test.go   SKIP LOCKED, 4 parallel worker × 200 job, lease, MaxAttempts, Fail, TestDoneLeaseLost (vazifa)
  internal/store/orders.go     PlaceOrder: buyurtma + «chek» job'i bitta transaction'da
  cmd/worker/                  worker: loop, idle, process, handle, sendReceipt (simulyatsiya); -nom, -lease, -ish
  cmd/api/                     bozor API (chek endi goroutine'da emas)
  navbat.sql                   sinov uchun n ta job: psql -v n=200 -f /lab/navbat.sql
  buyurtma.sh                  Jasur nomidan login + bitta buyurtma (GB-8.03)
  _video/chiqishlar.sh, .txt   videodagi hamma buyruq va haqiqiy chiqishi; sessions.py — ikki psql seansi
  _video/xato-urinishlar.sh    qulfsiz SELECT'ni N marta: necha job ikki marta olinadi (.txt — natija)
```

## Manbalar

- PostgreSQL 18: [SELECT — The Locking Clause (`FOR UPDATE`, `SKIP LOCKED`, `NOWAIT`)](https://www.postgresql.org/docs/18/sql-select.html#SQL-FOR-UPDATE-SHARE) ·
  [Explicit Locking — Row-Level Locks](https://www.postgresql.org/docs/18/explicit-locking.html#LOCKING-ROWS) ·
  [Read Committed](https://www.postgresql.org/docs/18/transaction-iso.html#XACT-READ-COMMITTED) ·
  [JSON Types (`jsonb`)](https://www.postgresql.org/docs/18/datatype-json.html) ·
  [Partial Indexes](https://www.postgresql.org/docs/18/indexes-partial.html) ·
  [NOTIFY](https://www.postgresql.org/docs/18/sql-notify.html) · [psql `-v`](https://www.postgresql.org/docs/18/app-psql.html)
- Linux: [signal(7) — SIGKILL cannot be caught](https://man7.org/linux/man-pages/man7/signal.7.html) ·
  [pkill(1)](https://man7.org/linux/man-pages/man1/pkill.1.html) ·
  [Bash: Exit Status (128+n)](https://www.gnu.org/software/bash/manual/bash.html#Exit-Status)
- Go: [Program execution (dastur goroutine'larni kutmaydi)](https://go.dev/ref/spec#Program_execution) ·
  [pgx v5 pgtype: JSON](https://pkg.go.dev/github.com/jackc/pgx/v5/pgtype)
- Naqshlar: [microservices.io — Transactional outbox](https://microservices.io/patterns/data/transactional-outbox.html) ·
  Martin Kleppmann, *Designing Data-Intensive Applications*, 11-bob (message delivery: at-least-once)
