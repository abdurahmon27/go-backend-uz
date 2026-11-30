# GB-9.02 · Retry: backoff, jitter va retry budget

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #67"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

9-modulning ("ishonchli backend") ikkinchi darsi. GB-9.01'da chek Postgres'dagi jobs navbatiga tushdi va worker uni
oladi. Endi chek haqiqatan tashqi servisga ketadi: **SMS provayderi** (bu kursda soxta, lekin soʻrov haqiqiy HTTP).
Tashqi servis vaqti-vaqti bilan band yoki yiqilgan boʻladi, demak qayta urinish (retry) kerak, va notoʻgʻri retry
servisga qoʻshimcha yuk beradi. Bu darsda:

1. **qaysi xatoni qayta urinish mumkin**: `retry.Retryable` — HTTP 408, 429, 500, 502, 503, 504 (`transient` map'i),
   `net.Error` `Timeout()`, `syscall.ECONNREFUSED`; 400, 422, qolgan 4xx, 501, 505 — yoʻq. `go run ./cmd/xatolar` beshta haqiqiy xatoni yasaydi;
   Bu provayder uchun qoida; 500 doimiy bug ham boʻlishi mumkin.
   timeout'dan keyin soʻrov bajarilgan boʻlishi mumkin → takror (GB-9.03, idempotency key);
2. **qancha kutish**: `retry.Window` (exponential backoff: `base`, keyin ikki barobar, `limit`gacha) va `retry.Backoff`
   (full jitter: `rand.N(Window(…))`, oyna 0 boʻlsa 0); `Policy.Do` — oʻqilgan Retry-After va backoff kattasini oladi
   (soniyadagi sarlavha 24 soatgacha kesiladi); kutish muddatdan oshsa qaytadi. `fn` ctx'ga amal qilishi kerak;
   ctx allaqachon tugagan boʻlsa ham `Do` avval `fn`ni chaqiradi;
3. **retry storm oʻlchovi** (`cmd/bosim`): 200 mijoz bir lahzada, provayder bir vaqtda 10 ta soʻrovni bajaradi
   (ortigʻiga darhol 503). Jitter'siz: 900 soʻrov, besh toʻlqin, 50 SMS. Full jitter: 520 soʻrov, 200 SMS (shu oʻlchovda, kafolat emas);
4. **qachon toʻxtash**: `retry.Budget` (retry budget: har retry 1 token, har muvaffaqiyat +0.1): yiqilgan provayderga
   1000 oʻrniga 210 soʻrov; band (yiqilmagan) provayderda esa budget yetkazishni ham kamaytiradi (200 → 18): bu uning
   narxi. `cmd/bosim`da navbat yoʻq; worker'da vaqtinchalik xato va qolgan urinish boʻlsa, job navbatga qaytadi;
5. worker'da: SMS uchun ctx muddati lease'ning yarmi; natijani yangi context bilan yozish ham lease'ga sigʻishi kerak.
   Keyin `jobs.Fail(ctx, pool, j, err)` — **vazifa**: `Fail` sababga qarasin.

Oldingi darslar: [`gb-9-01-job-navbati`](../gb-9-01-job-navbati) (bu papka uning `solution/`idan boshlanadi: jobs,
`Claim`/`Done`/`Fail`, lease) · [`gb-6-07-cookie-csrf-cors`](../gb-6-07-cookie-csrf-cors) (token bucket, 429 + `Retry-After`) ·
[`gb-7-03-select-context`](../gb-7-03-select-context) (`select`, `ctx.Done()`, `time.After`) · [`gb-2-08-xatolar`](../gb-2-08-xatolar) (`errors.Is`, `errors.AsType`) ·
keyingi dars: `gb-9-03` (idempotency key: bitta buyurtma ikki marta yaratilmasin).

Farqlarni koʻrish: `diff -ru ../gb-9-01-job-navbati/solution .` — yangi `internal/retry/` (`Retryable`, `StatusError`,
`Window`, `Backoff`, `RetryAfter`, `ParseRetryAfter`, `Policy{…, Wait}.Do`, `Budget`, `ErrBudget` + testlar), `internal/sms/`
(HTTP mijoz `Client.Send`), `internal/smsfake/` (soxta provayder: sigʻim, `SetDown`, har 100 ms hisob), `cmd/xatolar/`,
`cmd/bosim/`, `cmd/sms/` (soxta provayder alohida jarayon); `cmd/worker`: `-sms` bayrogʻi (boʻsh — GB-9.01'dagi
simulyatsiya), `handle(ctx, j)`, `smsPolicy()`, `Fail`ga sabab; `internal/jobs`: `Fail(ctx, pool, j, cause)`,
`RetryBase`/`RetryMax`; testlar: `TestFailBackoff` (vazifa), `TestSendReceiptSMS`; laboratoriya Postgres'i
`127.0.0.1:5592` (compose loyihasi `gb902`). Yangi modul yoʻq: `go.mod`/`go.sum` oʻzgarmadi.

## Laboratoriya

```bash
docker compose up -d --wait db           # faqat vazifa testlari uchun (internal/jobs, cmd/api, internal/store)
go test ./internal/retry ./cmd/worker    # Postgres'siz
go run ./cmd/xatolar
go run ./cmd/bosim -h                     # bayroqlar
```

Worker'ni soxta provayder bilan ishlatish (ixtiyoriy):

```bash
cp .env.example .env && set -a; . ./.env; set +a          # PAROL → bozor-lab; DATABASE_URL (GB-8.01)
export GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations && goose up
go run ./cmd/sms -port 8793 &                               # -yiqilgan: hammasiga 503
go build ./cmd/worker && ./worker -nom A -sms http://127.0.0.1:8793
```

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi [`_video/chiqishlar.sh`](_video/chiqishlar.sh) bilan shu kompyuterda: go1.27.4 linux/amd64, `CGO_ENABLED=0`.
Toʻliq chiqish: [`_video/chiqishlar.txt`](_video/chiqishlar.txt); grafiklar `_video/gist-*.txt` (`-gist`: «ms son»).

**1. Qaysi xato vaqtinchalik.**

```console
$ go run ./cmd/xatolar
true   Post "http://127.0.0.1:33715/sms": dial tcp 127.0.0.1:33715: connect: connection refused
true   Post "http://127.0.0.1:40551/sms": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
true   HTTP 503 Service Unavailable
true   HTTP 429 Too Many Requests (Retry-After: 2s)
false  HTTP 422 Unprocessable Entity
```

Port har safar boshqa (tasodifiy boʻsh port). Birinchisi: portni hech kim tinglamaydi (`ECONNREFUSED`): soʻrov serverga
shu ulanish urinishida yetmagan. Ikkinchisi: `http.Client{Timeout: 200ms}` tugadi (`*url.Error`, `net.Error`,
`Timeout() == true`): soʻrov **bajarilgan boʻlishi mumkin** — qayta yuborish ikkinchi SMS. RFC 9110 §9.2.2: mijoz
idempotent boʻlmagan soʻrovni avtomatik qayta yubormasligi kerak, agar takror zararsizligini bilish yoʻli boʻlmasa
(GB-9.03).

**2. Retry storm.** `cmd/bosim`: bitta jarayonda `httptest.NewServer(smsfake.New(10, 50ms))` va 200 goroutine-mijoz;
hammasi bir lahzada boshlaydi; `Policy{MaxAttempts: 5, Base: 500ms, Max: 4s}`, har mijozda 10 s muddat.

```console
$ go run ./cmd/bosim -jitter=false -budget=false
soʻrovlar: 900 · yetkazildi: 50 · voz kechdi: 150 · oxirgisi: 7.6 s
100 ms ichida: boshida 200, keyin eng koʻp 190
$ go run ./cmd/bosim -budget=false
soʻrovlar: 520 · yetkazildi: 200 · voz kechdi: 0 · oxirgisi: 2.7 s
100 ms ichida: boshida 231, keyin eng koʻp 53
```

Jitter'siz soʻrovlar 0, 0.5, 1.5, 3.5, 7.5 soniyada toʻlqin boʻlib keladi: 200, 190, 180, 170, 160; har toʻlqinda
sigʻim (10) qadar oʻtadi; beshinchi urinish 7.5 s da boshlanadi va 150 mijoz voz kechadi. Full jitter'da 100 ms'dagi eng
koʻp soʻrov (boshidan keyin) 53 — nominal tezlikdan (20 / 100 ms) baribir koʻp: bu qatʼiy bucket limiti emas.
Koʻpi 503 oladi, lekin keyingi urinish boshqa vaqtga tushadi; shu yugurishda hammasi yetkazildi. Boshlangʻich choʻqqi qoladi. Takroriy yugurishlar (shu kompyuter): jitter'siz har safar
aynan 900/50; full jitter 18 yugurishda 512–533 soʻrov, 199–200 SMS, boshdan keyingi choʻqqi 45–60, oxirgisi 2.2–4.7 s.

Soxta provayder band paytda darhol 503 qaytaradi, navbatga qoʻymaydi. Rad etish ham HTTP, protsessor va ulanish oladi;
faqat 50 ms ish bajarilmaydi.

**3. Retry budget.**

```console
$ go run ./cmd/bosim -yiqilgan -budget=false
soʻrovlar: 1000 · yetkazildi: 0 · voz kechdi: 200 · oxirgisi: 6.6 s
100 ms ichida: boshida 243, keyin eng koʻp 69
$ go run ./cmd/bosim -yiqilgan
soʻrovlar: 210 · yetkazildi: 0 · voz kechdi: 200 · oxirgisi: 0.5 s
100 ms ichida: boshida 202, keyin eng koʻp 5
$ go run ./cmd/bosim
soʻrovlar: 210 · yetkazildi: 18 · voz kechdi: 182 · oxirgisi: 0.5 s
100 ms ichida: boshida 202, keyin eng koʻp 3
```

Budget `NewBudget(10, 0.1)`: boshida 10 token, har muvaffaqiyat +0.1 (chelakda koʻpi bilan 10).
Berilgan retry ruxsatlari ≤ `10 + 0.1 × muvaffaqiyatlar`. Bu Google SRE'ning retry-ratio qoidasidan ilhomlangan,
uning aynan oʻzi emas. Provayder band boʻlganda ham budget voz kechtiradi (200 → 18 yetkazildi): bu budget'ning narxi — servis
himoyalanadi, yetkazish kamayadi. `cmd/bosim` navbatga yozmaydi; worker'da vaqtinchalik xato va qolgan urinish
boʻlsa, job qaytadi (vazifa). Budget hajmi (10) va ratio (0.1)
trafikka qarab tanlanadi: 200 ta bir lahzalik soʻrovga 10 token kichik.

**Timeout va takror.** Worker timeout'dan keyin ham `POST /sms`ni qayta yuboradi (ichida `Do`, keyin navbat). RFC 9110
§9.2.2 boʻyicha idempotent boʻlmagan soʻrovni avtomatik qayta yuborish takror effekt berishi mumkin: bu GB-9.01'dagi
at-least-once modelining bir qismi, va uni GB-9.03 (idempotency key: provayder takroriy kalitni bir marta bajaradi) hal
qiladi.

**4. Qatlamlar.** Worker'da `Do` 3 urinish, job esa `MaxAttempts = 5` marta olinadi: yiqilgan provayderga bitta chek
uchun budget'siz eng koʻpi 15 soʻrov (Google SRE: «a number of attempts as large as the product of the number of
attempts at each layer»). Shuning uchun ichki qatlam qisqa (lease'ning yarmi) va budget bilan; uzoq kutish —
navbatda (`run_at`), u jarayon oʻlsa ham bazada.

## Vazifa

[TASK.md](TASK.md): `jobs.Fail` doimiy xatoni darhol «xato» qilsin, vaqtinchalikni `run_at = now() + Backoff` (full
jitter, oʻqilgan Retry-After'dan kam emas) bilan qaytarsin. Tekshirish: `docker compose up -d --wait db && go test ./internal/jobs`.
Javob: `solution/`.

## Manbalar

- Marc Brooker, «Exponential Backoff And Jitter», AWS Architecture Blog, 2015:
  https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/
- Google SRE book, 22-bob «Addressing Cascading Failures» (randomized exponential backoff, limit retries per request,
  server-wide retry budget, qatlamlar koʻpaytiriladi): https://sre.google/sre-book/addressing-cascading-failures/
- Google SRE book, 21-bob «Handling Overload» (per-request 3 urinish, per-client retry budget 10 %):
  https://sre.google/sre-book/handling-overload/
- RFC 9110 §10.2.3 Retry-After, §15.6.4 503, §9.2.2 Idempotent Methods: https://www.rfc-editor.org/rfc/rfc9110
- RFC 6585 §4 429 Too Many Requests: https://www.rfc-editor.org/rfc/rfc6585#section-4
- Go: `math/rand/v2.N` https://pkg.go.dev/math/rand/v2#N · `net.Error` https://pkg.go.dev/net#Error ·
  `errors.AsType` https://pkg.go.dev/errors#AsType · `context.Context.Deadline` https://pkg.go.dev/context#Context ·
  `net/http.Client.Do` https://pkg.go.dev/net/http#Client.Do · `httptest.NewServer`
  https://pkg.go.dev/net/http/httptest#NewServer
