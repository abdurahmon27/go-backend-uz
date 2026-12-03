# Vazifa: preview sigʻimi, muddat va qayta urinish tavsiyasi

Bozorda admission sigʻimi tugasa `503` va `Retry-After: 1` bor. Lekin qabul qilingan ishning muddati tugasa,
`internal/notice/notice.go` ichidagi `Client.Handler` xato tarmogʻi sarlavhani unutgan.

1. `cmd/api/preview.go` dagi `protectPreview(next, limit, timeout)` hozir `next`'ni oʻzgarishsiz qaytaradi.
   `internal/admission.New` va `Gate.Wrap` bilan uni oʻrang: **limit va timeout parametrlaridan** foydalaning,
   hardcode qilmang. Gate qaytariladigan handler yaratilayotganda bir marta ochilsin; har soʻrovda yangi Gate boʻlmasin.
   `New`'ning ixtiyoriy uchinchi argumentiga `http.HandlerFunc(previewUnavailable)` bering: bozorning
   `503 application/problem+json`, `request_id` va `Retry-After` kontrakti shu yordamchida tayyor.
2. `internal/notice/notice.go` dagi xato tarmogʻida ham `Retry-After: 1` qoʻying.
3. Sarlavhani `http.Error` javob yozishidan **oldin** qoʻying. `503`, javob matni va muvaffaqiyatdagi `204` saqlansin.
4. Tekshiruv testlarini oʻzgartirmang. Preview xabar yubormaydi, shuning uchun bu qayta urinish xavfsiz oʻqish amali.

Tekshirish (shu papkada):

```sh
docker compose up -d --wait db
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go test ./...
```

Boshlangʻich holatda preview admission/deadline testlari va sarlavha testi yiqiladi. Muhim xabarlardan biri:

```text
deadline javobida Retry-After: 1 boʻlishi kerak, hozir ""
```

Koʻrsatmalar:

- `New(limit, timeout, radHandler).Wrap(next)` bir nechta kiruvchi soʻrovga umumiy sigʻim va muddat beradi.
- `internal/admission/admission.go` dagi toʻyinganlik javobida ayni sarlavha bor.
- `w.Header().Set` sarlavhani oʻrnatadi; `http.Error` uni mijozga yuboradi. `Retry-After` soniya yozuvida. Bu muvaffaqiyat kafolati emas; mijoz backoff, jitter va cheklangan urinishlardan foydalanadi.

Tugagach, faqat ushbu laboratoriya resurslari uchun `docker compose down -v`.
Javob: `solution/` (oʻz `go.mod` va xuddi shu testlar bilan).
