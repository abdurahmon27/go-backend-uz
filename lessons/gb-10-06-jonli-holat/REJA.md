# Game day rejasi — faultdan OLDIN

Maqsad: bozorning haqiqiy `Store.List` SELECTini lokal Postgres linkida sekinlashtirib,
RED, trace va slog dalillarini birlashtirish; keyin tiklanishni tekshirish.

- **Gipoteza:** Postgresdan javobga +200 ms, jitter ±20 ms qoʻshilsa DB span choʻziladi;
  8 admission joyi band qoladi, ortiqcha kelish 503 oladi. Javobning oʻzi muvaffaqiyatli boʻlishi ham mumkin.
- **Blast radius (taʼsir doirasi):** faqat `gb1004` Compose loyihasi va `127.0.0.1` listenerlar.
  Haqiqiy foydalanuvchi yoʻq. `cmd/gameday` faqat katalogni oʻqiydi. Bazadagi seed lokal.
- **Abort:** faqat lokal portlar boʻlmasa boshlamang; bitta client run >15 s boʻlsa subprocess guard toʻxtatadi. Har tugagan run oxirida generator lag max >100 ms boʻlsa
  run yaroqsiz deb saqlanadi va keyingi fazalar bajarilmaydi. Lag online kuzatilmaydi.
  Ikkala holatda ham `finally` toxiclarni va oʻzi ochgan processlarni tozalaydi.
- **Yuk:** GB-10.03 `cmd/yuktest` oʻzgarmagan; open-loop 80/s ×5 s =400 reja;
  8 s client timeout. Har mustaqil faza oldidan yangi adapter va 2 s warmup; live-recovery retry jarayonini qayta boshlamaydi, 8 ta DB connection va ayni SELECT tayyor. Server CPU 8, generator CPU 9;
  GOMAXPROCS=1. CPU affinity eksklyuziv resurs bermaydi.
- **Himoya:** GB-9.08 `admission.New(8, 700ms)`, har SELECT urinishiga 250 ms context;
  GB-9.02 `retry.Policy`: bir yoki ikki attempt; umumiy budget 16 token, success 0.1 token qaytaradi.
  Bular yangi lokal adapterda aniq ulangan; asosiy API katalogida ilgari avtomatik yoqilgan deb daʼvo qilmaymiz.
- **RED kutilishi:** completed rate va errors (5xx), statusga ajratilgan duration bucketlari.
  503 tez: all p99ni yolgʻiz oʻqimang. Prometheus shu adapter `/metrics`ini 1 s oraligʻida scrape qiladi.
- **Trace kutilishi:** `GET /products` ostidagi `postgres.SELECT` choʻziladi. Bu pgx QueryTracer oraligʻi;
  SQL bajarish vaqtidan tashqari tarmoq kutishi ham kiradi. Pool acquire unga kirmaydi.
- **Log kutilishi:** adapter `slog` qatorida `trace_id`, `status`, `dur_ms`, `err`.
  Asosiy API eski logida `request_id` bor, `trace_id` yoʻq; bogʻlash shu adapterda qoʻshilgan.
- **Ikkinchi fault:** downstream `timeout=1500` barcha javob baytlarini toʻxtatadi;
  250 ms attempt deadline oldin tugashi kerak. Retry yoqilgan/oʻchirilgan fazalarda attemptsni sanaymiz.
- **Tiklanish:** har faultdan keyin toxic DELETE. Toxic DELETE qilingach oʻsha jarayonda 2 s warmup va live-recovery, keyin yangi adapterdagi sogʻlom run;
  normal va recovery toʻliq 400 success, xato/rad yoʻq, p99 ≤10 ms va max lag ≤100 ms.
  Bu lokal oldindan tanlangan qabul chegaralari; production SLO emas. Mos kelmasa "tiklandi" demang.

GB-10.03 `natija/baseline.csv` — notification simulyatsiyasining tarixiy normal baselinei.
U `natija/gb1003-baseline.csv` sifatida aynan saqlanadi. DB tajribasining `normal` fazasi alohida baseline:
route, rate va dependency boshqacha; ikkisini tezlik nisbati sifatida solishtirmaymiz.
