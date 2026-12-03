# GB-10.02 · OpenTelemetry trace: soʻrov vaqtni qayerda yoʻqotdi

Kurs: **Go backend: noldan guru'gacha**, bozor loyihasi. Video: kanaldagi **Golang backend #75** (Go backend playlisti).
Yozma dars: [haywan.uz/lab/youtube/gb#gb-10-02](https://haywan.uz/lab/youtube/gb#gb-10-02).
Oldingi: [GB-10.01 metrikalar](../gb-10-01-metrikalar). Asos: [GB-9.04 outbox](../gb-9-04-outbox).
Keyingi: GB-10.03, halol yuk testi (papka yaratilgach shu lessons ichida).

> **Go versiyasi.** Modul 10 Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`); yozuv va tekshiruvlar
> `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` bilan bajarildi. Sizda eskiroq Go boʻlsa, `go run`/`go test` kerakli
> versiyani oʻzi yuklaydi. `GOTOOLCHAIN=local` boʻlsa, Goʼni go.dev/dlʼdan yangilang. gcc kerak emas.

Bitta gʻoya: spanlar bir trace ID va parent span ID orqali bogʻlanadi; jarayon chegarasida kontekstni **aniq saqlash va tiklash** zarur.
Natija: HTTP handler → pgx SQL spanlar → transactiondagi outbox qatori → keyin boshlanadigan alohida relay worker.
Sekin query trace orqali topilib, bir xil seed bilan qayta oʻlchanadi.

## Papka va davomiylik

Bu GB-10.01 `solution/`ining toʻliq bozor snapshoti. Product, Order, User, metrikalar, authentication,
idempotency, outbox, HMAC va graceful shutdown saqlangan. Farqni koʻrish:

```sh
diff -ru ../gb-10-01-metrikalar/solution .
```

Yangi: `internal/tracing`, `migrations/00014_outbox_trace.sql`, `monitoring/jaeger.yaml`, `lab.sh`, `bench.sh`,
`_video/lab.py`, `_video/evidence/`. API va relay provider yaratadi, pgx `ConnConfig.Tracer`ni sozlaydi;
API middleware contextni ichki handlerga yetkazadi; outbox `Add` traceparent/tracestateni transactionda yozadi.
`Relay.deliver` har event uchun Extract qiladi; batchdagi bir event contexti keyingisiga oʻtmaydi.
`internal/tracing/tracing_test.go` — vazifa va parent/sampling tekshiruvlari;
`internal/outbox/tracing_test.go` — haqiqiy Postgresda saqlash va relay parentining testi.
Starter `productLookup` va `Attach` vazifalari sababli yiqiladi; `solution/` oʻz `go.mod`i bilan mustaqil ishlaydi.

## Laboratoriya: buyruqlar va haqiqiy natijalar

Docker Compose, Python 3, Go, `taskset` va benchstat kerak. Benchstat uchun:

```sh
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go install golang.org/x/perf/cmd/benchstat@v0.0.0-20261117185222-4febdb082b2c
```

`bench.sh` odatda `$HOME/go/bin/benchstat`dan foydalanadi; boshqa joyda boʻlsa `BENCHSTAT=/yoʻl/benchstat ./bench.sh`.
Avval bo‘sh portlarni tekshiring: Postgres 15775, API 18775, metrics 19076, sink 18875,
Jaeger query 16695, OTLP/HTTP 14385. Compose loyihasi `gb1002`, barcha portlar loopbackda.
`docker compose up -d --wait db jaeger` faqat shu laboratoriyaning bazasi va Jaegerini yaratadi.
Jaeger v2.23.0 all-in-one tanlandi: OTLP qabul qilish va query API uchun alohida Collector talab qilmaydi.
Xotira ombori vaqtinchalik; restart maʼlumotni yoʻqotadi. Bu production retention sxemasi emas.

`lab.sh` muhitda `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0`ni oʻrnatadi, temp `/tmp/gb-10-02-lab-*` snapshotda
binarylar quradi, shu lab bazasini seed qiladi, 600000 orders qatori qoʻshadi va ANALYZE bajaradi.
Unda **faqat labga tegishli** schema/public maʼlumot qayta yoziladi; boshqa compose bazasiga ulanmaydi.
Soʻrov — session bilan `PATCH /orders/41`, JSON note. Haqiqiy API javobi tugagandan keyin relay alohida jarayon
sifatida boshlanadi; HMAC bilan `cmd/yetkazish`ga event yuboradi. Jarayonlar SIGTERM, provider Shutdown bilan yopiladi.
Barcha stdout/stderr va Jaeger JSON dalillari `_video/evidence/`da. Temp binarylar oʻchiriladi.

```sh
docker compose up -d --wait db jaeger
./lab.sh xato
```

`xato` faqat vaqtinchalik nusxada `WorkerContext` chaqiruvini olib tashlaydi; event yetkaziladi, ammo parent bogʻlanishi uziladi:

```
HTTP 204
postgres.UPDATE 1.231 ms
PATCH /orders/{id} 7.370 ms
worker shu trace: yoʻq
XATO: worker API trace ichida topilmadi
```

```sh
./lab.sh sekin
```

```
HTTP 204
postgres.UPDATE 53.591 ms
PATCH /orders/{id} 61.067 ms
worker shu trace: ha
outbox.deliver 4.177 ms
```

`sekin` temp source nusxasida `UpdateNote` querysini quyidagicha qiladi:

```sql
UPDATE orders SET note = $3 WHERE id::text = $1::bigint::text AND user_id = $2
```

`$1::bigint` pgx parametriga bigint turini saqlaydi; keyin textga cast qilinadi. Oddiy id indeksi
`id::text` ifodasiga mos emas. EXPLAIN dalili (`sekin-plan.txt`): Seq Scan, `Rows Removed by Filter: 600001`.
Barcha nomzodlarning user_idsi bir xil; user_id indeksi ham bu tajribada qatorlarni kamaytirmaydi.
Trace `postgres.UPDATE`ni ajratadi, query rejasining o‘zi sababni tasdiqlaydi. UI waterfall uchun:
`http://127.0.0.1:16695/trace/<traceID>`; shu bajarishda UI emas, **Jaeger query API** ishlatildi:
`GET /api/traces/<traceID>`. JSONdagi `startTime` va `duration` mikrosekund, ms uchun mingga boʻlinadi.
Har span `references[].spanID` bilan parentga, `processID` bilan xizmatga bogʻlangan.

```sh
./lab.sh tuzat
```

```
HTTP 204
postgres.UPDATE 0.673 ms
PATCH /orders/{id} 4.712 ms
worker shu trace: ha
outbox.deliver 3.774 ms
```

Tuzatilgan shart `WHERE id = $1 AND user_id = $2`: cast yoʻq, egalik tekshiruvi bor.
`tuzat-plan.txt`dagi Index Scan va kamaygan span ikki mustaqil dalil. Bu bir xil seed bilan
bitta lokal taqqoslash, production percentil yoki kafolatlangan tezlashish koeffitsiyenti emas.
Worker `outbox.deliver` API spanining bolasi, **API tugagandan keyin** boshlanadi: vaqtini handlerga qoʻshmang.
Claim query qatorni oʻqimasdan traceparentni bilmaydi; uning SQL spani alohida trace boʻladi.

```sh
./lab.sh header
```

```
00-170f0d0a8234bab8567c53b145de0e7d-713d82a8f04b4fae-01
```

Bu namuna outboxdan oʻqilgan haqiqiy **55 ASCII bayt**; keyingi yugurishda IDlar oʻzgaradi.
Toʻrt maydon: `00` versiya, 32 hex belgi trace ID (16 bayt), 16 hex belgi parent span ID (8 bayt), `01` flags (sampled biti).
API yaratgan parent ID consumer spanining parenti boʻladi; consumer yangi span ID yaratadi. `tracestate` ixtiyoriy,
boʻsh boʻlishi mumkin; `TraceContext` propagator uni ham tashiydi. Context saqlash yetkazish kafolati yoki auth emas.

## Sampling va instrumentatsiya narxi

Provider `ParentBased(TraceIDRatioBased(ratio))` ishlatadi: yangi parentsiz root uchun nisbat, parent bo‘lsa
odatdagi sozlamada uning sampled qarori. Default 0.1, lab 1. Kamroq span yoziladi, ammo noyob sekin holat ham
koʻrinmasligi mumkin. Tashqi mijoz sampled parent yubora oladi; root ratio tashqi trafikka umumiy yuqori chegara emas.
Batch navbati 2048 span, batch 512: toʻlsa yozuv tushishi mumkin. `Shutdown` yangi 5s context bilan pending spanlarni
yuborishga urinadi; tarmoq xatosi yoki deadline yetkazish kafolati emas, xato logga chiqadi.

```sh
./bench.sh
```

```
noop 624.5 ns/op
OTLP 134219.0 ns/op
n=10, sinxron OTLP/HTTP
```

Bu **sinxron OTLP/HTTP eksporti**, har middleware chaqiruvi backend javobini kutadi. Noop va OTLP ayni
HTTP middleware, GET /health handleri, qayta ishlatilgan request va discard ResponseWriterdan foydalanadi.
`taskset -c 2`, `GOMAXPROCS=1`, `-count=10 -benchtime=300ms`, `b.Loop`, allocations qayd etilgan.
Kod har eksportdagi xatoni sanaydi va benchmarkni yiqitadi. Batch navbatini toʻldirib yoʻqolgan spanlar bilan
soxta arzon oʻlchov qilinmadi. Bu soʻrov uchun sinxron eksport xarajati; production batch rejimining p99,
SQL yoki tarmoq yuk testi emas. Noop ham o‘sha middleware ishlaydi, faqat span yozilmaydi.
Toʻliq benchstat (95% interval, p-value, B/op, allocs/op) `benchstat.txt`da; vaqtlar va farqni umumlashtirmang.
Go `go1.27.4 linux/amd64`, Intel Core i5-12450H, OpenTelemetry v1.47.0, pgx v5.13.0,
benchstat `golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`, PostgreSQL 18.

## Vazifa va tekshiruv

[TASK.md](TASK.md): avval `productLookup`dagi id castini tuzating, keyin `Attach` orqali relayning chiquvchi HTTP sarlavhasiga W3C kontekstini yozing.
Yechimni koʻchirmasdan, videodagi MapCarrier → HeaderCarrier farqini qoʻllang.

```sh
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 gofmt -l .
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go vet ./...
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go test ./...
(cd solution && CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go test ./...)
docker compose down -v
```

Starter natijasi: `TestProductLookupIndex` — `id ustunini cast qilmang`; `TestAttachTask` — `traceparent HTTP sarlavhasiga yozilsin: hozir ""`, exit 1.
Solution natijasi: barcha paketlar ok, exit 0. DB testlari vaqtinchalik alohida sxemalarda ishlaydi; baza yoʻq boʻlsa skip qilinmaydi.
Metrikaga trace ID label qoʻshilmadi, exemplar implementatsiyasi yoʻq. Shaxsiy body/cookie/query parametrlar eksport qilinmaydi.
Oʻrgatilgan yangi source fragmentlarining toʻliq error branchlari runnable fayllarda mavjud.

## Manbalar

- [OpenTelemetry Go instrumentation](https://opentelemetry.io/docs/languages/go/instrumentation/), [exporters](https://opentelemetry.io/docs/languages/go/exporters/), [sampling](https://opentelemetry.io/docs/languages/go/sampling/).
- [W3C Trace Context](https://www.w3.org/TR/trace-context/): traceparentning toʻrt maydoni, tracestate, sampled va xavfsizlik.
- [otel API](https://pkg.go.dev/go.opentelemetry.io/otel), [SDK trace](https://pkg.go.dev/go.opentelemetry.io/otel/sdk/trace), [OTLP/HTTP](https://pkg.go.dev/go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp), [resource](https://pkg.go.dev/go.opentelemetry.io/otel/sdk/resource), [propagation](https://pkg.go.dev/go.opentelemetry.io/otel/propagation), [trace API](https://pkg.go.dev/go.opentelemetry.io/otel/trace).
- [pgx QueryTracer](https://pkg.go.dev/github.com/jackc/pgx/v5#QueryTracer), [pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool), [Postgres EXPLAIN](https://www.postgresql.org/docs/18/using-explain.html), [expression indexes](https://www.postgresql.org/docs/18/indexes-expressional.html).
- [Jaeger all-in-one configuration](https://www.jaegertracing.io/docs/2.23/deployment/), [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).

Testning `SET LOCAL enable_seqscan=off` sozlamasi faqat vaqtinchalik test transactionida: tezlik yoki plannerning odatiy tanlovi emas, ID indeksidan foydalanish imkonini tekshiradi.

## Trace javobini oʻzingiz oʻqish

`./lab.sh sekin`dan keyin **benchmarkdan oldin** `./lab.sh izlar` bajaring. U saqlangan headerdan trace IDni oladi,
`http://127.0.0.1:16695/api/traces/<traceID>`ga haqiqiy GET yuboradi, startTime boʻyicha tartiblaydi va HTTP,
postgres.UPDATE hamda consumer nomli barcha mos spanlarni chiqaradi. Bu eng uzunini tanlab berish emas:
SQL va HTTP davomiyliklarini oʻzingiz solishtirasiz. `_video/evidence/izlar-jaeger.json`da toʻliq javob bor;
`waterfall.txt` shu haqiqiy startTime/durationlardan chizilgan (har belgi 5ms, yaxlitlangan).
Xotira backendining 20000 trace sigʻimi toʻlsa, eski trace olib tashlanadi; `izlar`ni sekin tajribasidan keyin bajaring.
API javobidagi `duration` va `startTime` mikrosekund; `references` parentni koʻrsatadi. Headerdagi parent span ID
API spani bilan bir xil ekanini lab tekshiradi. `n=10` benchmark takrorlari soni; median uchun 95% ishonch oraligʻi
raw benchstat.txtda qoladi.

Goose PATHda yoki `$HOME/go/bin/goose`da boʻlsin (GB-5.06): zarur boʻlsa
`CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go install github.com/pressly/goose/v3/cmd/goose@v3.30.2`.
API Compose stop_grace_period 20s: HTTP drain 8s va tracing shutdown 5s uchun margin.
