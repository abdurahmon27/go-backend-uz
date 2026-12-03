# GB-10.01 · Metrikalar: RED, histogram va cardinality

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi “Golang backend #74”,
kanaldagi Go backend playlistida · [yozma dars](https://haywan.uz/lab/youtube/gb#gb-10-01).

> **Go versiyasi.** Modul 10 Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Eskiroq Go kerakli versiyani birinchi
> `go run` / `go test` paytida yuklab olishi mumkin. `GOTOOLCHAIN=local` qoʻyilgan boʻlsa, Go'ni go.dev/dl orqali yangilang.
> Muallif oʻlchovi: `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0`; barcha Go buyruqlarida shu muhit ishlatilgan, gcc talab qilinmaydi.

Oldingi: [GB-9.08 · Backpressure](../gb-9-08-bosim). Asosiy oldingi checkpoint: [GB-8.08](../gb-8-08-bozor-v1).
Keyingi: GB-10.02 · OpenTelemetry trace (kanaldagi playlistda).

Bu papka GB-9.08 **solution/** snapshot'ining toʻliq davomi: domain, API, auth, pgx, goose migratsiyalar,
jobs, retry, idempotency, outbox, webhook, cursor va admission saqlangan. Farqni koʻrish:

```sh
diff -ru ../gb-9-08-bosim/solution .
```

`internal/metrics` — yangi middleware va vazifa. `cmd/api` — bozorning oʻzi, toʻliq eski handlerlar bilan.
`cmd/metrikalab` — oʻsha metrics/admission kodini bazasiz oʻlchaydigan alohida lokal laboratoriya;
`GET /products/{id}` bu laboratoriyada ataylab boʻsh handler. Uning natijasi Postgres bilan butun API throughput'i degani emas.
`solution/` — mustaqil modul va butun loyiha, faqat `UnmatchedRoute` vazifasi tugatilgan.

## Ishga tushirish

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose -p gb1001-task up -d --wait db
export DATABASE_URL=postgres://bozor:bozor-lab@127.0.0.1:15741/bozor
go test ./...
```

Starter ataylab `topilmagan yoʻllar route=unmatched boʻlishi kerak` bilan yiqiladi. [TASK.md](TASK.md) ni bajaring.
Tez tekshiruv: `go test ./internal/metrics`. Yakunda **barcha paketlar** `go test ./...` bilan oʻtsin.
Yechim: `(cd solution && go test ./...)` — oʻtadi. Testlar bazada oʻz sxemasini yaratib, tugagach oʻchiradi.
Baza boʻlmasa test aniq koʻrsatma bilan yiqiladi, tekshiruv oʻtkazib yuborilmaydi.

Haqiqiy API uchun migratsiya (goose oʻrnatilgan boʻlsa) va API:

```sh
export GOOSE_DRIVER=postgres GOOSE_DBSTRING="$DATABASE_URL" GOOSE_MIGRATION_DIR=migrations
goose up
PORT=18741 BOZOR_METRICS_ADDR=127.0.0.1:19074 go run ./cmd/api
```

Ikkinchi terminalda:

```sh
curl http://127.0.0.1:18741/health
curl http://127.0.0.1:19074/metrics
```

Birinchi javob `ok`. `/metrics` **ommaviy mux'da yoʻq**. `BOZOR_METRICS_ADDR` faqat loopback IP qabul qiladi.
Caddy bu portga yoʻnaltirmaydi. Alohida hostdagi Prometheus uchun ichki tarmoq, firewall va autentifikatsiya
qoidalarini alohida ishlab chiqing. Metrikalar ichki route va trafikni oshkor qiladi.
Bu dars tashqi serverga hech narsa joylamaydi.

## Aynan nima sanaladi?

- `bozor_http_requests_total{route,status}`: tugagan handlerlar, muvaffaqiyat va xatolar birga.
- `bozor_http_errors_total{route}`: tugagan handlerning `500` va undan yuqori javobi, shu jumladan admission qaytargan `503`.
- `bozor_http_request_duration_seconds{route,status}`: route qidiruvidan keyingi taymerdan handler va keyingi sanagich yangilanishlarigacha vaqt; tarmoq orqali mijozga yetib borish vaqti kirmaydi.

`CounterVec` label birikmasi uchun alohida `Counter` yaratadi; `HistogramVec` ham shu usulda histogramlarni ajratadi.
`WithLabelValues(...).Inc()` bittaga oshiradi, `Observe(seconds)` vaqtni yozadi. `promhttp.HandlerFor` —
`promhttp.Handler`ning aniq registry bilan ishlaydigan shakli; global registry ishlatilmaydi.
`statusWriter` birinchi yakuniy statusni saqlaydi, body birinchi yozilsa `200`, takroriy yakuniy headerni tashlaydi.
`Unwrap` `ResponseController`ga asl writer'ni beradi; bu dars WebSocket/Flusher interfeyslarini va'da qilmaydi.
`http.ErrAbortHandler` kabi tugallanmagan javoblar bu **completed** metrikaga kirmaydi, alohida transport kuzatuvi kerak.

Mux `Handler(r)` qaytargan **pattern** ishlatiladi. `requestID` va boshqa qavatlar `r.WithContext` bilan request'ni
nusxalaydi; tashqi `r.Pattern` yangilanmasligi mumkin. Shu sabab pattern oldindan aniqlanadi. Ichki admin mux'da
tashqi `/admin/` guruhiga birlashadi: chegaralangan, lekin mayda admin route tahlili uchun alohida ichki oʻlchov kerak.
Topilmagan yoʻllar starterda tugallanmagan: vazifa ularni bitta `unmatched` labelga yigʻadi.

## Oʻlchovni qaytarish (Linux + Docker)

Avval `18874`, `19074`, `19075` portlari boʻsh boʻlsin. Skript port band boʻlsa boshqa jarayonga tegmasdan toʻxtaydi.
Har yugurishda **yangi** `gb-10-01-prom-<tasodifiy>` konteyner, vaqtinchalik konfiguratsiya va toza TSDB yaratiladi.
Rasmiy image: `prom/prometheus:v3.16.0`, digest `sha256:e04987641b57704f408e31f6373ba4138ecf27cb4a165d24aabb6c38fddd0f06`.
Faol `/metrics` faqat `127.0.0.1:19074`, Prometheus API `127.0.0.1:19075`. Linux host networking ishlatiladi.
Skript `finally` ichida faqat oʻz konteyneri va child jarayonlarini toʻxtatadi, oʻz TSDB'sini oʻchiradi.

```sh
python3 _video/measure.py hist
python3 _video/measure.py card
```

`hist`: ikki mustaqil yugurish, har birida 65 sekund, 40 soʻrov/s, 2600 soʻrov; tez javob uchun 20 ms,
har oʻninchisiga 80 ms kutish. Generator sakkiz worker bilan boshlanish vaqtini rejalashtiradi;
bu kichik boshqariladigan tajriba, yuqori yukdagi generator aniqligi GB-10.03 da chuqurlashadi.
Oxirida 80 parallel preview soʻrovi GB-9.08 admission orqali oʻtadi. Ikkala yugurishda 72 ta `503`, Errors ham 72.
Prometheus har sekund scrape qiladi. `[1m]` oxirgi bir daqiqa; yakuniy soʻrov oldidagi bo‘sh soniyalar tufayli
rate aynan 40 emas (qayd: 37.83 va 37.36/s). Noldan boshlanish oynasi va restart `rate`ning talqiniga taʼsir qiladi.

Yomon bucketlar `[.001, 1]`; yaxshi bucketlar `[.015, .025, .075, .085, .1, .25, 1]` sekundda.
Classic bucketlar **cumulative**: `le="0.085"` avvalgi kichik chegaralarni ham oʻz ichiga oladi.
`+Inf` va `_count` barcha kuzatuvlar, `_sum` vaqtlar yigʻindisi.
`histogram_quantile` bucket ichida tekis taqsimot deb interpolatsiya qiladi. Baho aniqligi bucket kengligiga bogʻliq.
Mijoz percentili va handler percentili turli chegarada oʻlchanadi: farqning hammasini bucket xatosi demang.
Mijoz uchun saralangan roʻyxatdan nearest-rank (ceil(q*N)) olindi; histogram esa oxirgi daqiqalik hisob.
Native histogramlar rasmiy tavsiyada afzal; classic bu darsning xom formatni va xatoni oʻqish laboratoriyasi uchun tanlangan.

`card`: bir xil 10 000 products path; xom URL label va mux shabloni, alohida toza jarayonlar/TSDBlar.
Prometheus `count` soʻrovi faqat products seriyalarini sanaydi; RSS `process_resident_memory_bytes`dan olinadi.
7 ta finite bucket + `+Inf` + `_sum` + `_count` + requests = har route uchun 11 qator.
Xom label: 110 000 qator, RSS 9.9 → 63.1 MiB. Shablon: 11 qator, RSS 9.9 → 14.6 MiB.
Bu server jarayonining RSS'i, faqat histogram obyektlari yoki Prometheus xotirasi emas; ikki jarayon baseline'i ham koʻrsatilgan.
Tuzatgandan keyin eski Prometheus qatorlari darhol oʻchmaydi: tajribada adolatli taqqoslash uchun toza TSDB ishlatilgan.
Raw path va user ID labelga kirmaydi; alohida soʻrovni topish uchun oldingi darslardagi log request ID'sini ishlating.

PromQL ifodalari: [_video/queries.promql](_video/queries.promql). API soʻrovi `GET /api/v1/query?query=…`;
`measure.py` uni URL-encode qilib ishlatadi. Xom tekshiruv uchun `GET /api/v1/status/tsdb` natijalari ham evidence'da.
Prometheus'ni qoʻlda ishlatish: `docker compose --profile metrics up -d prometheus` (native API bilan).
Compose'dagi Docker API image'ining loopback'i alohida network namespace; bu host scrape'iga mos emas,
shu darsda API **native** ishlatiladi.

## Videodagi buyruqlar va haqiqiy natijalar

Quyidagi ekran skripti o‘lchov fayllaridan satrlarni tanlaydi; u yangi yuk tajribasini yashirincha boshlamaydi.
Toʻliq xom javoblar, client vaqtlar, TSDB holati, test va benchmark chiqishlari [_video/evidence](_video/evidence) ichida.
Oʻlchovlarni qayta olish uchun yuqoridagi `measure.py` buyruqlarini bajaring.
`go get github.com/prometheus/client_golang@v1.25.0` qayta bajarildi: allaqachon mavjud versiya, chiqish yoʻq.

`./_video/ekran.sh counter`:

```text
# HELP bozor_http_requests_total Completed HTTP requests.
# TYPE bozor_http_requests_total counter
bozor_http_requests_total{route="GET /delay",status="204"} 2600
```

`./_video/ekran.sh hist-type`:

```text
# HELP bozor_http_request_duration_seconds Completed HTTP request duration in seconds.
# TYPE bozor_http_request_duration_seconds histogram
```

`./_video/ekran.sh buckets`:

```text
bozor_http_request_duration_seconds_bucket{route="GET /delay",status="204",le="0.025"} 2340
bozor_http_request_duration_seconds_bucket{route="GET /delay",status="204",le="0.085"} 2600
bozor_http_request_duration_seconds_bucket{route="GET /delay",status="204",le="+Inf"} 2600
```

`./_video/ekran.sh sum-count`:

```text
bozor_http_request_duration_seconds_sum{route="GET /delay",status="204"} 68.13058395600021
bozor_http_request_duration_seconds_count{route="GET /delay",status="204"} 2600
```

`./_video/ekran.sh errors`:

```text
bozor_http_errors_total{route="GET /notification-preview"} 72
bozor_http_requests_total{route="GET /notification-preview",status="503"} 72
```

`./_video/ekran.sh histogram`:

```text
usul             p50(ms)   p99(ms)
yomon: client     20.72     81.61
yomon: baho      500.50    990.01
yaxshi: client     20.74     81.61
yaxshi: baho       20.56     84.00
```

`./_video/ekran.sh cardinality`:

```text
usul       series     RSS: oldin → keyin (MiB)
xom        110000     9.9 → 63.1
yaxshi         11     9.9 → 14.6
```

`./_video/ekran.sh benchmark`:

```text
usul      ns/op (ishonch)   B/op  allocs/op
plain    136.80 (±19%)   0     0
metrics  409.50 (±5%)   27     2
farq: 272.70 ns/soʻrov
```

`./_video/ekran.sh task`:

```text
FAIL: TestUnmatchedRouteTask
… topilmagan yoʻllar route=unmatched boʻlishi kerak
```

## Benchmarkni qaytarish

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go install golang.org/x/perf/cmd/benchstat@v0.0.0-20261117185222-4febdb082b2c
./_video/benchmark.sh
```

Skript ichida `GOMAXPROCS=1 taskset -c 2 go test ./internal/metrics -run '^$' -bench '^BenchmarkRequest$'
`-benchmem -count=10 -benchtime=300ms` ishlatiladi. `-run '^$'` vazifa testini benchmarkdan ajratadi;
yakuniy vazifa tekshiruvi esa uni oʻtkazib yubormaydi. Ikkala handler bir xil oldindan yaratilgan request/writer bilan,
yadro 2 da; metrika children qizdiriladi, `b.Loop` setup vaqtini hisoblamaydi. Routing lookup va writer xarajati ham instrumentatsiyaga kiradi.
Benchstat medianlari 136.8 va 409.5 ns/op, medianlar ayirmasi — taxminan 272.70 ns/soʻrov, 27 B va 2 allocation.
Plain'dagi ±19%, metrics'dagi ±5% — mediananing 95% ishonch oraligʻi: bu shared mashina; undan universal overhead foizi yoki throughput vaʼdasi chiqarmang.
Tarmoq, DB, parallel contention va scrape yoʻq. Xom takrorlar evidence/bench.txt ichida.

## Tozalash

```sh
docker compose -p gb1001-task down -v
```

Qoʻlda koʻtarilgan Prometheus uchun uni yaratgan compose project nomi bilan `down -v` ishlating.
Skriptlar boshqalar konteyneri, volume'i yoki jarayonini oʻchirmaydi. Port band boʻlsa boshqa project'ni toʻxtatmang.

## Manbalar

- [Prometheus metric types](https://prometheus.io/docs/concepts/metric_types/)
- [Histogram va summary, bucket xatosi va native format](https://prometheus.io/docs/practices/histograms/)
- [Metric/label nomlari, yuqori cardinality](https://prometheus.io/docs/practices/naming/)
- [Instrumentation va hisoblagichlar](https://prometheus.io/docs/practices/instrumentation/)
- [PromQL histogram_quantile va rate](https://prometheus.io/docs/prometheus/latest/querying/functions/)
- [client_golang/prometheus](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus)
- [promhttp HandlerFor](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus/promhttp#HandlerFor)
- [net/http ServeMux.Handler](https://pkg.go.dev/net/http#ServeMux.Handler)
- [Prometheus security model](https://prometheus.io/docs/operating/security/)
- [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat)

## Sogʻlom servis va davomiylik populyatsiyasi

Errors child birinchi `500+`gacha yoʻq boʻlishi mumkin. Shuning uchun umumiy xato tezligi:

```promql
sum(rate(bozor_http_errors_total[1m])) or vector(0)
```

`or` chap natija boʻsh boʻlsa oʻngdagini oladi, `vector(0)` bitta nol qiymat beradi. Umumiy xato ulushi:

```promql
(sum(rate(bozor_http_errors_total[1m])) or vector(0))
/ sum(rate(bozor_http_requests_total[1m]))
```

Trafik umuman yoʻq boʻlsa ulush aniqlanmagan (`0/0`, NaN). Boshlangʻich scrape namunasi yetmasa ham rate hali mavjud
boʻlmasligi mumkin; nol fallback kuzatuv yoʻqligini sogʻlom target deb tasdiqlamaydi. Target up holatini ham kuzating.
Toʻliq native bozor API'si + haqiqiy Postgres + lokal Prometheus bilan `_video/api_smoke.py` tekshirildi:
first5xx oldidan sogʻlom xato tezligi 0, products404=10, preview soʻrovlari80, admission503=72 va Errors72.

```sh
DATABASE_URL=postgres://bozor:bozor-lab@127.0.0.1:15741/bozor python3 _video/api_smoke.py
```

API smoke bazani oʻchirmaydi/seed qilmaydi; avval yuqoridagi `goose up` bajarilsin.
`/products/1` bu toza bazada 404; bozorning haqiqiy pgx handleridan oʻtadi. Bozor API logi, xom metrics va JSON dalil evidence'da.

Duration'da **status ham label**: accepted va tez503 javoblarini birlashtirib past p99 bilan xotirjam boʻlib qolmaymiz.
Masalan, `route="GET /notification-preview",status="204"` muvaffaqiyatli ishlar; status503 esa alohida vaqtlar.
`_video/queries.promql` delay tajribasida aynan status204 ni tanlaydi. Bu GB-9.08ning “radlarni qabul qilingan javoblarga
aralashtirmaymiz” qoidasini saqlaydi. Statuslar xizmat yozadigan cheklangan HTTP kodlaridir.

TASKdagi test helperlari va Go/Compose flaglari [TASK.md](TASK.md) oxirida izohlangan. `b.Loop` mexanikasi GB-11.01 ga
aniq qoldirilgan; bugun faqat oʻlchov chegarasi va real natijani talqin qilamiz. Trace esa GB-10.02ning mavzusi.
