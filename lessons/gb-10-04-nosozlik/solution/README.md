# GB-10.04 · Game day: ataylab nosozlik va dalil bilan tashxis

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: kanaldagi "Golang backend #77".
Yozma dars: [haywan.uz/lab](https://haywan.uz/lab). [Vazifa](TASK.md), `go test` oʻtguncha. Tayyor lokal runner orqali tajribani qaytarasiz.

> **Go versiyasi.** Modul 2 va keyingi darslar Go 1.27 (`go.mod`: `go 1.27`).
> Oʻlchov va testlarda `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0`; gcc ishlatilmaydi.
> Eski Go toolchainni yuklab olishi mumkin. `GOTOOLCHAIN=local` boʻlsa [go.dev/dl](https://go.dev/dl/) orqali yangilang.
> Videoda kelajakdagi til imkoniyatiga vaʼda berilmaydi.


Oldingi: [GB-10.03 yuk testi](../gb-10-03-yuk). Asos: [GB-10.02 trace](../gb-10-02-izlash),
[GB-10.01 metrics](../gb-10-01-metrikalar), [GB-9.08 admission](../gb-9-08-bosim),
[GB-9.02 retry](../gb-9-02-retry).
Keyingi asosiy: GB-11.01 benchmarks (kanaldagi playlistda); GB-10.05 gRPC va GB-10.06 SSE/WebSocket tanlov darslari.

**Bitta ish:** lokal dependency faultini oldindan yozilgan reja bilan tekshirib, tiklanish va postmortem dalilini saqlang.
Bu GB-10.03 solutionining **toʻliq snapshoti**. `cmd/api`, jobs/outbox, Product/Order/User, himoyalar,
migratsiyalar saqlangan. Yangi `cmd/gameday` lokal adapteri haqiqiy `store.Store.List`ni chaqiradi;
Toxiproxy uning pgx pooli va haqiqiy Postgres orasida. SQLga sleep yoki soxta latency qoʻshilmadi.
Asosiy API katalog routeʼida admission/retry avval avtomatik ulanmagan: yangi adapter ularni aniq ulaydi.
API/worker/relay Compose xizmatlari saqlangan, game day runner ulardan yangi nusxa koʻtarmaydi.

## Avval reja, keyin run

[REJA.md](REJA.md) faultdan oldingi hujjat: gipoteza, blast radius, abort, kutilgan RED/trace/log,
yuk sharti, tiklanish mezoni. [POSTMORTEM.md](POSTMORTEM.md) haqiqiy timeline, impact, taxmin chegarasi va action items.
Linux, Docker Compose, Python 3, taskset, Go kerak. Runnerdagi CPU8/9 shu mashinadagi alohida fizik core4/5;
boshqa mashinada `_gameday/run.py`dagi affinityni `lscpu -e=CPU,CORE,SOCKET` boʻyicha moslang.
Render navbati fonda ishlaydi; muhit `natija/gameday/environment.json`, har fazaning `*-stats.json`ida saqlangan.

Loopback portlar oldindan tekshiriladi: Postgres 15843 (test), Toxiproxy data 15845, control 18474,
adapter 18843, metrics 19142, Prometheus 19143, Jaeger UI 16743, OTLP 14443. Faqat Compose loyihasi **gb1004**;
volume nomlari `gb1004_pgdata`, `gb1004_promdata`. Boshqa konteyner va volumelarga tegilmaydi.

Videodagi buyruqlar shu mashinada bajarildi (`gameday.sh` Go muhitini oʻzi eksport qiladi):

```sh
./gameday.sh reja
./gameday.sh run
./gameday.sh hisobot
cat natija/gameday/red.txt
cat natija/gameday/latency-waterfall.txt
cat natija/gameday/latency-log.txt
./gameday.sh xato
cat POSTMORTEM.md
./gameday.sh tozalash
```

`reja` REJA.mdni chiqaradi. `run` faqat db, toxiproxy, jaeger, prometheusni koʻtaradi,
Go binarylarni tempda build qiladi; childlar va toxiclar `finally`da yopiladi.
Docker run oxirida testlar uchun qoladi; `tozalash` faqat shu loyiha resursini olib tashlaydi.
`hisobot` xom JSON va metricsdan jadval/bucketlarni qayta hisoblaydi, yuk yubormaydi.
`xato` qasddan exit 1: tez radni muvaffaqiyat deb olish xatosi.
Videodagi `out:`lar quyidagi haqiqiy chiqishlardan muhokama qilingan satrlargacha qisqartirilgan:

```text
normal: open n=400 503=0 errors=0 | p50=1.265 p99=1.927 ms | p99.9=3.840 max=3.840 ms
latency: open n=400 503=241 errors=0 | p50=1.157 p99=252.184 ms | p99.9=252.533 max=252.533 ms
timeout: open n=400 503=246 errors=0 | p50=1.104 p99=252.190 ms | p99.9=252.537 max=252.537 ms
retry: open n=400 503=260 errors=0 | p50=0.997 p99=519.708 ms | p99.9=522.601 max=522.601 ms
live-recovery: open n=400 503=0 errors=0 | p50=1.258 p99=2.078 ms | p99.9=3.440 max=3.440 ms
recovery: open n=400 503=0 errors=0 | p50=1.274 p99=2.025 ms | p99.9=3.664 max=3.664 ms
```

| faza | n | success | 503 | 504 | p99 ms | attempts |
|---|---:|---:|---:|---:|---:|---:|
| normal | 400 | 400 | 0 | 0 | 1.927 | 400 |
| latency | 400 | 25 | 241 | 134 | 252.184 | 159 |
| timeout | 400 | 0 | 246 | 154 | 252.19 | 154 |
| retry | 400 | 0 | 260 | 140 | 519.708 | 156 |
| live-recovery | 400 | 400 | 0 | 0 | 2.078 | 400 |
| recovery | 400 | 400 | 0 | 0 | 2.025 | 400 |


**`errors=0` faqat generator transport xatosi nol.** HTTP 503 alohida, 504 other_statusda;
server RED errors ikkala 5xxni ham sanaydi. 80/s ×5 s har fazada400 reja, hammasi saqlangan.
Client percentili planned→response body oxiri; server histogrami handler chegarasi; ularni aynan teng demang.
`red.txt`: cumulative bucketlar warmupdan oldingi/yakun farqi, rolling PromQL soʻrovi emas.

```text
normal 200 le=0.025s: 400/400
latency 200 le=0.1s: 0/25
latency 200 le=0.25s: 25/25
GET /products 225.681 ms
postgres.SELECT 202.738 ms
{"trace_id": "e8212c9d6b0789b4f43aac469643099b", "status": 200, "dur_ms": 225, "err": null}
XATO: tez 503 bajarilgan ish emas
Tuzatish: success va xatoni ham tekshiring
```

Waterfall [latency-waterfall.json](natija/gameday/latency-waterfall.json)dagi startTime/durationdan olinadi;
xom parent/child payload [latency-traces.json](natija/gameday/latency-traces.json)da. Tanlangan success logi bilan
trace_id tengligi tekshiriladi. Adapter sc=SpanContextFromContext(...), TraceID().String()ni slogga qoʻshadi.
Eski cmd/api logi request_id yozadi, trace_id korrelyatsiyasi haqida eski API uchun daʼvo yoʻq.

Timeout toxic javob baytlarini toʻxtatib1500 msda connectionni yopadi; attempt250 ms oldin tugaydi.
Admission8 joy /700 ms umumiy muddat; retry policy max2 attempt, base20 ms /max40 ms full jitter,
shared16 token va success0.1 refill. Extra retry =156−140=16; bajarilgan SQLlar soni emas.
Yuk generatori GB-10.03dan aynan saqlangan, application retry yoʻq. HTTP Transport reuse holatida past darajadagi
idempotent retry qilishi mumkin; client samplesni transport attempts deb atamang.

`live-recovery` toxic oʻchirilgan **oʻsha adapter processi**; keyin2 s warmup va400/400 success.
`recovery` mustaqil yangi processdagi tasdiq. REJA p99≤10 ms va lag max≤100 msni oldindan belgilagan;
normal1.927 ms, live2.078 ms, fresh2.025 ms shu mezonga mos. Bu production SLO yoki aynan tenglik kafolati emas.

GB-10.03dagi `baseline.csv` aynan `natija/gb1003-baseline.csv`ga saqlangan. U bazasiz notification simulyatsiyasi,
shuning uchun yangi DB baselineiga tezlik nisbati qilib solishtirilmaydi. Birinchi abort va search API404 dalillari
`natija/gameday/exploratory-*`da sabab bilan qolgan. Hech bir noqulay run yakuniy natijadan jim chiqarilmadi.

## Vazifa va snapshot self-test

[TASK.md](TASK.md): `internal/gameday/RecoveryError`ni yozing. Starterda maqsadli Uzbek FAIL, solutionda PASS.
RecoveryError checker sintetik shartlar bilan birga saqlangan haqiqiy normal/recovery/latency JSONlarini ham tekshiradi.
Testlar haqiqiy Postgresdan foydalanadi (har test alohida schema), baza yoʻq boʻlsa actionable FAIL, skip emas.

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db
gofmt -l .
go vet ./...
go test ./...
(cd solution && go test ./...)
docker compose --profile metrics down -v
```

Toʻliq yechimni starter nusxasiga `solution/cmd` va `solution/internal` bilan koʻchirsangiz,
`go test ./...` oʻtadi. Solution oʻz go.mod/go.sum bilan mustaqil.
Farqni koʻrish: `diff -ru ../gb-10-03-yuk/solution .` (chiqish uzun, faqat lokal koʻrish).
Oldingi `_video/lab.py`, `_load/lab.py`, lab.sh/yuk.sh va natija ham snapshotda; yangi ish gameday.shda.

## Manbalar va APIlar

- [Toxiproxy README / toxics](https://github.com/Shopify/toxiproxy#toxics): latency±jitter, downstream,
  timeout va DELETE. Rasmiy image ghcr.io/shopify/toxiproxy:2.13.0.
- [Google SRE: Postmortem Culture](https://sre.google/sre-book/postmortem-culture/): blameless tahlil va action items.
- [context](https://pkg.go.dev/context): WithTimeout, CancelFunc, Background, DeadlineExceeded;
  [errors](https://pkg.go.dev/errors): Is, Join; [time](https://pkg.go.dev/time): Now, Since, Millisecond, Second, Duration.Milliseconds.
- [net/http](https://pkg.go.dev/net/http): HandlerFunc/ServeHTTP, Request.Context, NewServeMux/Handle/HandleFunc,
  Header/Set, WriteHeader, StatusOK/StatusGatewayTimeout; Server.ListenAndServe/Shutdown/Close, timeout maydonlari.
- [net](https://pkg.go.dev/net): SplitHostPort, ParseIP, IsLoopback; [os](https://pkg.go.dev/os): Stdout/Stderr, Getenv, ReadFile, Exit, Interrupt;
  [os/signal](https://pkg.go.dev/os/signal): NotifyContext; [syscall](https://pkg.go.dev/syscall): SIGTERM.
- [log/slog](https://pkg.go.dev/log/slog): NewJSONHandler, New, SetDefault, Info;
  [sync/atomic](https://pkg.go.dev/sync/atomic): Int64.Add/Load; [json](https://pkg.go.dev/encoding/json): NewEncoder/Encode, Unmarshal.
- [flag](https://pkg.go.dev/flag): String, Bool, Parse; [fmt](https://pkg.go.dev/fmt): Errorf, Fprintln;
  [testing](https://pkg.go.dev/testing): T.Run/Errorf.
- [pgxpool](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool): ParseConfig, MinConns/MaxConns, ConnConfig,
  NewWithConfig, Ping, Acquire/Release, Query/Exec/Close;
  [pgx](https://pkg.go.dev/github.com/jackc/pgx/v5): QueryTracer, QueryExecModeSimpleProtocol, Rows.Close/Err;
  [stdlib](https://pkg.go.dev/github.com/jackc/pgx/v5/stdlib): OpenDBFromPool.
- [goose](https://pkg.go.dev/github.com/pressly/goose/v3): Provider.Up;
  [database/sql](https://pkg.go.dev/database/sql): DB.Close.
- [OpenTelemetry trace](https://pkg.go.dev/go.opentelemetry.io/otel/trace): SpanContextFromContext, TraceID, String.
  Qayta ishlatilgan metrics/tracing/loadtest/retry APIlari oldingi dars README manbalarida; kodi shu snapshotda.
- [Go1.27 release notes](https://go.dev/doc/go1.27), [Prometheus histogramlar](https://prometheus.io/docs/practices/histograms/).

Dalilni fault yubormasdan tekshirish: `python3 _gameday/check_evidence.py`.
Har faza uchun oʻlchov oynasidagi loglar `*-measured-logs.jsonl`da; retryda success=0 boʻlsa success trace eksport qilinmaydi.
