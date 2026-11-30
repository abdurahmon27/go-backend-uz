# GB-9.05 · Webhook: HMAC imzo, replay oynasi va takroriy event

Kurs: **Go backend: noldan guru'gacha** · loyiha: **bozor** · video: YouTube'dagi "Golang backend #70"
(kanaldagi "Go backend" playlist'i) · yozma dars: [haywan.uz/lab](https://haywan.uz/lab)

> **Go versiyasi.** Modul 2 va undan keyingi darslar Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go
> boʻlsa, `go run`/`go test` birinchi marta kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). Bu oddiy
> hol; `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan yangilang.

9-modulning ("ishonchli backend") beshinchi darsi. Webhook — biror hodisa boʻlganda boshqa tizim sizning URL'ingizga
yuboradigan HTTP POST. Bu darsda ikki yoʻnalish:

**Kiruvchi** — toʻlov provayderi (laboratoriyada soxtasi, `cmd/tolov`; soʻrov haqiqiy HTTP) bozor'ga
`POST /webhooks/payments` bilan «buyurtma toʻlandi» deydi. Manzil ochiq, session yoʻq: imzo yuboruvchi umumiy secret
bilan imzolaganini tasdiqlaydi; qabul qiluvchi ham imzolay oladi.

1. **HMAC-SHA256 imzo** (`internal/webhook`, format — [Standard Webhooks](https://www.standardwebhooks.com/)): uch
   sarlavha `webhook-id`, `webhook-timestamp`, `webhook-signature: v1,<base64>`; imzolanadigan matn —
   `id.timestamp.body`, body — **xom baytlar** (`io.ReadAll`, JSON keyin). Solishtirish — `hmac.Equal`.
2. **Oʻzgartirilgan soʻrov** — hatto bitta boʻshliq koʻchsa (JSON maʼnosi oʻsha) — `400`, imzo mos emas: imzo
   maʼnoga emas, baytlarga qoʻyilgan; demak ushlangan imzoni boshqa buyurtma yoki summaga koʻchirib ham boʻlmaydi.
3. **Eng koʻp uchraydigan xato** — body'ni JSON sifatida oʻqib, qayta kodlab tekshirish (`cmd/qaytakod`): kalitlar
   alifbo tartibida, boʻshliqlar yoʻq — baytlar boshqa, imzo mos emas.
4. **Replay** — ushlangan, oʻzgarmagan soʻrovni qayta yuborish: darhol — `200` (takror: `webhook-id` allaqachon
   `processed_webhooks`da, ish ikkinchi marta yozilmaydi); 6 daqiqadan keyin — `400` (vaqt oynasi ±5 daqiqa; timestamp
   imzo ichida, uni secret'siz yangilab boʻlmaydi). Vaqt tekshiruvi takror tekshiruvidan **oldin**.
5. **Tez 2xx, ish navbatda** — handler faqat tekshiradi va `processed_webhooks` + `jobs` («tolov» job'i) ga **bitta
   transaction'da** yozadi (`store.AcceptWebhook`; GB-9.04'dagi `processed_events` gʻoyasi, GB-9.01'dagi jobs) va
   `202 Accepted` qaytaradi. Buyurtmani worker belgilaydi (`store.MarkPaid`: summa jamiga teng boʻlsa, `tolandi`).

**Chiquvchi** — bozor yetkazish servisiga event yuboradi (GB-9.04'dagi relay): bu ham webhook.

6. `events.Publisher` har urinishni **oʻsha formatda imzolaydi** (`webhook-id: evt_<outbox id>` oʻzgarmaydi,
   `webhook-timestamp` — shu urinish vaqti); **har endpoint'ning oʻz secret'i** (`YETKAZISH_WEBHOOK_SECRET`);
   `cmd/yetkazish` oʻsha `webhook.Verify` bilan tekshiradi (imzosiz soxta event — `400`).
7. **Backoff** — yetkazish oʻchiq boʻlsa, relay darhol qayta urinmaydi: GB-9.02'dagi `retry.Backoff` (full jitter,
   oyna 0.5 s'dan ikki barobardan, 1 daqiqagacha; `Retry-After` hisobga olinadi).
8. **Secret rotatsiyasi** — relay ikki secret bilan imzolaydi (sarlavhada ikki `v1,…`), qabul qiluvchi yangisiga
   oʻtadi, keyin eskisi oʻchiriladi. Qabul qiluvchi tomonda ham `TOLOV_WEBHOOK_SECRET`ga ikkita qoʻyish mumkin.
   Eski kalit qabul qilinar ekan, sizgan eski kalit ham ishlaydi: oʻtish davrini qisqa tuting.

Oldingi darslar: [`gb-9-04-outbox`](../gb-9-04-outbox) (bu papka uning `solution/`idan boshlanadi; outbox, relay,
`processed_events`) · [`gb-9-03-idempotency`](../gb-9-03-idempotency) (`internal/idem` va `00009_idempotency_keys`
shu yerdan olindi — snapshot toʻliq) · [`gb-9-02-retry`](../gb-9-02-retry) (backoff, full jitter) ·
[`gb-9-01-job-navbati`](../gb-9-01-job-navbati) (jobs, worker) · [`gb-6-05-session-jwt`](../gb-6-05-session-jwt) (HMAC) ·
keyingi dars: `gb-9-06` (cursor pagination).

Farqlarni koʻrish: `diff -ru ../gb-9-04-outbox/solution .` — GB-9.03'dan: `internal/idem/`, `migrations/00009_idempotency_keys.sql`,
`createOrder`da `Idempotency-Key` (`cmd/api/idempotency_test.go`), `PlaceOrder(ctx, userID, claim, note, items)`,
worker eski kalitlarni tozalaydi (GB-9.03'ning faqat videoda ishlatilgan `cmd/mijoz` va `qulf.sql`i olinmadi).
GB-9.05'dan: `migrations/00011_webhooks.sql` (`processed_webhooks`), `internal/webhook/` (`mac`, `Sign`, `SetHeaders`,
`Verify`, `ParseSecrets` + testlar; vazifa: `stripe.go`), `internal/store/webhooks.go` (`AcceptWebhook`, `MarkPaid`,
`CleanupWebhooks`), `jobs.Payment`, `cmd/api/webhooks.go` (+ test), `TOLOV_WEBHOOK_SECRET` (`config.go`; log'da faqat
soni), worker'da «tolov» job'i va eski webhook ID'larini tozalash (7 kun), `events.Publisher.Secrets` (+ test),
`cmd/relay` (secret, backoff), `cmd/yetkazish` (imzo tekshiruvi + test), `cmd/dualwrite` (imzolaydi), `cmd/tolov`,
`cmd/qaytakod`, `.env.example` (laboratoriya secret'lari), `compose.yaml` (gb905, portlar), `seed.sql`, `cmd/tekshir`.
Laboratoriya Postgres'i `127.0.0.1:5595`, API `go run ./cmd/api` → `:8796`, yetkazish `127.0.0.1:8797`.

**Secret'lar haqida.** `.env.example`dagi secret'lar **faqat laboratoriya uchun**: base64 ichida `LAB-ONLY-fake-…`
matni turibdi. Haqiqiy secret — tasodifiy 24–64 bayt (`head -c 32 /dev/urandom | base64`, oldiga `whsec_`), uni
provayder panelidan olasiz yoki oʻzingiz yaratasiz va faqat muhitda saqlaysiz (GB-8.01): kodda, gitda, log'da, flag'da —
yoʻq. API config log'ida faqat soni chiqadi: `"tolov_secrets":1`.

## Laboratoriya

```bash
sed 's/PAROL/bozor-lab/g' .env.example > .env          # parol va secret'lar — laboratoriya
set -a; . ./.env; set +a
docker compose up -d --wait db
go run ./_video/tayyorla                              # migratsiyalar + seed.sql (goose kutubxonasi orqali)
go run ./cmd/api                                      # 1-terminal: :8796
go run ./cmd/tolov -buyurtma 42 -summa 6000000 -id tolov_1 -saqla ushlangan.http   # 2-terminal
go run ./cmd/tolov -qayta ushlangan.http              # takror → 200; 6 daqiqadan keyin → 400
go run ./cmd/qaytakod ushlangan.http                  # xato yoʻl: JSON → map → JSON
go run ./cmd/worker                                   # «tolov» job'i → buyurtma 42 tolandi
go run ./cmd/yetkazish                                # chiquvchi: 127.0.0.1:8797, imzoni tekshiradi
go run ./cmd/dualwrite -yol outbox && go run ./cmd/relay
```

Hammasini bitta skript bilan: `bash _video/chiqishlar.sh > _video/chiqishlar.txt` (~7 daqiqa: ushlangan soʻrov
oynadan chiqishini haqiqatan kutadi; baza qaytadan tayyorlanadi). Tozalash: `docker compose down -v` (faqat shu papkaning
`gb905` konteynerlari va volume'lari) va `rm -f ushlangan.http soxta.http`.

## Videodagi buyruqlar (haqiqiy chiqishlar)

Hammasi [`_video/chiqishlar.sh`](_video/chiqishlar.sh) bilan shu kompyuterda: go1.27.4 linux/amd64, `CGO_ENABLED=0`,
postgres:18-alpine. Toʻliq chiqish: [`_video/chiqishlar.txt`](_video/chiqishlar.txt); API, worker, relay va yetkazish
jarayonlariniki — `_video/*.txt`. Videoda slog qatorlarining `time` va `level` maydonlari `…` bilan qisqartirilgan.

**1. Provayder imzolangan webhook yuboradi; soʻrov faylga ham yoziladi (`-saqla`).**

```console
$ go run ./cmd/tolov -buyurtma 42 -summa 6000000 -id tolov_1 -saqla ushlangan.http
POST /webhooks/payments · webhook-id tolov_1 → 202 Accepted
$ cat ushlangan.http
POST /webhooks/payments HTTP/1.1
Host: 127.0.0.1:8796
User-Agent: Go-http-client/1.1
Content-Length: 81
Content-Type: application/json
Webhook-Id: tolov_1
Webhook-Signature: v1,TNd67/Z5v45bo2OzIFe7zDdQrcwiwMXDB9M7sA6/YQM=
Webhook-Timestamp: 1796040652

{
  "type": "payment.succeeded",
  "data": {"order_id": 42, "amount": 6000000}
}
```

Imzo `v1,` + 44 belgi: 32 baytli HMAC-SHA256'ning base64'i (`=` bilan). Summa tiyinda: 6 000 000 tiyin = 60 000 soʻm —
buyurtma 42'ning jami (`seed.sql`: oʻrik 35 000 + choy 25 000).

**2. Bitta boʻshliq koʻchdi (JSON maʼnosi va uzunligi oʻsha), sarlavhalar oʻsha.**

```console
$ sed 's/"order_id": 42,/"order_id":42 ,/' ushlangan.http > soxta.http
$ grep order_id soxta.http
  "data": {"order_id":42 , "amount": 6000000}
$ go run ./cmd/tolov -qayta soxta.http
qayta: soxta.http (1s oldin ushlangan) → 400 Bad Request · webhook imzosi mos emas
```

**3. Xato yoʻl: JSON'ni oʻqib, qayta kodlash.**

```console
$ go run ./cmd/qaytakod ushlangan.http
xom body, 81 bayt: imzo mos
json → map → json, 68 bayt: webhook: imzo mos emas
{"data":{"amount":6000000,"order_id":42},"type":"payment.succeeded"}
```

`encoding/json` map kalitlarini saralaydi va boʻshliq yozmaydi: maʼno oʻsha, baytlar boshqa. Framework yoki middleware
body'ni oʻqishi muammo emas; asl baytlarni yoʻqotish yoki almashtirish muammo — ularni saqlang.

**4. Replay: oʻsha soʻrov oʻzgarmay — darhol va 6 daqiqadan keyin.**

```console
$ go run ./cmd/tolov -qayta ushlangan.http
qayta: ushlangan.http (1s oldin ushlangan) → 200 OK
…
$ go run ./cmd/tolov -qayta ushlangan.http
qayta: ushlangan.http (6m3s oldin ushlangan) → 400 Bad Request · webhook-timestamp vaqt oynasidan tashqarida
$ docker compose exec db psql -c 'SELECT id FROM processed_webhooks'
   id
---------
 tolov_1
(1 row)
```

**5. Worker «tolov» job'ini bajaradi.**

```console
$ go run ./cmd/worker
{…,"msg":"worker ishga tushdi",…,"lease":"30s"}
{…,"msg":"job olindi",…,"job":1,"kind":"tolov","attempts":1}
{…,"msg":"toʻlov qabul qilindi",…,"job":1,"order_id":42,"webhook_id":"tolov_1"}
^C{…,"msg":"worker toʻxtadi",…}
$ docker compose exec db psql -c 'SELECT id, status FROM orders ORDER BY id'
 id | status
----+---------
 41 | yangi
 42 | tolandi
(2 rows)
```

**6. Chiquvchi: soxta event, imzolangan event, backoff, rotatsiya.**

```console
$ curl -s --json '{"id":99,"type":"order.created","order_id":41,"payload":{"note":"soxta manzil"}}' localhost:8797/events
webhook: id yoki timestamp yoʻq
$ go run ./cmd/dualwrite -yol outbox
buyurtma 43: COMMIT (event outbox'da)
$ go run ./cmd/relay
{…,"msg":"relay ishga tushdi","url":"http://127.0.0.1:8797/events","listen":true,"secrets":1}
{…,"msg":"event yuborildi","event":1,"type":"order.created","order_id":43,…}
```

Yetkazish oʻchiq paytda (buyurtma 44), keyin qayta ishga tushirildi:

```
{…,"msg":"event yuborilmadi","err":"Post …: connection refused","urinish":1,"kutish":"187ms"}
{…,"msg":"event yuborilmadi","err":"Post …: connection refused","urinish":2,"kutish":"823ms"}
{…,"msg":"event yuborilmadi","err":"Post …: connection refused","urinish":3,"kutish":"1.857s"}
{…,"msg":"event yuborilmadi","err":"Post …: connection refused","urinish":4,"kutish":"1.108s"}
{…,"msg":"event yuborilmadi","err":"Post …: connection refused","urinish":5,"kutish":"2.959s"}
{…,"msg":"event yuborilmadi","err":"Post …: connection refused","urinish":6,"kutish":"12.53s"}
{…,"msg":"event yuborildi","event":2,"type":"order.created","order_id":44,…}
```

Kutish oynasi 0.5 s, 1 s, 2 s, 4 s, 8 s… (ikki barobar), kutishning oʻzi — oynadan tasodifiy (full jitter), shuning
uchun 4-urinishdagi kutish 3-sinikidan qisqa boʻlishi mumkin.

Rotatsiya: yetkazish faqat **yangi** secret bilan (`YETKAZISH_WEBHOOK_SECRET=$YETKAZISH_SECRET_YANGI go run ./cmd/yetkazish`),
relay ikkalasi bilan:

```console
$ YETKAZISH_WEBHOOK_SECRET="$YETKAZISH_SECRET_YANGI $YETKAZISH_WEBHOOK_SECRET" go run ./cmd/relay
{…,"msg":"relay ishga tushdi","url":"http://127.0.0.1:8797/events","listen":true,"secrets":2}
{…,"msg":"event yuborildi","event":3,"type":"order.created","order_id":45,…}
```

Faqat **eski** secret bilan qolgan relay esa `HTTP 400 Bad Request` oladi va backoff bilan kutadi; yetkazish log'ida
`rad: webhook: imzo mos emas` (`_video/relay-4.txt`, `_video/yetkazish-3.txt`).

## Kod haqida eslatmalar

- **Tekshiruv tartibi** (`webhook.Verify`): sarlavhalar bormi → vaqt oynasi → imzo. Keyin handler'da JSON va takror.
  Eski soʻrov bazagacha yetmaydi; imzo tekshirilmagan soʻrov hech narsa yozmaydi. Body limiti 64 KiB
  (`maxWebhookBody`): imzo tekshirilguncha soʻrov begona.
- **Nega `hmac.Equal`.** Go ikkita `[]byte`ni `==` bilan solishtirmaydi. `hmac.Equal` =
  `subtle.ConstantTimeCompare(…) == 1` (GB-6.03): bir xil uzunlikda vaqt baytlar mazmuniga bogʻliq emas.
  MAC uchun Go hujjati shuni tavsiya qiladi; bu laboratoriyada tarmoq orqali vaqt sizishi oʻlchanmagan.
- **Vaqt oynasi ikki tomonga** (`.Abs()`): provayderning soati biroz oldinda boʻlishi mumkin. stripe-go v84.4.1
  (`webhook/client.go`, `validatePayload`: `time.Since(t) > tolerance`) faqat oʻtmish tomonini tekshiradi; bizda —
  ikkalasi. Tartib: bizda avval vaqt (arzon), keyin imzo; Stripe hujjatida avval imzo — qabul qilish uchun ikkala shart zarur; qaytadigan xato farqlanishi mumkin.
- **Takror ID'lari qancha saqlanadi.** Vaqt oynasi *hujumchining* eski soʻrovini toʻxtatadi. Lekin *provayderning oʻzi*
  bitta xabarni kunlab (Stripe live: avtomatik 3 kungacha; sandbox: bir necha soatda 3 urinish) qayta yuboradi — har safar **yangi timestamp va oʻsha ID** bilan. Shuning
  uchun `processed_webhooks` 5 daqiqa emas, provayder urinadigan muddatdan uzoq saqlanadi: worker 7 kundan eskisini
  oʻchiradi (`webhookKeep`): bu laboratoriya chegarasi. Stripe qoʻlda qayta yuborishni Dashboard orqali 15 kun,
  CLI orqali 30 kungacha qoʻllaydi; bunday siyosat uchun 7 kun yetmaydi.
- **Nega 202, takrorga 200.** 202 Accepted — «qabul qilindi, bajarilishi keyin» (RFC 9110 §15.3.3). Provayder uchun
  ikkalasi ham 2xx — muvaffaqiyat. Bizga kerak boʻlmagan event turi ham 2xx bilan qabul qilinadi: aks holda provayder uni
  kunlab qayta yuboradi.
- **Summa tekshiruvi** (`MarkPaid`): buyurtma faqat `yangi` holatda va summa `order_items` boʻyicha jamiga teng boʻlsa
  `tolandi` boʻladi; allaqachon `tolandi` — xato emas (job qayta bajarilsa ham natija oʻsha). Summa mos emas — doimiy xato,
  job «xato»da qoladi (qoʻlda koʻriladi).
- **Chiquvchida har urinish — imzoni qayta hisoblash.** Imzo bir marta hisoblanib saqlansa, bir soatdan keyingi qayta urinishni
  qabul qiluvchi oynadan tashqari deb rad etadi (Standard Webhooks: «Every time an attempt is retried the timestamp of
  the attempt is updated»). Bir Unix soniyasida bir xil ID va body bir xil imzo berishi mumkin. `webhook-id` esa oʻzgarmaydi — qabul qiluvchi takrorni shu bilan taniydi.
- **Relay backoff.** Har qanday yuborish xatosi qayta urinadi (event outbox'da qoladi, tashlab yuborilmaydi), lekin
  kutish oynasi oʻsib boradi (1 daqiqagacha), tasodifiy kutish esa qisqarishi ham mumkin va muvaffaqiyatdan keyin qaytadan kichikdan boshlanadi. Bu ataylab: rotatsiya
  xatosi kabi 4xx ham tuzatilguncha kutadi, event tashlab yuborilmaydi. Narxi — head-of-line: doimiy rad etilgan event
  shu relay'dagi keyingilarini ham toʻxtatadi; ishda bunday event'lar alohida (dead letter) koʻriladi. Standard Webhooks
  boʻyicha qabul qiluvchi `410 Gone` qaytarsa, *yuboruvchi* shu endpoint'ni oʻchirishi kerak — bu darsda ishlanmaydi.
- **Body limitlari.** API 64 KiB (`maxWebhookBody`: toʻlov xabari kichik, imzogacha soʻrov begona), yetkazish 1 MiB
  (GB-9.04'dan, event payload'i kattaroq boʻlishi mumkin). Har endpoint oʻz xabarining hajmiga qarab tanlaydi.
- **Xato turlari** (`MarkPaid` → worker): summa mos emas, buyurtma yoʻq yoki holati boshqa — doimiy (job «xato»da);
  baza xatosi — `retry.TransientError` bilan oʻraladi, job backoff bilan qaytadi. Aks holda vaqtinchalik xato toʻlovni
  jim yoʻqotardi: webhook ID allaqachon yozilgan, provayderning qayta urinishi takror deb tashlanadi.
- **Imzosiz yuborilmaydi.** `events.Publisher` secret'siz `ErrNoSecret` qaytaradi; `webhook-id` 1–255 bayt; yetkazish
  `webhook-id` body'dagi `id` bilan mos kelishini ham tekshiradi (dedup body'dagi ID boʻyicha).
- **Bir nechta endpoint.** Laboratoriyada bitta qabul qiluvchi (yetkazish). Ishda har obunachi uchun alohida URL va
  secret saqlanadi va har biriga yetkazish alohida kuzatiladi. Bitta kalit sizishi boshqa mustaqil kalitli
  endpoint uchun imzo yasash huquqini bermaydi.

## Vazifa

[TASK.md](TASK.md): `internal/webhook/stripe.go` — Stripe'ning `Stripe-Signature: t=…,v1=…` formatini hujjat va rasmiy
stripe-go kodi boʻyicha tekshiring (`VerifyStripe`). Tekshirish: `go test ./internal/webhook` (Postgres shart emas).
Javob: `solution/`.

## Manbalar

- Standard Webhooks, spetsifikatsiya v1.0.0 (sarlavhalar, `msg_id.timestamp.payload`, `v1,<base64>`, rotatsiya uchun
  boʻshliq bilan bir nechta imzo, `whsec_` secret 24–64 bayt, timestamp oynasi, constant-time solishtirish, xom body,
  `webhook-id` — idempotency kaliti, har qayta urinishda yangi timestamp):
  https://github.com/standard-webhooks/standard-webhooks/blob/main/spec/standard-webhooks.md · https://www.standardwebhooks.com/
- Stripe, «Receive Stripe events in your webhook endpoint» (xom body, 2xx tez, takroriy event, 3 kungacha qayta urinish,
  kutubxonalarda 5 daqiqalik oyna, rolling secret'da bir nechta `v1`): https://docs.stripe.com/webhooks ·
  https://docs.stripe.com/webhooks/signature
- stripe-go `webhook/client.go` (`ComputeSignature`, `parseSignatureHeader`, `DefaultTolerance = 300 * time.Second`):
  https://github.com/stripe/stripe-go/blob/v84.4.1/webhook/client.go
- Go `crypto/hmac` («Receivers should be careful to use Equal to compare MACs in order to avoid timing side-channels»):
  https://pkg.go.dev/crypto/hmac · `crypto/subtle.ConstantTimeCompare`: https://pkg.go.dev/crypto/subtle#ConstantTimeCompare
- Go `encoding/json.Marshal` (map kalitlari saralanadi): https://pkg.go.dev/encoding/json#Marshal
- RFC 2104, HMAC: https://www.rfc-editor.org/rfc/rfc2104 · RFC 9110 §15.3.3 202 Accepted:
  https://www.rfc-editor.org/rfc/rfc9110#section-15.3.3
- PostgreSQL 18: INSERT, ON CONFLICT: https://www.postgresql.org/docs/18/sql-insert.html#SQL-ON-CONFLICT
