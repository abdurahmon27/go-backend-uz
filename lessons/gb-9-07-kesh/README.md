# GB-9.07 · Cache-aside va invalidation

Kurs: **Go backend: noldan guru'gacha** · **bozor** · video: YouTube'dagi “Golang backend #72”
(Go backend playlistida) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab).

> **Go versiyasi.** Bu papka Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Tekshiruv shu
> mashinada `GOTOOLCHAIN=go1.27.4` bilan bajarilgan. Eskiroq Go kerakli toolchainni avtomatik
> yuklashi mumkin; `GOTOOLCHAIN=local` qoʻyilgan boʻlsa Go'ni go.dev/dl orqali yangilang.

Oldingi: [GB-9.06 Cursor pagination](../gb-9-06-cursor).
Keyingi: GB-9.08 Backpressure (kurs playlistida).

Bu GB-9.06 `solution/`ining **toʻliq snapshoti**: jobs, retry, idempotency, outbox, webhook,
admin va foydalanuvchi cursor sahifalari, himoya va deploy fayllari saqlangan.
Oʻzgarishni koʻrish: `diff -ru ../gb-9-06-cursor/solution .` (yangi README, TASK va solution ham chiqadi).

## Avval qoida

`TestStalePolicy`: ommaviy katalog nomi/narxiga 5 soniyagacha eskilik ruxsat etilgan;
stock, buyurtma va shaxsiy maʼlumot keshlanmaydi. Xarid narxi va qoldiq tekshiruvi avvalgidek
Postgres transactionida. `Card{ID,Name,Price}`da `Stock` ham, session/egalik maydonlari ham yoʻq.
Yangi `GET /catalog/{id}` Card qaytaradi. `GET /products` va `/products/{id}` yangi qoldiqni DBdan oladi.
Admin himoyasi ichidagi `PATCH /admin/products/{id}/price` (`{"price":1200100}`) narxni yangilaydi;
starterda uning invalidation chaqiruvi yoʻq — bu TASK.md vazifasi.
`DELETE /admin/products/{id}` ham commitdan keyin invalidation qiladi. Yangi ID oldindan keshlanmaydi,
miss va 404 keshlanmaydi. Checkout uchun keshlangan narx yuborilmaydi.

`Memory` mutex ostidagi map, eng koʻpi 128 karta, har biri deadline bilan. Toʻlsa yangi kalitga joy
ochadi; mavjud kalitni yangilash boshqasini chiqarmaydi (LRU emas), fon goroutine yoʻq.
U faqat bitta API jarayoni uchun: boshqa jarayonning mapini DEL qilolmaydi. `REDIS_ADDR` berilsa uning **oʻrniga** umumiy Redis backend ishlatiladi.
Ikki qatlam birga ishlatilmaydi. Compose APIga `redis:6379`, host binaryga `.env.example`dagi
`127.0.0.1:6397` kerak. Redis 16 MB va `allkeys-lru` bilan cheklangan; u majburiy ombor emas.

## Buyruqlar va haqiqiy chiqishlar

go1.27.4 linux/amd64, `CGO_ENABLED=0`; PostgreSQL 18.7 (`postgres:18-alpine`),
Redis 8.4.8 (`redis:8.4-alpine`), go-redis v9.17.2, x/sync v0.25.0.

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db redis
```

Compose loyihasi `gb907-cache`, portlari 127.0.0.1:5597 va 6397, tiklash 5697, API 8809;
koordinatorning boshqa xizmatlariga tegmaydi. Agar port band boʻlsa compose va `.env.example`ni
birga moslang. Har `cmd/kesh` yugurishi alohida `gb907_<vaqt>` sxema yaratadi, goose migratsiya
va seedni qoʻllaydi, tugagach faqat oʻsha sxemani oʻchiradi. Public jadvallarga tegmaydi.

`go run ./cmd/kesh -tajriba xato` (Go run dasturni yigʻib bajaradi; `-tajriba` sinov turini tanlaydi):

```
DEL yoq: DB=1200100 cache=1200000
DEL bor: DB=1200100 cache=1200100
```

`DB` — Postgres narxi, `cache` — qaytgan nusxa; pul tiyin hisobida. `DEL yoq` —
DB yozilgach nusxa qolgan. `DEL bor` — DBdan keyin `Invalidate` chaqirilgan.

`go run ./cmd/kesh -tajriba poyga`:

```
SELECT eski -> COMMIT -> DEL -> SET eski
DB=1200100 cache=1200000
```

Kanal barrieri tartibni qatʼiy belgilaydi: reader eski SELECTni tugatadi → writer UPDATE commit va
DEL qiladi → reader eski kartani PUT qiladi. Bu data race emas, amallar orasidagi consistency xatosi.
Commitdan keyin DEL zarur, lekin barcha poygani yopmaydi. `until` yuklash **boshlangan** paytdan
hisoblanadi. Redis EX uchun qolgan soniyalar pastga yaxlitlanadi; 1 soniyadan kam qolsa PUT yoʻq.
EX Redis SETni bajarganda boshlanadi: yuborish kechikishi tufayli bu 5 soniyalik byudjet,
qatʼiy mutlaq chegara emas. TTL faqat keshlangan nusxa umrini cheklaydi, allaqachon ketayotgan javobni,
network delay yoki jarayonning uzoq suspend boʻlishini cheklamaydi; mutlaq freshness kafolati emas.

`go run ./cmd/kesh -tajriba versiya`:

```
joriy versiya=2 joriy kalit hit=false
```

Alternativ tajribada `cache_version` ustuni qoʻshiladi, `price` va versiya bitta UPDATE/commitda oshadi.
Eski reader `catalog:1:v1`ga yozadi; yangi reader DBdan joriy 2ni olib `catalog:1:v2`ni tekshiradi.
Yangi kalitda eski narx yoʻq. Ammo joriy versiyani har safar DBdan olish qoʻshimcha query,
uni keshlash esa eskilikni qaytaradi. Bu strategiya asosiy servicega yashirincha qoʻshilmagan.
Eski kalit TTL bilan tozalanadi. Outbox orqali invalidationni qayta yetkazish ham deliveryni
mustahkamlaydi, lekin kechikkan fill tartibini oʻzi hal qilmaydi. Koʻp nusxa uchun qatʼiyroq
consistency kerak boʻlsa barcha writer va readerlar qatnashadigan versiya/fencing protokoli kerak.

Redis buyruqlarini ketma-ket (5 soniya ichida) bajaring:

```sh
docker compose exec -T redis redis-cli SET catalog:v1:1 1200000 EX 5
docker compose exec -T redis redis-cli GET catalog:v1:1
docker compose exec -T redis redis-cli DEL catalog:v1:1
```

```
OK
1200000
1
```

`exec -T` Redis konteynerida soxta terminalsiz bajaradi, `redis-cli` klient.
`SET` kalit qiymatini yozadi, `EX 5` shu yozishda soniyali TTL beradi (alohida EXPIRE kerak emas).
`GET` qiymatni oladi. `DEL` oʻchiradi, javob oʻchgan kalitlar soni; qayta DEL → 0, xato emas.
Ilovada `Redis.Get` baytni JSON Unmarshal bilan Cardga ochadi; `Redis.Put` Marshal va SET EX,
`Invalidate` esa DEL. `Prefix` xizmat namespace'i, `catalog:v1:<id>` javob formatining versiyasi va ID.
Bu yerda `v1` mahsulot yangilanish versiyasi emas; versiya tajribasidagi `v2` bilan aralashtirmang.
Xato yoki buzilgan JSON miss: DBga fallback. Har Redis ishida 100 ms deadline va socket timeout bor,
`ContextTimeoutEnabled: true` context deadlineni socket I/Oga ham qoʻllaydi; retry oʻchirilgan.
DEL xatosi logga tushadi, allaqachon commit boʻlgan narx qaytarib olinmaydi.

`go run ./cmd/kesh -tajriba olchov`:

```
DB p50=0.397ms p99=18.013ms DB=800 xato=0
map p50=0.068ms p99=1.084ms DB=1 xato=0
Redis p50=0.273ms p99=4.490ms DB=1 xato=0
```

800 bir xil karta oʻqishi, 16 parallel closed-loop ishchi, sovuq application keshidan;
Postgres pool ulanishlari SQL migratsiyalarida qisman qizigan. Bir jarayondagi generator →
loopback TCP → kichik HTTP handler → aynan `Service.Get` (DB usulida `Store.Card`).
Toʻliq API auth/log middleware xarajati bu mikro-labda yoʻq. Sunʼiy DB sleep yoʻq.
Har javob tanasi oxirigacha oʻqiladi va yopiladi; non-200 yoki I/O xatosi sinovni toʻxtatadi.
Timings client tomonda; p50/p99 nearest-rank percentillar, ms. DB ustuni aynan Card SELECT
chaqiruvlari, SQL migration/seed yoki boshqa paket soʻrovlari emas. 800 query → 1 query:
shu workload isboti, universal latency va throughput vaʼdasi emas. Har variant davomida TTL tugamagan.
Qayta yugurishda vaqtlar oʻzgaradi; `_video/olchov.txt` videodagi muzlatilgan haqiqiy natija.
Bu vaqtlar ContextTimeoutEnabled yoqilgach qayta oʻlchandi (2026-12-03).

`go run ./cmd/kesh -tajriba tolp`:

```
singleflight=false DB=32
singleflight=true DB=1
```

Karta haqiqatan TTL bilan yoziladi, muddati tugaydi. 32 ta bir kalitga miss; DB read va cache fill
orasidagi barrier barcha ishni ustma-ust qiladi. Singleflight false: 32 haqiqiy SELECT; true:
32 DoChan chaqiruvi bitta haqiqiy SELECT natijasini oladi. Bu latency testi emas.
Asosiy `Service.Get` ham `Group.DoChan` ishlatadi va ichida keshni qayta tekshiradi.
Umumiy fill `WithoutCancel` + 1 s timeout bilan: bitta mijoz uzilgani boshqa kutuvchilarni bekor qilmaydi,
ammo har kutuvchi oʻz contexti bilan erta qaytishi mumkin. Xato natija keshlanmaydi.
Group faqat **bitta jarayon** ichida ishlaydi; koʻp API nusxa bittadan DB ishi boshlashi mumkin.
Boshqa kalitlar va Redis outage uchun umumiy backpressure kerak (keyingi dars).

## Vazifa va test

[TASK.md](TASK.md): `ChangePrice` ichida yozuvdan keyin `Invalidate`.

```sh
go test ./...                      # starter: TestChangePriceInvalidates FAIL
go vet ./...                       # chiqish yoʻq
(cd solution && go test ./...)      # hammasi ok
```

Test xabarining muhim qismi:

```
narx commit boʻlgach kesh oʻchirilsin: 1200100 tiyin kutilgan, hozir 1200000; ChangePrice ichida Invalidate chaqiring
```

`solution/` mustaqil modul, xuddi shu checkerlar. `TestLateFillIsStillPossible` poyga qolishini,
`TestMemoryBoundAndExpiry` hajm va TTLni, `TestRedisBackend` haqiqiy Redisni,
`TestCanceledWaiter` bekor boʻlgan kutuvchi qolganlarni buzmasligini tekshiradi.
`TestCatalogProjection` Card maydonlari va authorization chegarasi saqlanganini tekshiradi.
Hech bir test Postgres/Redis kerak boʻlganda skip qilmaydi. `CGO_ENABLED=0` bilan gcc ishlatilmagan;
race detector bu konfiguratsiyada ishlamaydi, mutex/concurrency xulqi oddiy testlarda tekshirilgan.

Toʻliq API uchun oldingi darsdagi goose/seed tartibi saqlanadi, port 5597ga moslang;
`cmd/kesh` bunga muhtoj emas, oʻz sxemasini tayyorlaydi. Docker API build ixtiyoriy,
video uni public serverga chiqarmaydi. Tugagach: `docker compose down -v`.

## Manbalar

- [Redis cache-aside](https://redis.io/docs/latest/develop/use-cases/cache-aside/)
- [Redis EXPIRE](https://redis.io/docs/latest/commands/expire/), [SET](https://redis.io/docs/latest/commands/set/), [DEL](https://redis.io/docs/latest/commands/del/)
- [go-redis rasmiy qoʻllanma](https://redis.io/docs/latest/develop/clients/go/)
- [singleflight v0.25.0](https://pkg.go.dev/golang.org/x/sync@v0.25.0/singleflight)
- [sync.Mutex](https://pkg.go.dev/sync#Mutex), [context.WithoutCancel](https://pkg.go.dev/context#WithoutCancel)
- [Postgres transactionlar](https://www.postgresql.org/docs/18/tutorial-transactions.html)
