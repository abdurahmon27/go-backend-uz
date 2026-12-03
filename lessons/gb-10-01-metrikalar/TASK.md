# Vazifa: topilmagan yoʻllarning cardinality chegarasi

`internal/metrics/metrics.go` ichidagi `UnmatchedRoute` funksiyasini tugating.
Mux hech qanday route topmaganida ham har xil URL uchun **aynan `unmatched`** yorligʻi qaytsin.
Topilgan route uchun `GET /products/{id}` shabloni saqlansin. Raw path, foydalanuvchi ID yoki query parametrini labelga yozmang.
Hozir starter topilmagan raw path'ni qaytaradi: bu qism tugallanmaguncha uni ochiq serverga joylamang.

Tekshirish, shu papkada:

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose -p gb1001-task up -d --wait db
export DATABASE_URL=postgres://bozor:bozor-lab@127.0.0.1:15741/bozor
go test ./...
```

Testning xabari: `topilmagan yoʻllar route=unmatched boʻlishi kerak`.
Avval tez tekshirish uchun `go test ./internal/metrics`; yakunda barcha paketlar `go test ./...` bilan oʻtsin.

Ish tugagach, faqat oʻzingiz yaratgan `gb1001-task` resurslari:

```sh
docker compose -p gb1001-task down -v
```

Maslahatlar:

1. `mux.Handler(r)` ikkinchi natijada route shablonini qaytaradi; topilmasa u boʻsh satr.
2. Boʻsh shablon uchun qaytadigan label kiruvchi path'ga bogʻliq boʻlmasin.
3. Test fayllarini oʻzgartirmang; `503` hisobini saqlang.

Buyruqlardagi sozlamalar: `GOTOOLCHAIN` Go vositalar versiyasini tanlaydi; `CGO_ENABLED=0` cgo'ni oʻchiradi,
shu tekshiruvga gcc kerak emas. Compose `-p gb1001-task` shu mashqning alohida project nomi;
`--wait` sogʻlom boʻlishini kutadi, `down -v` faqat shu project konteynerlari va volume'larini oʻchiradi.
Port band boʻlsa boshqa project'ni toʻxtatmang; oʻzingizning portingiz va `DATABASE_URL`ni birga moslang.

Vazifani oʻqish uchun `TestUnmatchedRouteTask` tekshiruvining oʻzi yetarli. Qolgan muallif testlarida
`prometheus/testutil.ToFloat64` collectorning sonini oladi, `t.Fatal` xabar bilan testni darhol tugatadi.
`BenchmarkRequest`, `testing.B`, `b.ReportAllocs`/`b.Loop` benchmark mexanikasi GB-11.01 da ochiladi;
vazifa ularni oʻzgartirishni talab qilmaydi. Informational `103` yakuniy status emasligi writer testida tekshiriladi.
