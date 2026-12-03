# GB-9.08 · Backpressure: sigʻim tugaganda halol rad etish

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: kanaldagi “Golang backend #73”
([Go backend playlist](https://www.youtube.com/playlist?list=PLcBeQEOwNSOg)) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab).
Oldingi: [GB-9.07 Cache-aside](../gb-9-07-kesh). Kod asosi: [GB-9.06 solution](../gb-9-06-cursor/solution).
Nashr tartibida keyingi: DSA-A.05, rekursiya va chaqiruvlar steki; soʻng GB-10.01, Prometheus metrikalari (playlistda).

> **Go versiyasi.** Modul 2 dan boshlab darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`).
> Eskiroq Go kerakli toolchain'ni avtomatik yuklaydi; `GOTOOLCHAIN=local` boʻlsa [Go'ni yangilang](https://go.dev/dl/).
> Bu papkaning buyruqlari `CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4` bilan tekshirildi; gcc kerak emas.

Sekin dependency cheksiz qabul qilinsa, handler goroutine'lari va payload xotirada kutadi. Sigʻimga yetganda yangi
ishni boshlamasdan `503 Service Unavailable` va `Retry-After: 1` qaytaramiz. Bu **load shedding** — ortiqcha ishni
erta rad etish. **Semaphore** (`make(chan struct{}, limit)`) parallel ishlarni sanaydi; `select` va `default`
boʻsh joyni kutmasdan olishga urinadi. Bitta yakunlangan ish bitta joyni qaytaradi (`defer`).

## Nima oʻzgardi

Bu toʻliq bozor snapshot'i: foydalanuvchi, session, buyurtma, Postgres, jobs, retry, idempotency, outbox, webhook,
cursor saqlangan. Kod yozishni boshlaganimizda GB-9.07 hali commit qilinmagandi; shu sababli asos GB-9.06'ning
commit qilingan yechimi. Cache kodi ushbu snapshot'da yoʻq. Farqni koʻrish:

```sh
diff -ru ../gb-9-06-cursor/solution .
```

Yangi `GET /notification-preview` hech kimga xabar yubormaydi, buyurtma yozmaydi: faqat bildirishnoma matnini tayyorlash
vaqtini simulyatsiya qiladi. Public route shaxsiy maʼlumot olmagan read-only laboratoriya. `cmd/api/handlers.go` dagi
handler bilan bazasiz `cmd/bosimlab` ayni `internal/admission` + `internal/notice` kodini ishlatadi. Starter API esa `protectPreview` vazifasi bitmaguncha admission qoʻymaydi;
yechimdagi API uni ulaydi va avvalgi problem-JSON formatini saqlaydi.

- `Gate` bir marta yaratiladi: hamma soʻrovlar umumiy sakkizta joy uchun kurashadi. Har soʻrovga yangi Gate ochmang.
- Admission payload ajratish va dependency kutishidan **oldin**. Joy yoʻq → next chaqirilmaydi.
- Qabul qilingan soʻrovning `context.WithTimeout(r.Context(), 250*time.Millisecond)` muddati dependency'dagi barcha kutishni qamraydi.
- `Client.Preview` `ctx.Done()`'ni sigʻim kutishda ham, taymer kutishda ham kuzatadi. Context goroutine'ni majburan oʻldirmaydi.
- Har soʻrov 128 KiB payload'ni xotirada tutadi (`runtime.KeepAlive`); dependency 8 ishni parallel bajaradi, taymer kechikishi 80 ms.
  Hajm ataylab oʻlchov uchun tanlangan, haqiqiy notification xizmatining xotirasi deb daʼvo qilinmaydi.
- `204` — preview tugadi, body yoʻq. `503` — vaqtinchalik umumiy sigʻim/muddat muammosi. `429` — bizning kontraktda mijoz tezlik kvotasi
  oshganda mos (GB-6.07); RFC mijozni aniqlash/sanash usulini belgilamaydi. `Retry-After` — ixtiyoriy kutish tavsiyasi; GB-9.02 backoff+jitter va retry budget ham zarur.

## Buyruqlar va haqiqiy chiqishlar

Oʻlchov 2026-12-03, `go1.27.4 linux/amd64`, `CGO_ENABLED=0`. Hech qanday pulli yoki tashqi xizmat ishlatilmagan.
Oʻlchash skripti Go binary'larini vaqtinchalik papkaga quradi. Server faqat dinamik `127.0.0.1` portiga ulanadi;
jarayonlar har bosqichda yangilanadi, oxirida yopiladi, binary'lar oʻchiriladi. Oʻlchashga Docker kerak emas.

```sh
./_video/olchash.sh cheksiz
./_video/olchash.sh chegara
./_video/olchash.sh kutish
```

Har buyruqning toʻliq chiqishi `_video/cheksiz.txt`, `chegara.txt`, `kutish.txt`; aniq kasrli qiymatlar yonidagi JSON'da.
Video eng yuqori bosqichning ikki qatorini koʻrsatadi; boshqa bosqichlar yozma jadvalda va JSON'da. Ikkita chart uchala bosqichni solishtiradi. Har bosqich 3 soniya: 80, 240, 480 soʻrov/soniya, oldingi javobni kutmay
(open-loop). Boshlangan barcha soʻrovlar tugashini kutamiz. p99 = rejalangan boshlanishdan javob sarlavhalari kelguncha oʻlchangan (body keyin oʻqiladi), faqat muvaffaqiyatli 204 javoblarning saralangan vaqtida
`ceil(n*0.99)-1` indeks. 503 javoblar va xatolar alohida. Bu yugurishlarda deadline javobi yoʻq; umuman 503 sigʻim radini, deadline yoki bekor qilish xatosini bildirishi mumkin. `rad` faqat `Retry-After: 1` bilan kelgan 503 ni sanaydi.
`xato` transport yoki kutilmagan status/sarlavhani (starterdagi sarlavhasiz 503 ham) sanaydi, bu yerda hammasi **nol**.
Har 10 ms namunalar maksimumi: serverdagi `runtime.NumGoroutine()`, Linux `/proc/self/status` `VmRSS` (KiB → MiB).
VmRSS taxminiy; Gate faqat qimmat ishlarni cheklaydi, jami goroutine sonini emas.
Generator alohida jarayon, uning xotirasi hisobga kirmaydi. Eng katta launch kechikishi haqiqiy goroutine ichida olinib JSON'da yoziladi; p99 rejalangan vaqtdan boshlanib generator kechikishini ham qamraydi.
Natijalar ushbu mashina va qisqa yuk oraligʻiga tegishli, universal sigʻim kafolati emas.

| usul | soʻrov/s | 204 | 503 | 204 p99 ms | goroutine choʻqqi | RSS MiB |
|---|---:|---:|---:|---:|---:|---:|
| cheksiz | 80 | 240 | 0 | 91 | 19 | 13 |
| cheksiz | 240 | 720 | 0 | 4280 | 859 | 83 |
| cheksiz | 480 | 1440 | 0 | 11469 | 2291 | 196 |
| chegara | 80 | 240 | 0 | 82 | 17 | 12 |
| chegara | 240 | 288 | 432 | 83 | 22 | 13 |
| chegara | 480 | 296 | 1144 | 82 | 22 | 13 |
| kutish | 80 | 240 | 0 | 82 | 17 | 12 |
| kutish | 240 | 720 | 0 | 4289 | 861 | 28 |
| kutish | 480 | 1440 | 0 | 11471 | 2292 | 52 |

`cheksiz` — amalda admission rad etmaydi (100000 joy, 12 s xavfsizlik muddati), payload ajratilgach dependency navbatida kutadi.
`chegara` — 8 joy va non-blocking qabul, 250 ms muddat. `kutish` — ataylab notoʻgʻri: channel'ga oddiy yuborish
handler'ni kutdiradi, deadline keyin boshlanadi. Payload joy olgandan keyin ajratilsa ham p99 muammosi qoladi.
Tajriba OOM chaqirmaydi; davomli ortiqcha yukda resurs chegarasiga yetish xavfini koʻrsatadi, jarayon yiqildi demaydi.

Faqat oxirgi bosqichning toʻrt qatorini qayta oʻqish (yangi yuk emas):

```sh
./_video/natija.sh chegara
```

```text
qabul=296 rad=1144
p99=82ms
goroutine=22
RSS=13MiB
```

## Vazifa va tekshirish

[TASK.md](TASK.md): `protectPreview`ni shared Gate bilan oʻrang, parametrli limit/deadline qoʻying; deadline xatosiga ham `Retry-After: 1` qoʻshing. Starter shu vazifalarning testlarida yiqiladi;
yechim oʻz moduli bilan ishlaydi. Toʻliq eski bozor testlari haqiqiy Postgres talab qiladi, yoʻq boʻlsa aniq Uzbek
xabar bilan yiqiladi; skip yoʻq. Compose loyihasi `gb908`, db porti `127.0.0.1:5598`, tiklash porti 5698,
API host porti 8820. Boshqa laboratoriya resurslariga tegmang.

```sh
docker compose up -d --wait db
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 gofmt -l .
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go vet ./...
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go test ./...
(cd solution && CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go test ./...)
```

Format va vet jim; starter chiqishining muhim qismi (`_video/starter.txt` da toʻliq):

```text
--- FAIL: TestDeadlineRetryAfter (0.01s)
    tekshiruv_test.go:21: deadline javobida Retry-After: 1 boʻlishi kerak, hozir ""
FAIL
starter exit 1
```

Yechim va yechimni starter ustiga qoʻyish barcha paketlarda oʻtadi (`_video/solution.txt`, `_video/overlay.txt`).
`solution/internal/notice/tekshiruv_test.go` starter bilan bir xil. Admission testlari navbat toʻlganda next
chaqirilmasligi, joyning qaytishi, deadline va ota context bekor boʻlishini tekshiradi. Izohlangan markerlar:
`TestDeadlineRetryAfter` sarlavha qoidasini; `TestClientCancellationAndReuse` bekor qilishni tekshiradi. `TestWaitingAndActiveCancellation` band dependency navbatida bekor qilishni, olingan joyning qaytishini va keyingi muvaffaqiyatni tekshiradi.
`cmd/api/preview_task_test.go` esa saturation, context deadline, problem JSON va request_id saqlanishini tekshiradi; barcha sarlavhalar `rec.Result().Header` orqali wire snapshotdan oʻqiladi. Ataylab Error'dan keyin qoʻyilgan sarlavha varianti testda yiqildi (`_video/late-header.txt`).

Barcha tekshiruvlardan keyin faqat oʻz laboratoriyangizni tozalang (maʼlumoti bilan):

```sh
docker compose down -v
```

## Chegaralar va ishdagi qaror

Bu Gate bitta process ichidagi qimmat ishlarni chegaralaydi. U HTTP/TCP ulanishlari soniga global chegara bermaydi;
reverse proxy va server timeout'lari alohida himoya. Har dependency alohida limit oladi. Nusxalar koʻpaysa umumiy
parallel ishlar yigʻiladi; qiymatni dependency sigʻimiga qarab qayta hisoblang. Alohida worker navbati qoʻshsangiz,
navbat sigʻimini ham cheklang, context'ni navbatga kirishdan oldin yasang, bekor boʻlgan ishni bajarmang.
Read-only preview'ni qayta urinish mumkin; yon taʼsirli amallarda GB-9.03 idempotency qoidalari kerak.

## Manbalar

- [Go spec: channels](https://go.dev/ref/spec#Channel_types), [select](https://go.dev/ref/spec#Select_statements)
- [net/http: Handler, HandlerFunc, Request.Context/WithContext, Error, ResponseWriter](https://pkg.go.dev/net/http)
- [context.WithTimeout, Context.Done/Err](https://pkg.go.dev/context)
- [time.NewTimer, Timer.Stop/C](https://pkg.go.dev/time)
- [runtime.NumGoroutine, KeepAlive](https://pkg.go.dev/runtime)
- [httptest](https://pkg.go.dev/net/http/httptest), [testing](https://pkg.go.dev/testing)
- [RFC 9110 §15.6.4: 503](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.4),
  [§10.2.3: Retry-After](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3),
  [RFC 6585 §4: 429](https://www.rfc-editor.org/rfc/rfc6585.html#section-4)
- [Linux proc_pid_status: VmRSS](https://man7.org/linux/man-pages/man5/proc_pid_status.5.html)
- [GB-9.02 retry](../gb-9-02-retry), [GB-7.04 bounded workers](../gb-7-04-worker-errgroup)
