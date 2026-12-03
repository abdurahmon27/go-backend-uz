# GB-10.04 lokal game day — blameless postmortem

Bu haqiqiy production incident emas; `REJA.md` bilan oldindan belgilangan lokal mashq.
Odamni ayblash oʻrniga tizim sharoiti, qabul qilingan qaror va tekshiriladigan dalilni yozamiz.

## Timeline (UTC, 2026-12-03)

- 2026-12-03T12:47:41Z: normal — 5 s open-loop oyna, keyin qolgan javoblar kutildi.
- 2026-12-03T12:47:48Z: latency — 5 s open-loop oyna, keyin qolgan javoblar kutildi.
- 2026-12-03T12:47:55Z: timeout — 5 s open-loop oyna, keyin qolgan javoblar kutildi.
- 2026-12-03T12:48:03Z: retry — 5 s open-loop oyna, keyin qolgan javoblar kutildi.
- 2026-12-03T12:48:10Z: live-recovery — 5 s open-loop oyna, keyin qolgan javoblar kutildi.
- 2026-12-03T12:48:17Z: recovery — 5 s open-loop oyna, keyin qolgan javoblar kutildi.

Har fazadan oldin 2 s warmup hisobdan tashqarida. `live-recovery` — retry adapteri qayta boshlanmasdan,
toxic DELETE qilingach 2 s qizdirilgan holat. `recovery` — mustaqil yangi adapterdagi qoʻshimcha tekshiruv.
Run tugagach barcha toxiclar finally bilan olib tashlandi. Docker cleanup `natija/gameday/cleanup.txt`da.

## Impact — oʻlchangan taʼsir

| faza | n | success | 503 | 504 | p99 ms | attempts |
|---|---:|---:|---:|---:|---:|---:|
| normal | 400 | 400 | 0 | 0 | 1.927 | 400 |
| latency | 400 | 25 | 241 | 134 | 252.184 | 159 |
| timeout | 400 | 0 | 246 | 154 | 252.19 | 154 |
| retry | 400 | 0 | 260 | 140 | 519.708 | 156 |
| live-recovery | 400 | 400 | 0 | 0 | 2.078 | 400 |
| recovery | 400 | 400 | 0 | 0 | 2.025 | 400 |


Har fazada 80/s ×5 s =400 reja, barcha 400 namuna saqlandi. Client transport xatosi barcha fazada 0;
504 `other_status` ichida, 503 alohida. 5xx metrikasi ikkalasini ham sanaydi. Shuning uchun
`errors=0` degan generator satri xizmat sogʻlomligini anglatmaydi. Exact client p99 rejalangan vaqtdan
body oxirigacha; timeoutlar ularning tugashigacha vaqt bilan all taqsimotida qoladi.

Latencyning 25 ta successi ≤250 ms server bucketda; ≤100 msda 0. Normalning barcha 400 successi ≤25 msda.
Bu warmupdan keyingi cumulative bucket **farqi**, rolling PromQL percentili emas.
RED completed sonlari client sanogʻiga mos; tezlikni baholashda har `*-stats.json`dagi haqiqiy wall_secondsni ishlating.

## Root cause va dalil chegarasi

Sabab: lokal Postgres linkidagi toxic
Yordam: admission va deadline
Zarar: uzilish davomida retry
Keyingi ish: retry siyosatini tekshirish

Toxiproxy `downstream latency=200 ±20 ms` va keyin `timeout=1500 ms`ni aniq lokal linkka qoʻydi.
SQL va katalog qoidasi oʻzgarmadi. Tanlangan muvaffaqiyatli trace `e8212c9d6b0789b4f43aac469643099b`:
HTTP 225.681 ms; uning `postgres.SELECT` bolasi 202.738 ms,
HTTPdan 22.907 ms keyin boshlangan. Xuddi shu trace idli slog status=200,
dur_ms=225, err=null. Tanlash: 40 warmup yozuvidan keyingi admitted miqdordagi oʻlchov oynasi, undan success loglarning eng katta butun dur_ms;
bu barcha soʻrovlarning trace statistikasi emas. `*-traces.json` xom parent/child vaqtlarini saqlaydi.

QueryTracer oraligʻiga tarmoq ham kiradi; bu Postgres executor CPU yoki SQL-only vaqt emas.
Pool acquire boshlanishi DB spandan tashqarida. Latency fazasidagi keyingi 504larda
`timeout: context deadline exceeded` ham kuzatildi. Tugagan deadline connectionni yoʻqotishi,
keyingi connection setup ham fault ostida qolishi mumkin. Bu oxirgi jumla mexanizmga asoslangan taxmin;
setup span yoʻq, ulanish sabablarini alohida oʻlchamadik. "Indeks sekin" degan xulosa yoʻq.

## Nima yordam berdi, nima zarar qildi

- GB-9.08 admission kodining 8 joyi: ortiqcha ish handlerga kirmasdan 503 oldi. Joylar soni TCP ulanishi limiti emas.
- 250 ms urinish contexti bazaga yetdi, timeout fazasida 154/154 urinish deadline bilan tugadi;
  adapter xatoni 504ga aylantirdi. Umumiy 700 ms admission deadline ham bor, bu runlarda asosan attempt limiti ishladi.
- GB-9.02 policy: timeoutda 154 handler/154 attempt; retryda 140 handler/156 attempt.
  Retry fazasida **156−140=16 qoʻshimcha urinish**; bu fazalar ayirmasi emas. Success 0, budget qayta toʻlmadi.
  Client p99 252.190 →519.708 ms; shedding 246 →260. Kelish bir xil, jitter/timing farq qilishi mumkin;
  bitta juft barcha muhitlar uchun kattalik kafolati emas. Oʻz runida budget chegarasi aniq tekshiriladi.
- Retry SELECT uchun; transaction yoki yozuvga aynan koʻchirish mumkin emas. Attempts adapter chaqiruvlari,
  bajarilgan SQL yoki TCP attemptlar sanogʻi emas. Generator application retry qilmaydi.
- Metrika/trace/log birga: umumiy yoʻqotilgan ish, choʻzilgan dependency oraligʻi, bitta korrelyatsiyalangan natija.
  `trace_id` adapter logiga qoʻshilgan. Eski cmd/api faqat request_id yozadi; ularni bir xil deb daʼvo qilmaymiz.

## Recovery

Toxic olib tashlangach **oʻsha jarayonning oʻzida** 400/400 success, 0 rad/xato,
p99=2.078 ms; yangi adapterda 2.025 ms. REJA oldindan belgilagan p99 ≤10 ms va max lag ≤100 ms bajarildi.
Warmup va poolning qayta ulanishi uchun 2 s ajratildi; bu uzilish tugashi bilan nol vaqtli recovery degani emas.
Normal p99=1.927 ms bilan aynan tenglik emas, oldindan tanlangan lokal qabul mezoniga qaytish.

## Action items (mashqdagi rollar, tashqi topshiriq yuborilmadi)

| ish | masʼul rol | muddat | qabul mezoni |
|---|---|---|---|
| katalog retry policy va attempt deadline uchun nosozlik testi | backend muhandisi | keyingi lokal mashq, 2026-12-04 | timeout davomida retry budgetdan oshmasin; barcha rad/504 sanalsin |
| recovery qoidasini avtomatlashtirish | dars vazifasini bajaruvchi | shu mashq oxiri | `RecoveryError` testlari oʻtsin; tez 503 "tiklandi" boʻlmasin |
| pool acquire/connect vaqtini alohida kuzatish | observability masʼuli | keyingi lokal mashq, 2026-12-04 | acquire span va xato logi bilan setup taxmini tekshirilsin |

## Muhit va halollik

Go go1.27.4 linux/amd64, CGO_ENABLED=0; PostgreSQL 18-alpine; Toxiproxy 2.13.0;
Prometheus 3.16.0; Jaeger 2.23.0. CPU8 (core4) server, CPU9 (core5) client, GOMAXPROCS=1.
Render navbati va boshqa servislar fonda; affinity eksklyuziv resurs bermaydi.
Boshlangʻich loadavg: 2.11 2.55 4.42 2/1194 1020978.
Har fazaning keyingi yuki oʻz stats JSONida.

`exploratory-collector-search`: Jaeger eski search API 404 bergan ilk normal run;
`exploratory-abort`: retry generator max lag >100 ms, oldindan belgilangan abort;
`exploratory-fresh-recovery`: toʻliq muvaffaqiyatli dastlabki run, faqat yangi adapter recoveryi bor edi.
Lag run oxirida tekshiriladi (online emas); 15 s subprocess guard runni muddatida toʻxtatadi.
Hammasi sabab bilan saqlandi; yakuniy toʻliq run yuqoridagi toʻplam.
GB-10.03 `gb1003-baseline.csv` boshqa route/dependency/rate; tezlik nisbati uchun denominator emas.

Manbalar: [Toxiproxy toxics](https://github.com/Shopify/toxiproxy#toxics),
[Google SRE postmortem culture](https://sre.google/sre-book/postmortem-culture/),
[Go context](https://pkg.go.dev/context#WithTimeout), [pgx QueryTracer](https://pkg.go.dev/github.com/jackc/pgx/v5#QueryTracer).
