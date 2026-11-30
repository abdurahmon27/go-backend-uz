# GB-8.07 · Backup emas, tiklash: `pg_dump` va tiklash mashqi

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #64"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

8-modulning ("serverga chiqaramiz") yettinchi darsi. bozor'ning hamma buyurtmasi bitta Postgres'da, bitta diskdagi
volume'da. Zaxira fayli borligi hech narsani isbotlamaydi: **isbot — undan boʻsh serverga tiklab, tiklanganini tekshirish**.
Bu darsda:

1. `pg_dump` — bitta bazani faylga: oddiy SQL (`bozor.sql`, taxminan 18 MiB) va custom arxiv `-Fc` (`bozor.dump`, taxminan 3.0 MiB, siqilgan,
   faqat `pg_restore` oʻqiydi);
2. **tiklash mashqi** boʻsh serverda (compose'dagi `tiklash` servisi: faqat standart `postgres` foydalanuvchisi) va
   klassik xato: `role "bozor" does not exist`. `pg_restore` standart holda xatoda **toʻxtamaydi** (`errors ignored on
   restore: 6`, kod `1`), jadvallar `postgres` egaligida tiklanadi, ilova esa umuman ulanolmaydi (`password
   authentication failed for user "bozor"`): **`pg_dump` rollarni olmaydi**;
3. `pg_restore -1` (`--single-transaction`): hammasi yoki hech narsa (GB-5.07); tuzatish — `pg_dumpall --roles-only`;
4. **isbot** uch qatlamda: `cmd/tekshir` (har jadvaldagi qatorlar soni va goose migratsiya versiyasi, ikki bazada),
   maʼlum buyurtma (42: 6 000 000 tiyin ikkala bazada), ilovaning oʻzi tiklangan bazada (`GET /products/4`);
5. vaqt: tiklashni oʻlchash; RTO/RPO — oldindan belgilangan muddat va yoʻqotish chegarasi;
6. `zaxira.sh` (sana va noyob qoʻshimchali nom, vaqtinchalik fayl, arxivni `pg_restore -f /dev/null` bilan tekshirish, `mv`, rollar,
   14 kunlik saqlash muddati) va systemd
   `deploy/bozor-zaxira.service` + `deploy/bozor-zaxira.timer` (har kecha 03:00, `Persistent=true`).

Oldingi darslar: [`gb-8-04-docker`](../gb-8-04-docker) (bu papka uning `solution/`idan boshlanadi: API + Postgres
compose'da) · [`gb-5-02-postgres-compose`](../gb-5-02-postgres-compose) (nomlangan volume, `down -v`, `exec -T`) ·
[`gb-5-06-goose-migratsiya`](../gb-5-06-goose-migratsiya) (`goose_db_version`) · [`gb-5-07-transaction`](../gb-5-07-transaction)
(tranzaksiya: hammasi yoki hech narsa) · [`gb-8-01-config`](../gb-8-01-config) (secret'lar muhitdan, `.env`) ·
[`gb-3-06-bozor-cli`](../gb-3-06-bozor-cli) (vaqtinchalik fayl + rename) · keyingi dars: `gb-8-08` (bozor v1).
GB-8.06 (VPS + Caddy) parallel yozilmoqda; bu dars unga bogʻliq emas: zaxira Postgres qayerda ishlasa, oʻsha yerda olinadi.

Farqlarni koʻrish: `diff -ru ../gb-8-04-docker/solution .` — yangi `cmd/tekshir/` (`main.go`, `tekshir_test.go`),
`zaxira.sh`, `kop.sql`, `deploy/`; `compose.yaml`da yangi `tiklash` servisi va `tiklashdata` volume'i;
`.env.example`da `TIKLASH_URL`; `.gitignore`/`.dockerignore`da `zaxira/`. Laboratoriya Postgres'i boshqa portda:
`127.0.0.1:5587` (compose loyihasi `gb807`), API `127.0.0.1:8787` — shuning uchun `compose.yaml`, `.env.example`,
`internal/pgtest/pgtest.go`, `cmd/api/config_test.go` va `cmd/api/log_test.go`da faqat port (5584 → 5587) va loyiha
nomi oʻzgargan. GB-8.04'ning namoyish fayllari (`Dockerfile.oddiy`, `boshqa/`) bu papkada yoʻq.

## Tiklash mashqi (qoʻlda, videodagi tartibda)

Tayyorgarlik (bir marta):

```bash
docker compose up -d --wait db tiklash
cp .env.example .env              # PAROL → bozor-lab (ikkala qatorda ham: rol va parol zaxiradan keladi)
set -a; . ./.env; set +a          # .env'dagi qatorlarni muhitga eksport qiladi (GB-8.01)
GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations goose up
docker compose exec db psql -f /lab/seed.sql
docker compose exec db psql -f /lab/kop.sql     # 200 000 eski buyurtma: tiklash vaqti maʼnoli boʻlsin
go build ./cmd/api
```

Mashq:

```bash
mkdir -p zaxira
docker compose exec -T db pg_dump -Fc bozor > zaxira/bozor.dump        # 1. baza
docker compose exec -T db pg_dumpall --roles-only > zaxira/roles.sql   # 2. rollar (pg_dump ularni olmaydi)

docker compose exec -T tiklash psql -v ON_ERROR_STOP=1 < zaxira/roles.sql   # 3. yangi serverda: avval rollar (oʻqib chiqing!)
docker compose exec -T tiklash createdb bozor                           # 4. boʻsh baza
time docker compose exec -T tiklash pg_restore -1 -d bozor < zaxira/bozor.dump; echo "kod: $?"   # 5. kod 0 boʻlsin

go run ./cmd/tekshir                                                    # 6. isbot: «tiklash toʻgʻri», kod 0
DATABASE_URL=$TIKLASH_URL ./api -port 8797                              # 7. ilova tiklangan bazada
curl localhost:8797/products/4                                          #    (ikkinchi terminalda)
```

Mashqni takrorlash: `docker compose exec -T tiklash dropdb bozor` (baza) va kerak boʻlsa
`docker compose exec -T tiklash dropuser bozor` (rol), yoki butunlay toza server: `docker compose rm -sfv tiklash &&
docker volume rm gb807_tiklashdata && docker compose up -d --wait tiklash`.

`-T` (GB-5.02): `docker compose exec` standart holda terminal (TTY) ajratadi. Terminal orqali oʻtgan chiqishda qator
oxirlari (`\n` → `\r\n`) oʻzgarishi mumkin va ikkilik arxiv buziladi; `-T` bilan baytlar oʻzgarmay oʻtadi.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi `_video/chiqishlar.sh` bilan shu kompyuterda qayta ishga tushirilgan: go1.27.4 linux/amd64, `CGO_ENABLED=0`,
Docker Engine 29.8.1, Compose 5.4.0, PostgreSQL 18.7 (`postgres:18-alpine`), systemd 260. Toʻliq chiqish:
[`_video/chiqishlar.txt`](_video/chiqishlar.txt); nom/saqlash tuzatishlari bilan qayta tekshiruv:
[`_video/precision.txt`](_video/precision.txt) (alohida loyiha, boʻsh portlar; skriptda `curl -sS`: chiqish terminal emas, progress chiqmasin;
terminalda oddiy `curl` xuddi shu qatorni beradi; `ls` — `command ls`, alias'siz).

**1. Ikki format.**

```console
$ docker compose exec -T db pg_dump bozor > zaxira/bozor.sql
$ grep -n -e 'CREATE TABLE public.orders' -e 'orders OWNER' -e 'COPY public.orders' zaxira/bozor.sql
89:CREATE TABLE public.orders (
98:ALTER TABLE public.orders OWNER TO bozor;
400221:COPY public.orders (id, note, status, user_id) FROM stdin;
$ docker compose exec -T db pg_dump -Fc bozor > zaxira/bozor.dump
$ ls -lh zaxira
total 21M
-rw-r--r-- 1 haywan users 3.0M Nov 30 08:59 bozor.dump
-rw-r--r-- 1 haywan users  18M Nov 30 08:59 bozor.sql
```

`ls -lh`dagi 18M va 3.0M — yaxlitlangan ikkilik birliklar (MiB). Baza 63 MB (`pg_database_size`, indekslar bilan). Oddiy SQL — matn: `psql` bilan tiklanadi; standart holda u ham xatodan
keyin davom etadi, hammasi-yoki-hech-narsa uchun `psql -1 -v ON_ERROR_STOP=1 -f bozor.sql`. Custom
arxiv siqilgan, uni `pg_restore` oʻqiydi: ichidan qismlarni tanlab (`-t`, `-L`), tartibini oʻzgartirib va parallel
(`-j`) tiklay oladi. `pg_restore -l zaxira/bozor.dump` arxivning mundarijasini chiqaradi. Bu faqat fayl arxiv ekanini
koʻrsatadi; maʼlumot butunligini faqat tiklash koʻrsatadi.

**2. Boʻsh serverga tiklash: rol yoʻq.**

```console
$ docker compose exec -T tiklash createdb bozor
$ docker compose exec -T tiklash pg_restore -d bozor < zaxira/bozor.dump; echo "kod: $?"
pg_restore: error: could not execute query: ERROR:  role "bozor" does not exist
Command was: ALTER TABLE public.goose_db_version OWNER TO bozor;
… (yana 5 ta: order_items, orders, products, sessions, users)
pg_restore: warning: errors ignored on restore: 6
kod: 1
$ docker compose exec -T tiklash psql -d bozor -c '\dt'
 Schema |       Name       | Type  |  Owner
--------+------------------+-------+----------
 public | goose_db_version | table | postgres
 …
 public | users            | table | postgres
(6 rows)
$ DATABASE_URL=$TIKLASH_URL ./api -port 8797; echo "kod: $?"
{"time":"…","level":"INFO","msg":"config","config":{"addr":":8797","db":"localhost:5687/bozor"}}
xato: failed to connect to `user=bozor database=bozor`:
	127.0.0.1:5687 (localhost): tls error: server refused TLS connection
	[::1]:5687 (localhost): dial error: dial tcp [::1]:5687: connect: connection refused
	127.0.0.1:5687 (localhost): failed SASL auth: FATAL: password authentication failed for user "bozor" (SQLSTATE 28P01)
kod: 1
```

`echo "kod: $?"` oldingi buyruq kodini chiqaradi; `; echo` zanjirining oxirgi kodi esa echoʼniki.

pgx `localhost`ning har manzilini sinaydi va har urinishni yozadi; videoda faqat oxirgi, haqiqiy sabab qatori qoldirilgan.
Notoʻgʻri parol ham shu xatoni beradi; bu labda rol yoʻq. Postgres yoʻq foydalanuvchiga ham «password authentication failed» deydi: tashqaridan qaysi foydalanuvchi borligini
bilib boʻlmasin.

Hujjat (PostgreSQL 18, «SQL Dump»): *«Before restoring an SQL dump, all the users who own objects or were granted
permissions on objects in the dumped database must already exist.»* va *«pg_dump dumps only a single database at a time,
and it does not dump information about roles or tablespaces»*. Shuning uchun zaxira — ikki fayl: baza (`pg_dump -Fc`) va
rollar (`pg_dumpall --roles-only`; tablespace'lar ham kerak boʻlsa, `--globals-only`).

Boshqa yoʻl: `pg_restore --no-owner` egalikni oʻtkazib yuboradi (obyektlar tiklayotgan foydalanuvchiniki boʻladi). Bu
xatolarni yoʻqotadi, lekin ilovaning roli va paroli baribir yoʻq: ilova ulanmaydi. Rolni qoʻlda yaratsangiz
(`CREATE ROLE … LOGIN PASSWORD …`), `--no-owner` bilan jadvallar `postgres`niki boʻladi va ilova `permission denied`
oladi. Rollarni zaxiralash — eng sodda toʻgʻri yoʻl.

**3. `-1`: hammasi yoki hech narsa.**

```console
$ docker compose exec -T tiklash dropdb bozor
$ docker compose exec -T tiklash createdb bozor
$ docker compose exec -T tiklash pg_restore -1 -d bozor < zaxira/bozor.dump; echo "kod: $?"
pg_restore: error: could not execute query: ERROR:  role "bozor" does not exist
Command was: ALTER TABLE public.goose_db_version OWNER TO bozor;

kod: 1
$ docker compose exec -T tiklash psql -d bozor -c '\dt'
Did not find any tables.
```

Hujjat: `-1` *«ensures that either all the commands complete successfully, or no changes are applied. This option
implies --exit-on-error.»* `-1` va `-j` (parallel) birga ishlamaydi; katta bazada `-j` tanlasangiz, xatoni chiqish kodi
va `errors ignored` qatori boʻyicha ushlang.

**4. Rollar, keyin tiklash.**

```console
$ docker compose exec -T db pg_dumpall --roles-only > zaxira/roles.sql
$ grep ROLE zaxira/roles.sql
CREATE ROLE bozor;
ALTER ROLE bozor WITH SUPERUSER INHERIT CREATEROLE CREATEDB LOGIN REPLICATION BYPASSRLS PASSWORD 'SCRAM-SHA-256$4096:…';
$ docker compose exec -T tiklash psql < zaxira/roles.sql
SET
SET
SET
CREATE ROLE
ALTER ROLE
$ time docker compose exec -T tiklash pg_restore -1 -d bozor < zaxira/bozor.dump; echo "kod: $?"

real	0m0.541s
user	0m0.057s
sys	0m0.031s
kod: 0
```

`roles.sql`da parolning oʻzi yoʻq, SCRAM xeshi bor — lekin bu ham maxfiy: xesh bilan parolni oflayn taxmin qilish mumkin.
Laboratoriyada `bozor` — superuser (rasmiy `postgres` image'i `POSTGRES_USER`ni shunday yaratadi). Haqiqiy serverda
ilova uchun alohida, oddiy rol boʻlsin (faqat oʻz jadvallariga huquq).

**`roles.sql`ni tiklashdan oldin oʻqing.** U rollarni **xususiyatlari bilan** yaratadi: bu yerda `bozor` yangi serverda
ham superuser boʻladi. Standart oʻrnatilgan Postgres'da `pg_dumpall --roles-only` boshlangʻich `postgres` rolini ham
chiqaradi, uning `ALTER ROLE … PASSWORD` qatori yangi serverdagi `postgres` parolini **almashtiradi**. Keraksiz qatorlarni
oʻchiring (masalan `grep -v 'ROLE postgres'`), `-v ON_ERROR_STOP=1` bilan birinchi xatoda toʻxtating.

Tiklash buyrugʻi videoda 0.541 s oldi: bu bitta oʻlchov, butun xizmatni tiklash emas.
**RTO** (Recovery Time Objective) — xizmatni tiklash uchun belgilangan muddat; mashqda jami vaqtni oʻlchang.
**RPO** (Recovery Point Objective) — ruxsat etilgan maʼlumot yoʻqotishining vaqt chegarasi.
Har kecha zaxira muvaffaqiyatli olinsa, oxirgi nusxadan keyingi bir kungacha maʼlumot yoʻqolishi mumkin.

**5. Isbot.**

```console
$ go run ./cmd/tekshir
users               3        3
products            4        4
orders         200002   200002
order_items    400004   400004
sessions            0        0
migratsiya          7        7
tiklash toʻgʻri
$ docker compose exec -T tiklash psql -d bozor -c 'SELECT order_id, sum(quantity * unit_price) FROM order_items WHERE order_id = 42 GROUP BY order_id'
 order_id |   sum
----------+---------
       42 | 6000000
(1 row)
$ DATABASE_URL=$TIKLASH_URL ./api -port 8797        # 1-terminal
…
{"time":"…","level":"INFO","msg":"bozor API ishga tushdi","addr":":8797"}
$ curl localhost:8797/products/4                     # 2-terminal
{"id":4,"name":"oʻrik","price":3500000,"stock":2}
```

Asl bazada ham 42-buyurtma 6 000 000 tiyin (60 000 soʻm). Identity ketma-ketliklari (`orders_id_seq`) ham tiklanadi
(`pg_dump` ularni `setval` bilan yozadi): keyingi buyurtma 200043 dan davom etadi.

`tekshir` hamma soʻrovni bitta read-only `REPEATABLE READ` tranzaksiyada yuboradi: sonlar bazaning bir lahzadagi holati.
Qaysi jadval borligini `pg_tables` katalogidan oladi: u huquqqa qaramay hamma jadvalni koʻrsatadi (`information_schema.tables`
faqat huquqi borlarini), va yoʻq jadvalni `count(*)` bilan sinash kerak boʻlmaydi — tranzaksiya ichida xato bergan soʻrov
butun tranzaksiyani toʻxtatardi.
Jadval nomi `pgx.Identifier{t}.Sanitize()` bilan qoʻshtirnoqqa olinadi (nomlar baribir faqat `tables` roʻyxatidan).
Nimani **isbotlamaydi**: qatorlar soni bir xil, lekin ichi buzilgan boʻlsa — sezmaydi; `tables`da yoʻq ortiqcha jadvalni
ham koʻrmaydi. Kuchliroq tekshiruv — har jadval uchun mazmun xeshi, masalan
`SELECT md5(string_agg(t::text, ',' ORDER BY id)) FROM orders t`, ikki bazada solishtiriladi (katta jadvalda sekin).

Tiklashdan keyin `ANALYZE` ishga tushiring: PostgreSQL 18'da `pg_dump` planner statistikasini standart holda olmaydi
(`--statistics` bilan oladi: `_video/chiqishlar.txt` 2b-qadam — standart dumpda `pg_restore_relation_stats` qatorlari
`0`, `--statistics` bilan `16`), statistikasiz birinchi soʻrovlar
sekin rejalar tanlashi mumkin. Dump faqat **bir xil yoki yangiroq** asosiy versiyadagi Postgres'ga tiklanadi
(18 → 18, 18 → 19), eskisiga emas.

### Ishlab turgan bazada

`tekshir` asl bazani **hozir** oʻqiydi. Bu laboratoriyada **dump boshlanishidan tekshiruv tugaguncha** yozuv yoʻq.
Ishlab turgan tizimda tekshiruv mezonlarini dump bilan bir snapshotʼga bogʻlash kerak; keyin olingan sonlar yetmaydi.
Starter `compare` faqat qatorlar sonini solishtiradi: migratsiya versiyasini tekshirmaydi, yoʻq jadvalni nol deb oladi.
Boʻsh farqlar roʻyxati maʼlumot toʻgʻriligini toʻliq isbotlamaydi; TASK.md bu ikki kamchilikni tuzatishni soʻraydi.

**6. Yarim tiklash (vazifa holati).** Tiklangan bazadan `orders` va `order_items` oʻchirilgan:

```console
$ go run ./cmd/tekshir                # starter
…
orders         200002     yoʻq
order_items    400004     yoʻq
…
FARQ: orders: asl 200002, tiklangan 0
FARQ: order_items: asl 400004, tiklangan 0
xato: tiklash toʻliq emas: 2 ta farq
exit status 1
$ cd solution && go run ./cmd/tekshir # javob
…
FARQ: orders: tiklangan bazada yoʻq
FARQ: order_items: tiklangan bazada yoʻq
xato: tiklash toʻliq emas: 2 ta farq
exit status 1
```

(`exit status 1` — `go run`ning oʻzi yozadi: dastur `1` kodi bilan chiqdi.)

## Har kecha: `zaxira.sh` va systemd

```sh
#!/bin/sh
# zaxira.sh — bozor bazasining zaxira nusxasi (GB-8.07). Shu papkadan ishga tushiriladi: ./zaxira.sh
# Jadval boʻyicha: deploy/bozor-zaxira.timer (har kecha 03:00). Tiklash: README, «Tiklash mashqi».
#   zaxira/<sana_soat>-<noyob>-bozor.dump   pg_dump -Fc: bitta baza, siqilgan
#   zaxira/<sana_soat>-<noyob>-roles.sql    pg_dumpall --roles-only: rollar va parol xeshlari
# Ikkala faylda maxfiy maʼlumot bor: yangi fayllar faqat egasiga oʻqish-yozish (umask 077).
# mktemp har ishga alohida papka yaratadi; fayllar tayyor boʻlgach uning yoniga koʻchadi.
# Qoʻlda ham systemctl start bozor-zaxira.service bilan ishga tushirish mumkin (README).
set -eu
umask 077
mkdir -p zaxira
vaqt=$(mktemp -d "zaxira/$(date +%F_%H%M)-XXXXXX")
docker compose exec -T db pg_dump -Fc bozor > "$vaqt/bozor.tmp"
docker compose exec -T db pg_dumpall --roles-only > "$vaqt/roles.tmp"
grep -q '^CREATE ROLE' "$vaqt/roles.tmp" # kamida bitta rol bor
docker compose exec -T db pg_restore -f /dev/null < "$vaqt/bozor.tmp" # tuzilishni tekshiradi, mazmunni emas
mv "$vaqt/roles.tmp" "$vaqt-roles.sql"
mv "$vaqt/bozor.tmp" "$vaqt-bozor.dump"
rmdir "$vaqt"
find zaxira -type f -mtime +13 -delete # kamida 14 sutka; faqat yuqoridagilar muvaffaqiyatli boʻlsa
```

Nega `pg_restore -f /dev/null`, `-l` emas: `-l` faqat arxiv boshidagi mundarijani oʻqiydi. Kesilgan arxiv bilan
(`_video/chiqishlar.txt`, 8c-qadam):

```console
$ docker compose exec -T db pg_restore -l < zaxira/kesilgan.dump > /dev/null; echo "kod: $?"
kod: 0
$ docker compose exec -T db pg_restore -f /dev/null < zaxira/kesilgan.dump; echo "kod: $?"
pg_restore: error: could not read from input file: end of file
kod: 1
```

`-f /dev/null` arxivni oxirigacha ochib, SQL'ga aylantiradi va tashlab yuboradi: kesilgan yoki buzilgan fayl xato beradi.
Bu faylning tuzilishini va oxirigacha borligini tekshiradi (kesilgan yoki siqilgan bloki buzilgan arxiv); maʼlumot
ichidagi jim buzilishni (masalan, diskda bitta bayt oʻzgargan, lekin arxiv hali oʻqiladi) sezmaydi. Maʼlumot
toʻgʻriligini baribir faqat tiklash mashqi va mazmun xeshi koʻrsatadi.

```console
$ ls zaxira                       # sinash uchun: 20 kunlik ikki fayl (touch -d '20 days ago' …)
2026-11-10_0300-bozor.dump
2026-11-10_0300-roles.sql
$ ./zaxira.sh && ls -l zaxira
total 2976
-rw------- 1 haywan users 3041937 Nov 30 10:44 2026-11-30_1044-tbwguy-bozor.dump
-rw------- 1 haywan users     663 Nov 30 10:44 2026-11-30_1044-tbwguy-roles.sql
```

`-mtime +13`: yosh pastga toʻliq sutkalarga yaxlitlanadi; kamida **14 sutkalik** fayllar oʻchadi.
`find` faqat yuqoridagi buyruqlar muvaffaqiyatli tugagach ishlaydi. `set -e` shart va pipeline kabi kontekstlarda
istisnolarga ega; bu skriptda tekshiruvlar mustaqil buyruqlar. Yosh faylning mtimeʼiga qaraydi: koʻchirishda
`rsync -a` yoki `cp -p` bilan uni saqlang.

`mktemp -d` har ishga noyob papka yaratadi; tayyor fayllar uning yoniga noyob nom bilan koʻchadi, `rmdir` boʻsh papkani
olib tashlaydi. Parallel yoki bir daqiqada takroriy ishlar bir-birining fayliga yozmaydi. Yangi fayllar `0600`:
faqat egasi oʻqishi va yozishi mumkin. Xatoda yopiq vaqtinchalik papka qolishi mumkin; ikkala `mv` alohida bajariladi.

Serverda (`/opt/bozor` — bozor papkasi, `deploy/` ichidagi ikki faylni `/etc/systemd/system/`ga koʻchiring):

```ini
# bozor-zaxira.service                 # bozor-zaxira.timer
[Service]                              [Timer]
Type=oneshot                           OnCalendar=*-*-* 03:00:00
WorkingDirectory=/opt/bozor            Persistent=true
ExecStart=/opt/bozor/zaxira.sh
                                       [Install]
                                       WantedBy=timers.target
```

```bash
sudo systemctl daemon-reload && sudo systemctl enable --now bozor-zaxira.timer
systemctl list-timers bozor-zaxira.timer                  # keyingi ishga tushish
sudo systemctl start bozor-zaxira.service                 # hozir bir marta sinash
journalctl -u bozor-zaxira.service                        # natija va xatolar
```

```console
$ systemd-analyze calendar '*-*-* 03:00:00'
Normalized form: *-*-* 03:00:00
    Next elapse: Tue 2026-12-01 03:00:00 +05
       (in UTC): Mon 2026-11-30 22:00:00 UTC
       From now: 18h left
```

`Type=oneshot` — bir marta ishlab tugaydigan jarayon. `OnCalendar` serverning mahalliy vaqti bilan 03:00.
`Persistent=true` — oʻtkazilgan ishlar timer yoqilgach bitta ishga tushirish bilan qoplanadi.
`enable --now` timerʼni hozir faollashtiradi; backup jadvalni kutadi yoki oʻtkazilgan ishni qoplaydi. Timer'siz muqobil — cron (`0 3 * * * cd /opt/bozor && ./zaxira.sh`), lekin
systemd'da natija `journalctl`da va servis xatosi `systemctl --failed`da koʻrinadi.

Unit `User=`siz, yaʼni root bilan ishlaydi: skript `docker compose exec` chaqiradi, Docker'ga kirish esa amalda root
huquqi (docker guruhi ham shunday). Zaxira fayllari root'niki va `0600`. Docker'siz Postgres'da (`pg_dump` toʻgʻridan-
toʻgʻri) alohida foydalanuvchi (`User=bozor-zaxira`) va `ProtectSystem=strict`, `ReadWritePaths=/opt/bozor/zaxira`
qoʻying.

## Yana ikki qoida

- **Serverdan tashqariga nusxa.** Zaxira oʻsha diskda tursa, disk bilan birga ketadi. Har zaxirani boshqa
  provayderning saqlash xizmatiga (S3 bilan mos object storage) yoki boshqa serverga koʻchiring, **shifrlangan holda**
  (masalan, `age` yoki `gpg` bilan), chunki ichida parol xeshlari va xaridorlar maʼlumoti bor. Bu darsda tashqi
  yuklash qilinmaydi (pulli xizmat yoʻq). Koʻp ishlatiladigan qoida — 3-2-1: 3 nusxa, 2 xil saqlash, 1 tasi boshqa joyda.
- **Mashq muntazam.** Tiklash mashqi — bir martalik ish emas: masalan, oyiga bir marta, **eng yangi** zaxira bilan, boʻsh
  serverga, vaqtini yozib. Zaxira olinmay qolganini ham kuzating: eng yangi faylning yoshi 26 soatdan oshsa — ogohlantirish
  (GB-10: metrikalar).

## Chuqurroq: point-in-time recovery

`pg_dump` — bir lahzaning surati: oxirgi zaxiradan keyingi yozuvlar unda yoʻq. Postgres har
oʻzgarishni avval **WAL**ga (write-ahead log, `pg_wal/`) yozadi. Fayl tizimi darajasidagi asosiy nusxa (`pg_basebackup`)
va shu nusxa boshidan uzluksiz arxivlangan WAL bilan qamrab olingan oraliqdagi holatga tiklash mumkin.
`pg_dump` bu asosiy nusxa oʻrniga yaramaydi:
[Continuous Archiving and Point-in-Time Recovery (PITR)](https://www.postgresql.org/docs/18/continuous-archiving.html).
Amalda buni pgBackRest yoki WAL-G kabi vositalar qiladi; `pg_dump` esa kichik va oʻrta bazalar uchun, migratsiyadan oldin
va boshqa serverga koʻchirishda qulay boʻlib qoladi.

## Papka

```
gb-8-07-zaxira-tiklash/
  cmd/tekshir/main.go          tiklash isboti: takeSnapshot (count(*), goose versiyasi), compare — VAZIFA
  cmd/tekshir/tekshir_test.go  vazifa tekshiruvi (Postgres'siz): go test ./cmd/tekshir -run Compare; + TestSnapshot (Postgres)
  zaxira.sh                    zaxira: pg_dump -Fc + pg_dumpall --roles-only, sana bilan, 14 kunlik saqlash
  deploy/bozor-zaxira.service  systemd: bitta zaxira (oneshot)
  deploy/bozor-zaxira.timer    systemd: har kecha 03:00 (Persistent)
  kop.sql                      200 000 eski buyurtma (tiklash vaqti uchun)
  compose.yaml                 db (bozor) + api + tiklash (boʻsh Postgres, yangi server oʻrnida)
  cmd/api/, internal/, …       GB-8.04'dagi bozor API'si (oʻzgarmagan, faqat port)
  _video/chiqishlar.sh, .txt   videodagi hamma buyruq va uning haqiqiy chiqishi
```

Tekshirish: `go test ./cmd/tekshir -run Compare` (Postgres'siz) · butun papka: `docker compose up -d --wait db` keyin
`go test ./...` (API va store testlari haqiqiy Postgres'da, `internal/pgtest`) · tozalash: `docker compose down -v`,
`rm -rf zaxira`.

## Manbalar

- PostgreSQL 18: [pg_dump](https://www.postgresql.org/docs/18/app-pgdump.html) (pg_dump `ACCESS SHARE` qulfi oladi:
  oʻqish va yozish bloklanmaydi, lekin shu paytda `ALTER TABLE`/`DROP` kabi sxema oʻzgarishlari dump tugashini kutadi —
  migratsiyani zaxira vaqtiga qoʻymang) ·
  [pg_restore](https://www.postgresql.org/docs/18/app-pgrestore.html) ·
  [pg_dumpall](https://www.postgresql.org/docs/18/app-pg-dumpall.html) ·
  [Backup and Restore](https://www.postgresql.org/docs/18/backup.html) ·
  [SQL Dump](https://www.postgresql.org/docs/18/backup-dump.html) ·
  [Continuous Archiving and PITR](https://www.postgresql.org/docs/18/continuous-archiving.html)
- systemd: [systemd.timer](https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html) ·
  [systemd.service](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html) ·
  [systemd-analyze](https://www.freedesktop.org/software/systemd/man/latest/systemd-analyze.html)
- POSIX: [sh `set`](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/V3_chap02.html#set) ·
  [find](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/find.html) ·
  [umask](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/umask.html)
- Docker: [docker compose exec (`-T`)](https://docs.docker.com/reference/cli/docker/compose/exec/) ·
  [postgres image](https://hub.docker.com/_/postgres)
- Google SRE Book: [Data Integrity](https://sre.google/sre-book/data-integrity/) (zaxira emas, tiklash muhim)
