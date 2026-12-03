# DSA-B.04 · Sliding window: invariant'dan rate limiter'gacha

Sanoqlar aynan joriy yarim ochiq oynani ifodalaydi. Kirgan va chiqqan byte sanoqni bittaga oʻzgartiradi;
ikki indeks ham faqat oldinga yuradi. Talab oʻzgaradi, oyna holatini yuritish qoidasi oʻzgarmaydi.

[Video / yozma dars](https://haywan.uz/lab/youtube/dsa#dsa-b-04) ·
[Oldingi DSA-B.03](../dsa-b-03-javob-qidiruv) ·
[Keyingi DSA-B.05](../dsa-b-05-prefix-sum) ·
[Tayanch DSA-A.06](../dsa-a-06-binary-search) ·
[DSA-B.02](../dsa-b-02-two-pointers) ·
[GB-6.07: login rate limit](../gb-6-07-cookie-csrf-cors).

## Masalalar, oʻz soʻzlarimiz bilan

**LeetCode 3.** `s` matnidan belgisi takrorlanmaydigan eng uzun **uzilmagan** qism uzunligi kerak.
`nonvoy` → `4` (`nvoy`); boʻsh matn → `0`.
Asl masala: https://leetcode.com/problems/longest-substring-without-repeating-characters/

**LeetCode 76.** `s` matnining eng qisqa uzilmagan qismi `t` ning har belgisini kamida talab qilingan
nusxada sigʻdirsin. Yetmasa `""`. `NONXON`, `NNO` → `NON`: ikkita N shart, tartib shart emas.
Asl masala: https://leetcode.com/problems/minimum-window-substring/

Asl shartlarda uzunliklar 100 000 gacha; 3 matni ingliz harflari, raqamlar, belgilar va probellardan,
76 esa katta-kichik ingliz harflaridan. Bu papkadagi yechimlar byte shartida. UTF-8 matnida byte indekslashni
harf indekslash deb qabul qilmang (GB-2.10, DSA-B.02); bu yerda Unicode kengaytmasi yoʻq.

## Qanday taniladi

Uzilmagan qism + chetdagi bitta elementning hissasini qoʻshish/ayirish mumkin + chiqarilgan boshlanish keyin kerak boʻlmaydi → sliding window.
Tartibni buzib saralab boʻlmaydi. 76 da har boshlanish uchun qayta yurish no-answer holatida
`n(n+1)/2` ichki qadam; oʻlchovda n=16384 uchun 134 225 920. Ikki indeksning har biri koʻpi bilan n marta
surilsa, jami endpointlar ≤2n. `t` ning m ta byte'ini sanash bilan O(n+m); 3 esa O(n).
`JADVAL.md` oldingi darslar jadvalining snapshot'i, pastida shu dars qatori bor.

## Invariant va kod

Tashqi qadamdan keyingi oyna `[left,right+1)`. `count[c]` aynan shu oynadagi nusxalar soni.
3 da yangi byte takror boʻlsa, **for** bilan takror tugaguncha chiqarish kerak; keyin uzunlik saqlanadi.
76 da `deficit[c]=talab[c]−oyna[c]`; manfiy — ortiqcha. `missing` musbat deficit'lar yigʻindisi,
har xil belgilar soni emas. Yangi kerakli nusxada kamayadi; chapdan kerakli nusxa yoʻqolsa oshadi.
`missing==0` ekan, avval javobni saqlab, keyin qisqartiramiz. Boʻsh t uchun erta qaytish shart.
Oracle `minWindowBrute` alohida need/have bilan yozilgan, tez kodni boʻlishmaydi.
3 ning `longestBrute` oracle'i takrorda toʻxtaydi: chekli byte alifbosida uni n boʻyicha kvadratik deb daʼvo qilmaymiz.

## Ishga tushirish va haqiqiy chiqishlar

Go versiyasi: `GOTOOLCHAIN=go1.27.4`, moduldagi `go 1.27` — shu trek konvensiyasi.
`CGO_ENABLED=0`; gcc kerak emas. `go run .` papkaning main dasturini bajaradi.

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go run .
```
```text
4
"ONN"
```

`go run . xato` ataylab `for` oʻrniga `if` yozilgan variantni tekshiradi:

```text
noonvoy: 5 to'g'risi: 4
```

`go run . minute` — faqat xatolar vaqti `[0,59,60]`:

```text
[1 2 2]
```

Bu offline snapshot: kirish ham, javob ham toʻliq xotirada. `recentErrorCounts` saralangan, manfiy boʻlmagan
vaqtlarni oladi. Eng yangi element oʻzi muddati oʻtmaganligi uchun chap indeks undan oʻtib ketmaydi.
Bir xil vaqtlarda faqat kuzatilgan prefiks sanaladi. Kech kelgan, eski timestamp bu kontraktga kirmaydi.

`go run . sanoq` endpoint yurishi va oracle ichki iteratsiyalarini sanaydi; xom chiqish `natija/sanoq.txt`.
`go run . brute` va `go run . window` — A.03 dan aynan koʻchirilgan `bigo.Doubling`: yetti oʻlcham.
Bitta ishga tushirishdagi vaqtlarni aniq daʼvo uchun ishlatmang; pastdagi oʻnta aylanish medianalari asosiy oʻlchov.

## Oʻlchovlar

`bash olchov.sh 4`: har aylanishda ikkala usul va barcha yetti oʻlcham, `-count 1` ×10,
`b.Loop`, setup tashqarida, `-benchmem`; `benchstat` x/perf
`v0.0.0-20261117185222-4febdb082b2c`. `natija/bench.txt`, `benchstat.txt`, `muhit.txt` — xom dalil.
CPU i5-12450H, CPU 4 ga bogʻlangan (HT qoʻshnisi 5); boshqa benchmark bu yadroga bogʻlanmagan.
Render navbati faol; loadavg 12.03 → 13.42, shu CPU/HT juftiga umumiy render jarayonlari kelishi mumkin.

| n (byte) | oracle mediana | oyna mediana | oracle oldingi n ga | oyna oldingi n ga |
|---:|---:|---:|---:|---:|
| 256 | 78.384 µs | 0.5564 µs | — | — |
| 512 | 302.503 µs | 1.147 µs | 3.86 | 2.06 |
| 1024 | 1.169543 ms | 2.251 µs | 3.87 | 1.96 |
| 2048 | 4.630666 ms | 4.463 µs | 3.96 | 1.98 |
| 4096 | 18.447364 ms | 8.781 µs | 3.98 | 1.97 |
| 8192 | 72.23604 ms | 17.59 µs | 3.92 | 2.00 |
| 16384 | 288.84178 ms | 36.14 µs | 4.00 | 2.05 |

Kirish faqat A, talab AB: javob yoʻq, oracle har left uchun oxirigacha yuradi. n=16384 — 16 KiB kirish,
`t` 2 byte; kichik keshga sigʻadigan matn. Katta tasodifiy xotira haqida daʼvo yoʻq (DSA-A.01).
256 ta int sanoq massivi bu mashinada 2048 byte. Ikkalasi 0 B/op, 0 allocs/op (xom benchmarkda);
bu stack xotirasi yoʻq degani emas. Vaqtlar ishonch oraligʻi ±3…9%; oxirgi qatorda ±4% / ±8%.
Vaqt farqi barcha oʻlchamlarda p=0.000 (yaxlitlangan, nol emas). LC3 vaqtlarida ±10…19% shovqin bor:
nutqda ularning aniq vaqti aytilmaydi; qoʻshimcha takror `longest-repeat.txt` da. Endpoint sanogʻi esa aniq.
Finite doubling Big O'ni isbotlamaydi; jami oldinga yurish dalili va nazorat oʻlchovi birga ishlaydi.

## Haqiqiy kodda qayerda

Go go1.27.4 `compress/flate/deflate.go` L91–92: ishlanmagan maʼlumot `window[index:windowEnd]`;
`index` — `advancedState` maydoni. L114–115 dagi `window` va toʻldirilgan oxir `windowEnd` esa `compressor` maydonlari. Bu haqiqiy siqish oynasi;
substring algoritmi shu kodda ishlaydi, degan daʼvo yoʻq.
https://github.com/golang/go/blob/go1.27.4/src/compress/flate/deflate.go#L91-L115

GB-6.07 dagi login limiti **token bucket**: avval 5 token, har 12 soniyada +1; barcha login urinishlari cheklanadi.
x/time v0.16.0 `rate.go` L394–400 da elapsed'dan delta hisoblanib, tokens burst'gacha cheklanadi.
https://github.com/golang/time/blob/v0.16.0/rate/rate.go#L394-L400

`_video/limit` mustaqil modulida xuddi shu parametrlar, `ReserveN` / `DelayFrom` / `CancelAt` bilan qoʻlda vaqt.
Bu misolda har ruxsat etilgan urinish xato deb olindi. `go run .` haqiqiy chiqishi:

```text
soniya=0 ruxsat=true oxirgi-daqiqa=5
soniya=12 ruxsat=true oxirgi-daqiqa=6
```

Demak aynan oxirgi daqiqada koʻpi bilan 5 xato siyosati token bucket bilan bir xil emas.
Bu dars limiter'ni almashtirmaydi va HTTP middleware yozmaydi. Counter observability uchun;
rate-limit siyosatida qaysi urinish sanalishi alohida belgilanadi.

## Vazifa va tekshirish

[TASK.md](TASK.md): barcha soʻrovlar logini xatolar boʻyicha yuruvchi sanoqqa oʻtkazing.
`at(i)` oʻqishlarini checker sanaydi; 3n dan oshsa Uzbek xabar bilan toʻxtaydi. Vaqt chegarasi yoʻq.
Misollar + 2000 stress holati `stress.Check` (A.07 dan aynan koʻchirilgan) bilan mustaqil oracle'ga solishtiriladi.

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test .
# starter: FAIL; TASK.md: qayta skanerlash …
cd solution
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
# ok dsa; helper paketlarda test fayli yoʻq
```

## Manbalar va tayanchlar

- Asl LeetCode havolalari yuqorida; shart va misollar oʻzimizniki, logo/skrinshot yoki matn nusxasi yoʻq.
- Go til qoidalari: https://go.dev/ref/spec#Index_expressions va https://go.dev/ref/spec#Slice_expressions
- `b.Loop`: https://pkg.go.dev/testing#B.Loop; benchstat: https://pkg.go.dev/golang.org/x/perf/cmd/benchstat
- Rate v0.16.0: https://pkg.go.dev/golang.org/x/time@v0.16.0/rate
- DSA-A.02 benchmark; A.03 doubling va seed; A.01 kesh; A.07 oracle; B.01 sanoq massivi; B.02 indeks yurishi;
  A.06 invariant, yarim ochiq oraliq va sanaladigan callback. GB-1.08 test, GB-2.01 slice, GB-2.03 struct,
  GB-2.10 byte/rune, GB-6.01 closure, GB-6.07 token bucket, GB-9.02 qatʼiy seed.

Tekshiruvchi `errors.go` nusxasidagi har bir sikl boshiga hisoblagich qoʻyib, uni vaqtinchalik papkada ishga tushiradi.
Bir chaqiruvda eng koʻpi **4*n sikl iteratsiyasi**; bu vaqt emas, bajarilgan ish sanogʻi. Natijani vaqt/keshga
qarab skanerlash ham shu chegaradan oshadi. Asl faylingiz oʻzgarmaydi. Oʻquv vazifasida natija uchun bittadan
ortiq heap ajratish kerak emas (`AllocsPerRun`, DSA-B.02); kirishni qoʻshimcha slice'ga yigʻmang.
Yechim va yordamchi funksiyalarni `errors.go` ichida saqlang, checker ularning barcha sikllarini ham sanaydi.
