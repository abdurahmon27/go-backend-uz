# Vazifa · GB-9.05: Stripe formatidagi webhook imzosini tekshiring

Videoda bozor toʻlov provayderining webhook'ini Standard Webhooks formatida tekshirdi (`internal/webhook`,
`Verify`): uch sarlavha, imzo `v1,<base64>`, imzolanadigan matn `id.timestamp.body`.

Haqiqiy provayderlarning formati har xil. Stripe bitta sarlavha yuboradi:

```
Stripe-Signature: t=1798765432,v1=5257a869e7ecebeda32affa62cdca3fa51cad7e77a0e56ff536d0ce8e108d8bd,v0=6ffbb5…
```

Gʻoya oʻsha — HMAC-SHA256, xom body, timestamp imzo ichida, vaqt oynasi, rotatsiyada bir nechta imzo — faqat
yozilishi boshqa. Uni hujjatdan oʻqib, oʻzingiz yozing.

**Spetsifikatsiya** (`internal/webhook/stripe.go`, `func VerifyStripe(secret, header string, body []byte, now time.Time) error`)

```
sarlavha vergul (,) bilan boʻlinadi; har boʻlak "kalit=qiymat" (birinchi = boʻyicha)
  t   — timestamp, Unix soniya (strconv.ParseInt)
  v1  — imzo, hex'da (64 belgi; hex.DecodeString). Bir nechta v1 boʻlishi mumkin (rotatsiya)
  qolganlari (v0, secret, destination, payload, …) va "=" siz boʻlaklar — tashlab ketiladi:
  ular HMAC ichida emas, ularga ishonib boʻlmaydi (v0 — faqat test event'larida)
t yoʻq yoki son emas                                 → ErrMissing
|now − t| > Tolerance (5 daqiqa)                     → ErrTooOld
imzolanadigan matn: t + "." + body (xom baytlar)
kalit: []byte(secret) — satrning oʻzi, "whsec_" bilan; base64'dan OCHILMAYDI (Standard Webhooks'dan farqi shu)
v1'lardan bittasi hmac.Equal bilan mos                → nil, aks holda ErrSignature
```

`Verify`, `mac`, `Sign` va `internal/webhook/*_test.go`ni oʻzgartirmang.

**Tekshirish** (papkaning ildizida; bu paket uchun Postgres shart emas):

```bash
go test ./internal/webhook
```

Hozir shunday yiqiladi (birinchi qatorlar):

```
--- FAIL: TestVerifyStripe (0.00s)
    stripe_test.go:55: toʻgʻri imzo: VerifyStripe = VerifyStripe hali yozilmagan (TASK.md), kutilgan nil (qabul) — TASK.md
    stripe_test.go:55: v0 va boshqa kalitlar ham bor: VerifyStripe = VerifyStripe hali yozilmagan (TASK.md), kutilgan nil (qabul) — TASK.md
    …
FAIL
```

`ok` boʻlguncha ishlang. Keyin butun papka: `docker compose up -d --wait db && go test ./...`.

**Ishoralar**

1. `strings.Split(header, ",")` boʻlaklarni beradi; `strings.Cut(part, "=")` — `"t=17…"` → `"t"`, `"17…"`, `true`.
2. Imzo `hex`da: `encoding/hex` paketidagi `hex.DecodeString` uni baytlarga aylantiradi (buzuq boʻlsa — tashlab
   keting). Keyin `hmac.Equal`, `Verify`dagidek.
3. Vaqt oynasi `Verify`dagidek: `now.Sub(time.Unix(t, 0)).Abs() > Tolerance`.

Tekshiruv tartibi: Stripe hujjati avval imzoni, keyin vaqtni solishtiradi; bu yerda `Verify`dagidek avval vaqt
(arzon), keyin imzo — qabul qilish uchun ikkalasi ham oʻtishi shart; qaytadigan xato farqlanishi mumkin.
Vaqt siyosati ham ataylab farq qiladi: bizda ikki tomonga, stripe-go v84.4.1 da
`time.Since(t) > tolerance` bilan faqat oʻtmishga. Imzo versiyasidan faqat `v1` olinadi; imzolangan `t` ham zarur.

Manbalar: Stripe, «Receive Stripe events in your webhook endpoint» → «Verify webhook signatures manually»
(https://docs.stripe.com/webhooks); rasmiy Go kutubxonasi stripe-go v84.4.1, `webhook/client.go` (2026-11-30 da
`go mod download github.com/stripe/stripe-go/v84@latest` bilan oʻqildi: `ComputeSignature` —
`hmac.New(sha256.New, []byte(secret))`, `t.Unix()`, `"."`, payload; `parseSignatureHeader` — `v1` → `hex.DecodeString`,
nomaʼlum boʻlaklar tashlab ketiladi; `DefaultTolerance = 300 * time.Second`).

Javob: [`solution/internal/webhook/stripe.go`](solution/internal/webhook/stripe.go).
