> **Reference javob.** `BaselineError` yozilgan; shu papkada `go test ./...` oʻtadi.

# GB-10.03 · Halol yuk testi: p99, coordinated omission va baseline

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: kanaldagi
"Golang backend #76" · yozma dars: [haywan.uz/lab](https://haywan.uz/lab).

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`).
> Oʻlchovda `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` ishlatilgan. Eski Go kerakli toolchainni yuklab olishi mumkin;
> `GOTOOLCHAIN=local` boʻlsa [go.dev/dl](https://go.dev/dl/) orqali yangilang. Bu video tilda hali yoʻq imkoniyatni vaʼda qilmaydi.

Oldingi: [GB-10.02 · OpenTelemetry trace](../gb-10-02-izlash).
Asos: [GB-10.01 · metrikalar](../gb-10-01-metrikalar), [GB-9.08 · backpressure](../gb-9-08-bosim).
Keyingi: GB-10.04 · Game day (kanaldagi playlistda; papka nashrdan keyin).

**Bitta ish:** bozor yuk hisobotida rejalangan kutishni saqlang va takrorlarni solishtiring.
Bu GB-10.02 **solution**ining butun snapshoti: API, Postgres, outbox, worker, metrics va tracing saqlangan.
Yangi `cmd/yuklab` bozorning mavjud `internal/notice`, `internal/admission`, `internal/metrics` paketlarini
bazasiz lokal tajribaga ulaydi. Bu taymerli bildirishnoma simulyatsiyasi; haqiqiy buyurtma/SQL/TLS/tarmoq sigʻimi oʻlchovi emas.
`Product`, `Order`, `User` nomlari va asosiy API semantikasi oʻzgarmagan. Alohida lab trace eksport qilmaydi;
GB-10.02 trace kodi toʻliq API snapshotida bor.

## Nima ishlaydi

- **Closed-loop:** N worker; har biri tanani oʻqib yopish tugagach keyingisini boshlaydi. Server kutdirsa, kelish tezligi kamayadi.
- **Open-loop / constant-arrival-rate:** `epoch + i/rate` mustaqil jadvali; har muddatga alohida goroutine.
  `time.Sleep(time.Until(planned))` kech uygʻonishi mumkin; jadval rejalangan, oldingi javobni kutmaydi. `time.Ticker` sekin qabul qiluvchida
  tick tashlashi mumkin, shu sabab indeksdan muddat hisoblanadi. Generator kechiksa ham hech bir indeks yoʻqolmaydi.
- `LatencyNS = response-end − planned`; `WireNS = response-end − actual-start`; `LagNS = actual-start − planned`.
  Bu yerda wire — Go HTTP mijozining toʻliq almashinuvi (transport ichidagi kutish ham bor), sof tarmoq vaqti emas.
  Body oxirigacha oʻqiladi, yopiladi, read/close xatolari ham qayd qilinadi. Application/503 retry va redirect yoʻq. Oddiy `http.Transport` ishlagan reused connectionda idempotent GETni avtomatik qayta urinishi mumkin; `Sample` sanogʻi past darajadagi HTTP attempt sanogʻi emas.
- Har **tugagan yoki xato bilan tugagan** soʻrov `Sample` boʻlib qoladi. 2xx, 503, soʻrov/oʻqish/yopish xatosi va boshqa status
  alohida sanaladi. `all` taqsimoti xato/timeoutlarni ham ularning tugashigacha oʻlchangan vaqti bilan saqlaydi;
  `ok` faqat 2xx. Timeout haqiqiy cheksiz kutish emas: natija timeout chegarasida kesiladi, xato sonini oʻqing.
- Exact sorted nearest-rank: `ceil(p*n)`-chi namuna; `p50`, `p99`, `p99.9`, max va n.
  Kichik tajribada barcha nanosekundlar saqlanadi; histogramning aniqlik kvantlash xatosi yoʻq.
  Katta/uzoq tajribada xotira narxi sabab HDR histogram foydali. Histogramning oʻzi omissionni tuzatmaydi;
  HDR expected-interval correction alohida model/taxminga tayanadi, bu lab synthetic namuna qoʻshmaydi.
- `cmd/yuktest` faqat aniq loopback IP bilan `http` manzilini qabul qiladi. Muddat ≤30 s, rate ≤1000/s,
  worker ≤32; eng katta ochiq reja 30000 ta. Bu umumiy cheksiz production load generator emas.

## Muhit va qayta bajarish

Linux, Intel i5-12450H. `taskset -c 8` — server, `taskset -c 9` — generator;
`lscpu -e=CPU,CORE,SOCKET`da ular fizik core 4 va 5. `GOMAXPROCS=1`, gcc/cgo ishlatilmaydi.
CPU affinity resursni eksklyuziv bermaydi. **Render navbati va boshqa servislar fonda ishlaydi**;
`natija/*environment.json` va har reportning `load_after` maydonida `/proc/loadavg` yozuvi bor.
Boshqa Linux mashinada `SERVER_CORE` / `CLIENT_CORE`ni `lscpu` boʻyicha ikki alohida fizik yadroga belgilang.
Python 3, taskset (util-linux), Go talab qilinadi; yangi Go dependency qoʻshilmadi.

Har run: yangi server processi → 2 s server warmup (hisobotga kirmaydi; oʻlchov client processi/transporti yangidan ochiladi) → metrics reset → 8 s boshlash oynasi → oxirgi javobni kutish.
Open: 400/s, 3200 muddat. Closed: 4 worker. Bu **teng throughput** solishtiruvi emas;
kelish modelini qasddan almashtiramiz. Stall: `/arm` POSTdan 2 s keyin 1.5 s umumiy toʻsiq boshlanadi; shu oraliqdagi preview soʻrovlari uning oxirigacha kutadi.
Bu Linux processini toʻliq muzlatish emas: handler ichidagi boshqariladigan toʻsiq; keyin noticeʼning 8 joyli navbati ham boʻshaydi.
Warmupdan keyingi hech bir sample dropped emas. Max lag katta boʻlsa generator/muhit ham tekshiriladi.
Runlar faqat oʻzimiz yaratgan `127.0.0.1:0` tasodifiy listenerga boradi. Skript faqat oʻz child PIDlarini kutib yopadi.

Quyidagi buyruqlar shu mashinada qayta bajarildi; `yuk.sh` kerakli Go muhitini oʻzi eksport qiladi:

```sh
./yuk.sh baseline
./yuk.sh omission
./yuk.sh shed
./yuk.sh summary
cat natija/open-stall-1.txt
./yuk.sh tekshir
```

`baseline`: bir xil kodning A/B guruhlarini A1, B1, A2, B2, A3, B3 tartibida ishlatadi.
`omission`: closed/open uch juft; `shed`: aynan GB-9.08 admission bilan open run; admission faqat `-shed` bilan yoqiladi.
`summary` barcha yakuniy JSONdan CSVni qayta hisoblaydi. Har run stdouti `.txt`, har namuna `.json`,
serverning xom expositioni `*-metrics.txt`da. `baseline.csv` keyingi darsning boshlangʻich dalili;
`summary.json` filtrlangan, qulay mashina oʻqiydigan jadval. P50/P99/P99.9/maxni aralashtirib oʻrtachalamaymiz.

## Shu mashinadagi yakuniy natija

| yugurish | n | p50 ms | p99 ms | p99.9 ms | max ms | 503 | lag max ms |
|---|---:|---:|---:|---:|---:|---:|---:|
| baseline-a-1 | 3200 | 5.941 | 8.841 | 16.285 | 19.997 | 0 | 4.299 |
| baseline-a-2 | 3200 | 5.940 | 7.103 | 8.489 | 10.635 | 0 | 2.992 |
| baseline-a-3 | 3200 | 5.931 | 7.066 | 9.316 | 9.469 | 0 | 2.930 |
| baseline-b-1 | 3200 | 5.939 | 7.366 | 9.139 | 10.880 | 0 | 3.903 |
| baseline-b-2 | 3200 | 5.939 | 7.341 | 13.242 | 17.879 | 0 | 3.019 |
| baseline-b-3 | 3200 | 5.953 | 7.608 | 12.694 | 14.700 | 0 | 3.009 |
| closed-stall-1 | 4613 | 5.551 | 7.077 | 9.493 | 1503.855 | 0 | 0.001 |
| closed-stall-2 | 4622 | 5.572 | 6.554 | 10.155 | 1506.353 | 0 | 0.007 |
| closed-stall-3 | 4618 | 5.572 | 6.379 | 10.024 | 1505.844 | 0 | 0.001 |
| open-shed-1 | 3200 | 6.531 | 10.354 | 1499.867 | 1506.281 | 606 | 4.979 |
| open-stall-1 | 3200 | 6.181 | 1728.973 | 1895.542 | 1988.429 | 0 | 11.983 |
| open-stall-2 | 3200 | 6.166 | 1654.719 | 1811.035 | 1837.091 | 0 | 10.209 |
| open-stall-3 | 3200 | 6.411 | 1690.745 | 1899.089 | 1936.515 | 0 | 12.465 |


Birinchi closed/open juftida p99 **7.077 ms → 1728.973 ms**, qariyb
**244.3 marta** farq. Bular generator modelining farqi, serverning tezlashishi emas.
Closed maksimumi 1503.855 ms: sekin javob bor, p99 uni qamramadi.
Uch juftning barchasi shu hodisani qaytardi; namunalar soni va chekka qiymatlar jadvalda qolgan.
Open yuqori percentili 1.5 s stallning oʻzidan ham kattaroq: notice cheklangan sigʻimining tiklanish navbati bor.
Start lag maksimumi millisekundlarda, sekundlik farqni tushuntirmaydi; raw JSONda `latency = lag + wire`ni tekshirish mumkin.

A p99 oraligʻi 7.066..8.841 ms;
B 7.341..7.608 ms.
Oraliqlar kesishadi; kod ham bir xil. **Tezlashish daʼvosi yoʻq**. Uch takror kuchli statistik xulosa uchun oz;
bu takrorlar tarqalishini yashirmaslik uchun kichik oʻquv baselineidir. Ishdagi taqqoslashda oldindan belgilangan
koʻproq takrorlar, bir xil muhit va alohida xato budjeti kerak boʻlishi mumkin.

Dastlabki baseline tekshiruv testlari bilan ustma-ust tushgan: A3 p99 119.825 ms va max lag 22.790 ms.
**Butun dastlabki A/B toʻplami** `natija/exploratory/`da sabab bilan saqlandi; faqat noqulay A3 tashlanmadi.
Asosiy jadval toʻliq yangidan, tekshiruvlar tugagandan keyin bajarilgan A/B toʻplamidir.
Omissionning oxirgi qayta bajarishi `omission-run.txt`, dastlabki umumiy stdout esa exploratory/run.txtda.

## Server bahosi va mijoz kuzatuvi

`internal/metrics` GB-10.01ʼdagi handler va undan keyingi request/error sanagich yangilanishlari vaqtini oʻlchaydi; route lookup va clientga yetkazish kirmaydi. `GoodBuckets`ning eng katta chekli chegarasi 1 s.
Birinchi open-stall runida status=204 server bucketlari boʻyicha **histogram_quantile(0.99, …) qoidasidagi
baho 1000.000 ms**, mijozning ayni runidagi exact p99 esa 1728.973 ms.
`_load/lab.py:p99_server` rasmiy classic-histogram interpolatsiyasini **toʻliq run cumulative bucketlariga**
qoʻllaydi; bu Prometheus serverida bajarilgan rolling `rate(...[1m])` soʻrovi emas. Oxirgi `+Inf` bucketda
quantile tushsa, Prometheus qoidasi eng oxirgi chekli boundni qaytaradi. Xom buckets JSON/expositionda bor.
Mijozning jadval/transport/tana oʻqish chegarasi bilan serverning handler chegarasi farq qiladi;
bucketlar ichidagi haqiqiy qiymatlar yoʻqoladi. Farqni sof tarmoq yoki faqat interpolatsiya xatosi deb atamang.

503 tajribasi: 606 rad, 2594 muvaffaqiyatli javob, transport xatosi nol.
All p99 10.354 ms, success-only p99 10.728 ms. Radlar tez qaytdi;
ularni success deb hisoblash xizmat yaxshilandi degan yolgʻon xulosaga olib keladi. Admission resursni himoya qildi,
ammo yoʻqotilgan foydali ishni oʻzi tiklamadi. Timeout/503ni histogramdan olib tashlashga yoʻl qoʻymang.

`./yuk.sh tekshir`ning haqiqiy xatosi va tuzatish yoʻli:

```
XATO: p99 kichik, lekin max bir soniyadan katta
Tuzatish: open jadvali va barcha namunalarni solishtiring
```

## Vazifa va toʻliq snapshot testi

[TASK.md](TASK.md): `internal/loadtest/baseline_task.go`dagi `BaselineError`ni yozing.
`go test ./...` starterda aniq Uzbek xabar bilan **FAIL**, solutionda **PASS** boʻladi.
Barcha eski API/store testlari ham borligi sabab Docker Postgres kerak (load measurementning oʻziga kerak emas).
`DATABASE_URL` yoʻq boʻlsa pgtest shu labning 15783 portini oladi; baza yoʻq boʻlsa ishga tushirish buyrugʻi bilan yiqiladi, skip yoʻq.
Compose loyiha nomi **gb1003**, volume **gb1003_pgdata**, tashqi port **127.0.0.1:15783**.
Boshqa darslarning konteynerlari va maʼlumotiga tegmang; faqat shu papkadan quyidagilarni bajaring:

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db
gofmt -l .
go vet ./...
go test ./...
(cd solution && go test ./...)
docker compose down -v
```

Javobni yangi nusxaga koʻchirish testi: `solution/cmd` va `solution/internal`ni starter nusxasi ustiga qoʻying;
soʻng oʻsha nusxada `go test ./...` toʻliq oʻtadi. `solution/` oʻz go.mod/go.sum bilan mustaqil.
Eski trace tajribasi `lab.sh` / `_video/lab.py`, yangi yuk tajribasi `yuk.sh` / `_load/lab.py`;
port/defaultlar shu snapshotning Compose loyihasiga moslashtirilgan. `bench.sh` eski trace microbenchmarki.

Oldingidan farqni ko'rish (chiqish uzun, faqat local ko'rish uchun):

```sh
diff -ru ../gb-10-02-izlash/solution .
```

## Manbalar

- [Gil Tene · How NOT to Measure Latency](https://www.youtube.com/watch?v=0b3sR32m0nU): coordinated omission, workload model, percentillar.
- [HdrHistogram docs](https://github.com/HdrHistogram/HdrHistogram), [aniqlik](https://hdrhistogram.github.io/HdrHistogram/): histogram saqlash va correctionning chegarasi.
- [Prometheus histogram_quantile](https://prometheus.io/docs/prometheus/latest/querying/functions/#histogram_quantile): classic interpolation, +Inf holati.
- [Go time](https://pkg.go.dev/time): Now, Time.Add/Before/Sub, Duration.Nanoseconds, Until, Sleep, NewTimer/Stop, Second/Millisecond; NewTicker tick tashlashi mumkin.
- [Go http](https://pkg.go.dev/net/http): Client.Get/Timeout/CheckRedirect, ErrUseLastResponse, Transport/CloseIdleConnections,
  Response.StatusCode/Body, NewServeMux/Handle/HandleFunc, Handler/HandlerFunc/ServeHTTP, Server.Serve/Shutdown va timeoutlar,
  Request.Context, ResponseWriter.WriteHeader, Error, StatusNoContent/StatusServiceUnavailable/ErrServerClosed.
- [Go io](https://pkg.go.dev/io): Copy, Discard, ReadCloser.Close; [slices](https://pkg.go.dev/slices#Sort): Sort.
- [Go sync](https://pkg.go.dev/sync): Mutex.Lock/Unlock, WaitGroup.Add/Done/Wait.
- [Go net](https://pkg.go.dev/net): Listen, Listener.Addr, Addr.String, ParseIP, IP.IsLoopback;
  [net/url](https://pkg.go.dev/net/url): Parse, URL.Scheme/Hostname.
- [Go flag](https://pkg.go.dev/flag): String, Bool, Int, Duration, Parse;
  [fmt](https://pkg.go.dev/fmt): Println, Printf, Fprintln, Errorf;
  [os](https://pkg.go.dev/os): Stdin/Stderr, Exit, WriteFile.
- [Go json](https://pkg.go.dev/encoding/json): MarshalIndent, NewEncoder/Encode;
  [context](https://pkg.go.dev/context): Background, WithTimeout, Done, CancelFunc;
  [bufio](https://pkg.go.dev/bufio): NewScanner/Scan.
- [Go testing](https://pkg.go.dev/testing): T.Run/Errorf/Fatal/Fatalf;
  [httptest](https://pkg.go.dev/net/http/httptest): NewServer/Close/URL.
- [Prometheus Go](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus): Registry.Gather, MetricFamily.GetName,
  HistogramVec.Reset; MetricFamily/Metric is [client_model/go](https://pkg.go.dev/github.com/prometheus/client_model/go).
- [Go spec](https://go.dev/ref/spec): conversions, integer division, range, goroutines, defer, composite literals;
  [Go 1.27 release notes](https://go.dev/doc/go1.27), haqiqiy `go version` yuqorida.

Snapshot davomiyligi: oldingi `cmd/yuk` (GB-9.08 generatori) oʻz holida saqlandi; yangi generator `cmd/yuktest`da. `yuk.sh` yangisini build qiladi.
