# Vazifa: sekin queryni tuzating va trace kontekstini davom ettiring

API → Postgres → outbox → relay bogʻlanishi tayyor. Endi relay yuboradigan HTTP webhook ham consumer spanining kontekstini olsin.

Avval `internal/store/tracing_task.go` ichidagi `productLookup` SQLini tuzating: `id` ustunini cast qilmasdan,
`$1` bigint parametr bilan solishtiring. Bu videodagi orders fixining products querysiga qoʻllanishi.
`TestProductLookupIndex` tezlikka chegara qoʻymaydi: test transactionida `enable_seqscan=off` bilan
query **ID indeksidan foydalana olishini** EXPLAINdagi `Index Cond` orqali tekshiradi. Bu production sozlamasi emas.

Keyin `internal/tracing/tracing.go` ichidagi `Attach(ctx context.Context, header http.Header)` funksiyasini yakunlang:

- mavjud `W3C` propagator `ctx`dagi **traceparent va tracestate**ni berilgan HTTP sarlavhasiga yozsin;
- yangi span yoki trace yaratmang, mavjud `Content-Type`ni oʻzgartirmang;
- faqat W3C trace kontekstni koʻchiring; baggage yoki cookie koʻchirish kerak emas;
- bo‘sh context va yangi boʻsh header uchun traceparent yaratilmasin.

Boshlangʻich kodda `Attach` boʻsh. `internal/events.Publisher.Publish` uni chaqirib turibdi.
Test fayllarini oʻzgartirmang. Consumer contexti qanday hosil boʻlishini `internal/outbox/outbox.go`dan koʻring.

## Tekshirish

Shu papkada (Docker va Go oʻrnatilgan):

```sh
docker compose up -d --wait db jaeger
CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 go test ./...
```

Hozir `productLookup: id ustunini cast qilmang` va `traceparent HTTP sarlavhasiga yozilsin: hozir ""` bilan yiqiladi. Barcha paketlar `ok` boʻlganda vazifa tugaydi.
Postgres ishlamasa, test ulanish manzili va `docker compose up -d --wait` koʻrsatmasi bilan yiqiladi.

Ikki maslahat:
1. Videodagi `Carrier` funksiyasi `MapCarrier`ga yozadi; HTTP sarlavhasi uchun boshqa carrier turi kerak.
2. `HeaderCarrier` `http.Header`ni moslaydi. `Inject` kontekstdagi mavjud span identifikatorini oladi.

`solution/` — mustaqil moduldagi tekshirilgan javob. Tugatgach faqat shu papkada `docker compose down -v` qiling.
