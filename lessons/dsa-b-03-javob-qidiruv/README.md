# DSA-B.03 · Javob boʻyicha binary search: Koko, yuk tashish va Time Based Key-Value Store

Kurs: **DSA + LeetCode (Go'da)** · dars 8 · video: YouTube'dagi "Golang DSA #8" (kanaldagi "DSA + LeetCode" playlist'i) ·
yozma dars: [haywan.uz/lab/youtube/dsa#dsa-b-03](https://haywan.uz/lab/youtube/dsa#dsa-b-03)

> **Go versiyasi.** Go 1.27 (`go.mod`: `go 1.27`, oldingi DSA papkalaridagidek; oʻlchovlar `GOTOOLCHAIN=go1.27.4`).
> `slices.Max`/`slices.Min` Go 1.21'da qoʻshilgan; `for b.Loop()` Go 1.24'da.

Oldingi DSA darsi: [`dsa-a-06-binary-search`](../dsa-a-06-binary-search) (invariant, `sort.Search`, vazifadagi
`firstTrue`) · keyingi: `dsa-b-04` (sliding window).
Kerakli Go darslari: [`gb-1-03-pul-tiyinda`](../gb-1-03-pul-tiyinda) (butun boʻlish qoldiqni tashlaydi),
[`gb-2-02-map`](../gb-2-02-map-qidirish) (map, yoʻq kalit → nol qiymat), [`gb-2-03-struct`](../gb-2-03-struct-turlar),
[`gb-2-05-metodlar`](../gb-2-05-metodlar) (pointer receiver), [`gb-2-09-defer-panic`](../gb-2-09-defer-panic) (panic,
`exit status 2`), [`gb-3-05-iterator`](../gb-3-05-iterator) (`slices` paketi).
Oʻlchash va tekshirish: [`dsa-a-02-two-sum`](../dsa-a-02-two-sum) (benchmark, `benchstat`),
[`dsa-a-03-contains-duplicate`](../dsa-a-03-contains-duplicate) (O-notatsiya, doubling),
[`dsa-a-07-longest-consecutive`](../dsa-a-07-longest-consecutive) (oracle, `stress`, `JADVAL.md`).

**Bu darsdan keyin:** «eng kamida qancha yetadi?» degan masalani DSA-A.06 dagi `firstTrue` (`sort.Search`) bilan
±1 tuzatishsiz yechasiz: «X yetadimi?» shartini yozasiz, monotonligini tekshirasiz, `n`ni `f(n)` haqiqatan rost
boʻladigan qilib tanlaysiz va imkonsiz qiymatlarda shartni `false` qilasiz. «t paytdagi qiymat»ni (oxirgi `≤ t`)
oʻsha qolip bilan topasiz.

**Bitta gʻoya:** «X yetadimi?» X oʻsishi bilan `false … false true … true` boʻlsa, javoblar `0 … n` ning oʻzi
saralangan qator: `firstTrue(n, f)` butun algoritm. ±1 savollariga invariant javob beradi, tuzatish emas.

## Masalalar (oʻz soʻzlarimiz bilan)

**Asl masalalar** (bepul): [LeetCode 875. Koko Eating Bananas](https://leetcode.com/problems/koko-eating-bananas/) ·
[LeetCode 1011. Capacity To Ship Packages Within D Days](https://leetcode.com/problems/capacity-to-ship-packages-within-d-days/) ·
[LeetCode 981. Time Based Key-Value Store](https://leetcode.com/problems/time-based-key-value-store/).
Imzolar asl masaladagidek, parametr va receiver nomlari bizniki. Masala matni nusxalanmagan.

- **875 (`minEatingSpeed(piles []int, hours int) int`).** Omborda partiyalar: `piles[i]` — `i`-partiyadagi qutilar.
  Bir soatda bitta partiyadan `min(k, qolgan)` quti tashiladi. `hours` soatda ulgurish uchun eng kichik `k`? `[12 7 25 3]`, 6 soat → `12`; 4 soat → `25`. Asl masalada
  `n ≤ 10⁴`, qutilar `≤ 10⁹`, `n ≤ hours ≤ 10⁹`.
- **1011 (`shipWithinDays(weights []int, days int) int`).** Buyurtmalar navbatda, `weights[i]` — ogʻirligi (kg). Har
  kuni mashina navbat boshidan ketma-ket oladi, yuk sigʻimdan oshmaydi, tartib oʻzgarmaydi. `days` kunda ulgurish
  uchun eng kichik sigʻim? `[4 8 2 7 5 3]`, 3 kun → `12`. Asl masalada `days ≤ n ≤ 5·10⁴`, ogʻirlik `≤ 500`.
- **981 (`Constructor`, `Set`, `Get`).** bozorning narx tarixi: `Set(key, value, t)` — `key` mahsulot narxi `t`
  daqiqadan `value` boʻldi (`t`lar qatʼiy oʻsadi); `Get(key, t)` — `t` paytda amaldagi narx: vaqti `t` dan katta
  boʻlmagan oxirgi yozuv, yoʻq boʻlsa `""`. olma: `10 → "12000"`, `20 → "13500"`, `30 → "11000"`;
  `Get("olma", 25) = "13500"`, `Get("olma", 5) = ""`. Asl masalada `t ≤ 10⁷`, chaqiruvlar `≤ 2·10⁵`, kalit va qiymat
  lotin harflari va raqamlar; bizda kalit `oʻrik` kabi oʻzbekcha nom ham boʻladi (map uchun farqi yoʻq, bizning
  kengaytma).

### Qanday taniladi

- Savol «**eng kichik** X, shunday ki … **ulguradi / yetadi**» (yoki «eng katta X, shunday ki … sigʻadi») va
  **monotonlik**: X yetsa, X+1 ham yetadi. Javob oraligʻi katta (875: `10⁹`, 2187: `10¹⁴`): birma-bir sinash
  `javob × n` partiyani koʻrish, binary search `log₂(javob) × n`.
- Shart O(n) boʻlsa, butun yechim O(n log javob): 875 da `10⁴ × 30 ≈ 3·10⁵` partiyani koʻrish.
- «t paytdagi qiymat», «oxirgi `≤ t`» → birinchi `> t` ni toping, javob `i-1` da.
- Jadval: [`JADVAL.md`](JADVAL.md) (DSA-A.07 dan; bu dars qatorlari qoʻshildi).

### Qolip (uch qadam)

1. Shart `f(X)`: «X yetadimi?». Monotonligini isbotlang (875: `k` oshsa, har partiyaning soati kamayadi yoki
   oʻzgarmaydi; 1011: `c` oshsa, kunlar koʻpaymaydi).
2. `n`: `f(n)` **haqiqatan** rost boʻladigan qiymat (875: `slices.Max(piles)` — har partiya bir soat va
   `len(piles) ≤ hours`; 1011: hamma ogʻirlik yigʻindisi — bir kunda hammasi). `firstTrue` `f(n) = true` deb oladi
   (DSA-A.06): bu taxmin endi fakt, «hech qayerda rost emas → n» ham toʻgʻri javob.
3. `f` `[0, n)` ning **har** nuqtasida maʼnoli: imkonsiz qiymat → `false` (`k > 0`, `c >= heaviest`). `&&` chap tomoni
   `false` boʻlsa, oʻng tomoni hisoblanmaydi, nolga boʻlish yoʻq. 1011 da `c >= heaviest` boʻlmasa panic yoʻq, javob
   jimgina xato: `[4 8 2 7 5 3]`, 6 kun → `4` (toʻgʻrisi `8`; `TestShip` shunday yiqiladi), chunki eng ogʻiridan kichik
   `c` da `canShip` monoton emas.

Index boʻyicha qidiruvda (981 `Get`) `n = len(hist)`: bu yerda `f(n) = true` — `sort.Search` kelishuvi, fakt emas;
«hech qayerda rost emas → n» degani «hamma yozuv `≤ t`», javob oxirgi yozuv.

### Boshqa yozuvlar

- **Ochiq oraliq:** `lo` — maʼlum false, `hi` — maʼlum true, `for hi-lo > 1`; `f` chetlarda chaqirilmaydi, shuning
  uchun `k = 0` muammosi yoʻq. `time.(*Location).lookup` shunday yozilgan (pastda).
- **Oraliqni haqiqiy pastki chegaradan boshlash:** 1011 da `heaviest + firstTrue(total-heaviest, …)` (shart `c+heaviest`
  da), 875 da `1 + firstTrue(…)` — guard kerak emas, lekin siljish qoʻshiladi. Biz `[0, n)` va `false` guard'ni
  tanladik: qolip DSA-A.06 dagidek bitta.
- **Ishda:** `firstTrue` oʻrniga `sort.Search(n, f)` (oʻsha qolip, DSA-A.06); `Get`: `sort.Search(len(hist), func(k int)
  bool { return hist[k].t > t }) - 1`. 981 da `Set` amortized O(1) (`append`; amortized DSA-A.04 da), `Get` O(log n)
  (vaqt bu darsda oʻlchanmadi).

## Papka

| Fayl | Nima |
|---|---|
| `firsttrue.go` | `firstTrue(n, f)` — DSA-A.06 vazifasining javobi (koʻchirma) |
| `koko.go` | 875: `canMove` (shart), `minEatingSpeed` |
| `ship.go` | 1011: `canShip` (ochkoʻz yuklash), `shipWithinDays` |
| `timemap.go` | 981: `TimeMap`, `Constructor`, `Set`, `Get` |
| `oracle.go` | sekin versiyalar: `minEatingSpeedLinear`, `getLinear`, `minimumTimeLinear` (vazifa oracle'i) |
| `vazifa.go` | **vazifa**: LeetCode 2187 `minimumTime`, hozir `0` qaytaradi ([`TASK.md`](TASK.md)) |
| `main.go` | `go run .` — videodagi misollar |
| `tekshiruv_test.go` | tekshiruv: misollar, chekka holatlar, `stress.Check` oracle bilan; vaqt yoʻq |
| `bench_test.go` | videodagi oʻlchovlar (`BenchmarkKokoM`, `BenchmarkKokoN`, `BenchmarkHook`); tekshiruvga kirmaydi |
| `olchov.sh`, `natija/` | oʻlchovlarni qayta ishga tushirish va xom natijalar |
| `_video/` | videoning alohida dasturlari: `sanoq`, `shart`, `nol` |
| `stress/` | DSA-A.07 dagi `stress.Check` (koʻchirma) |
| `solution/` | vazifa javobi (oʻz `go.mod`i bilan) |

Oracle'lar haqida: videodagi `minEatingSpeedLinear` tez versiya bilan bir xil shartni (`canMove`) chaqiradi — u
qidiruvni tekshiradi (`firstTrue`, `n`, `k = 0`), benchmark'da esa farq faqat chaqiruvlar sonida qoladi. DSA-A.07
qoidasi (oracle tez yechim bilan kod boʻlishmasin) uchun `tekshiruv_test.go`da kod boʻlishmaydigan oracle'lar bor:
`hoursSlow` (boʻlishsiz, har soatda `k` tadan ayiradi; `canMove` bilan `hours` 1 … 30 da solishtiriladi — true ham,
false ham chiqadi), `kokoSlow` (`hoursSlow` bilan birma-bir) va `shipBrute` (navbatni kunlarga boʻlishning hamma
usulini sinaydi). `firsttrue.go`dagi `firstTrueCalls` — faqat vazifa testi uchun hisoblagich (`f` chaqiruvlari).

`bigo/` (DSA-A.03) bu yerda ishlatilmaydi: doubling `go test -bench` sub-benchmark'lari bilan oʻlchanadi (har nuqta
10 oʻlchov medianasi, `natija/median.sh`).

## Videodagi buyruqlar va natijalari

Hammasi shu papkada, `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` (xom: `natija/ekran/video.txt`).

```
$ go test -run Koko .
ok  	dsa	0.004s
$ benchstat -col /impl -row /m natija/kokom.txt      # sarlavha va 131072 … 2³⁰ qatorlari qisqartirildi
           │     linear      │                binary                │
           │     sec/op      │    sec/op     vs base                │
1024           922.59µ ± 11%   26.32µ ± 10%  -97.15% (p=0.000 n=10)
2048          1721.66µ ± 11%   28.70µ ± 12%  -98.33% (p=0.000 n=10)
…
65536        54414.35µ ± 12%   41.82µ ± 13%  -99.92% (p=0.000 n=10)
$ go run ./_video/sanoq           # 10 000 partiya, eng kattasi m, hours = 10 000: m, javob, firstTrue'dagi sinovlar
1000 1000 9
1000000 1000000 19
1000000000 1000000000 29
$ grep Hook natija/benchstat-hammasi.txt
Hook/impl=binary                    741.1µ ±  8%
Hook/impl=one                       25.09µ ±  7%
$ go run ./_video/shart           # Get'dagi shart: >= (xato) va > (toʻgʻri), t = 25 va t = 20
>= : 13500 12000
>  : 13500 13500
$ go run .                        # 875 (6 va 4 soat), 1011, 981: Get(olma, 25), Get(olma, 5), Get(oʻrik, 25)
12 25
12
"13500" ""
""
$ go run ./_video/nol             # keng tarqalgan xato: shartda k > 0 yoʻq
12
panic: runtime error: integer divide by zero
…
main.canMove(...)
…
exit status 2
```

- `_video/sanoq`: tekshirilgan barcha qiymatlarda shart false (javob = `n`): `⌊log₂(n+1)⌋` chaqiruv.
  Koʻrsatilgan uch n uchun 9/19/29; umumiy yuqori chegara (`n > 0`) `⌊log₂ n⌋ + 1`.
- `_video/nol`: javob 12 boʻlganda `firstTrue` `f(0)`ni soʻramaydi; `[3 2]`, 10 soatda javob 1, `firstTrue` `h = 0`ni
  ham soʻraydi va `canMove` `(p + 0 - 1) / 0` ni hisoblaydi.
- `_video/shart`: narx aynan 20-daqiqada oʻzgargan. `>=` bilan birinchi rost — 20 ning oʻzi, `i-1` esa eski yozuv:
  oʻzgargan daqiqada kelgan buyurtmaga eski narx yoziladi.

## Oʻlchovlar

`bash olchov.sh 2` (10 aylanish, har aylanishda `KokoM`, `KokoN`, `Hook` bir martadan, `-count 1`, `-benchtime 0.5s`,
interleaved; bitta P-yadro `taskset -c 2`; har aylanishda sibling cpu3 dagi 5 % dan ortiq jarayonlar ham yoziladi).
Kirish: `n` ta partiya, har birida `1 … m` quti (qatʼiy seed), eng kattasi aynan `m`; `KokoM`da `hours = 2n`.

| oʻlchov | vaqt (2026-12-03) | loadavg | fayllar |
|---|---|---|---|
| 1 (videoda) | 13:06–13:10 | 3,4 oldin, 3,0 … 3,5, keyin 3,1; cpu3 boʻsh | `natija/` |
| 2 | 13:10–13:14 | 2,7 oldin, … , keyin 3,2; cpu3 boʻsh | `natija/2-aylanish/` |

Render navbati (`yt-queue`) ikkalasida `active` edi.

| daʼvo | fayl | 1-oʻlchov (mediana ± 95% ishonch oraligʻi) | 2-oʻlchov |
|---|---|---|---|
| m×2 → birma-bir ×2 (O(n·javob); bu kirishda javob m bilan oʻsadi, hours = 2n), n = 1000 (8000 bayt, L1) | `benchstat-kokom.txt`, `median.sh` | 1,87 … 2,04 | 1,88 … 2,09 |
| m×2 → binary + bitta shart (O(n log m)), m = 2¹⁰ … 2³⁰ | `median.sh` + eng kichik kvadratlar (oʻrtacha; alohida qadamlar +1,5 … +3,8 µs) | +2,55 µs har ikki barobarda | +2,87 µs |
| bitta `canMove`, n = 1000 (≈ `Hook/one` ÷ 10) | `benchstat-hammasi.txt` | 2,5 µs | 2,9 µs |
| n×2 → binary ×2, m = 2²⁰ | `KokoN` | 1,98 … 2,02 | 1,93 … 2,07 |
| m = 2¹⁶: birma-bir vs binary | `benchstat-kokom.txt` | 54,4 ms ± 12 % vs 41,8 µs ± 13 % (~1300×, p = 0,000) | 63,7 ms vs 47,1 µs (~1350×) |
| asl chegara: 10⁴ partiya, eng kattasi 10⁹, binary | `Hook/impl=binary` | 0,74 ms ± 8 % | 0,84 ms ± 10 % |
| asl chegara: birma-bir (ishga tushirilmadi, **hisob**) | 10⁹ × `Hook/impl=one` | 10⁹ × 25,1 µs ≈ 7,0 soat | 10⁹ × 29,2 µs ≈ 8,1 soat; `hook-k/` (k 1 … 10⁹ boʻylab, yuklama ~5): 31,3 µs ≈ 8,7 soat |
| shart chaqiruvlari (deterministik) | `_video/sanoq` | m = 10³ / 10⁶ / 10⁹ → 9 / 19 / 29 (birma-bir: m) | — |

`natija/hook-k/` (13:37–13:38, loadavg 5,1 → 5,4, kompilyatsiyalar fonda; 10 aylanish, `taskset -c 2`): `Hook/impl=one` k ni 1 … 10⁹ boʻylab sochib — 31,3 µs ± 9 %,
binary 906 µs ± 8 %; binary ÷ one = 29,0 (1-oʻlchovda 29,5): k qiymati bitta chaqiruv narxini oʻzgartirmaydi.

Ikkinchi oʻlchovda hamma vaqtlar ~10–15 % uzunroq (mashina oʻsha, yuklama oʻxshash), nisbatlar oʻzgarmagan. Hamma
narx ± 6 … 23 %; shuning uchun videoda sonlar «atrofida» va oraliq bilan aytiladi.

Ish olib tashlanmaganini tekshirish: ikkala versiya `b.Loop` ichida funksiya qiymati orqali chaqiriladi, natija
`b.Loop` tomonidan tirik saqlanadi (`go doc testing.B.Loop`); kirishlar `b.Loop`dan oldin yasaladi. Birma-bir vaqti
`m` bilan aniq ikki barobar oʻsishi ham ish bajarilayotganini koʻrsatadi.

## Qayerda yashaydi

- [`go/token.searchInts`, `src/go/token/position.go` L608–L629 (go1.27.4)](https://github.com/golang/go/blob/go1.27.4/src/go/token/position.go#L608-L629):
  izohda `return sort.Search(len(a), func(i int) bool { return a[i] > x }) - 1` — aynan bizning `Get`; sikl 2011 yilda
  gofmt tezligi uchun qoʻlda ochib yozilgan (izohdagi TODO: kompilyator yetishganda olib tashlash). Uni [`unpack` (L339–L344)](https://github.com/golang/go/blob/go1.27.4/src/go/token/position.go#L339-L344)
  chaqiradi: `f.lines` (L111: har qator boshlanadigan bayt offset'i) ichida offset'dan katta boʻlmagan oxirgi qator
  boshi → `line, column = i+1, offset-f.lines[i]+1`. gofmt va go vet `go/token`ni ishlatadi (`go list -deps cmd/gofmt
  cmd/vet`): ular chiqaradigan `fayl:qator:ustun` shu yerdan.
- [`time.(*Location).lookup`, `src/time/zoneinfo.go` L184](https://github.com/golang/go/blob/go1.27.4/src/time/zoneinfo.go#L184):
  `// Binary search for entry with largest time <= sec.` — `sec` paytda amaldagi vaqt zonasi (981 ning oʻzi).

## Vazifa

[`TASK.md`](TASK.md): LeetCode 2187 (kuryerlar uchun eng kam vaqt), `minimumTime` ichida `firstTrue`.
`go test -timeout 10s .` oʻtguncha. Javob: [`solution/`](solution/).

## Manbalar

- LeetCode: [875](https://leetcode.com/problems/koko-eating-bananas/), [1011](https://leetcode.com/problems/capacity-to-ship-packages-within-d-days/),
  [981](https://leetcode.com/problems/time-based-key-value-store/), [2187](https://leetcode.com/problems/minimum-time-to-complete-trips/)
  (bepul; masala matni nusxalanmagan, oʻz soʻzlarimiz va misollarimiz).
- [pkg.go.dev: sort.Search](https://pkg.go.dev/sort#Search), [slices.Max, slices.Min](https://pkg.go.dev/slices),
  [go/token](https://pkg.go.dev/go/token), Go spec: [Arithmetic operators](https://go.dev/ref/spec#Arithmetic_operators)
  (butun boʻlish nolga qarab yaxlitlaydi; nolga boʻlish — run-time panic), [Logical operators](https://go.dev/ref/spec#Logical_operators)
  (`&&` oʻng tomonini shartli hisoblaydi).
- benchstat: `golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`.
