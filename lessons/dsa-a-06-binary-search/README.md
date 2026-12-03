# DSA-A.06 · Invariant va binary search: `sort.Search` kodidan oʻrganamiz

Kurs: **DSA + LeetCode (Go'da)** · dars 7 · video: YouTube'dagi "Golang DSA #7" (kanaldagi "DSA + LeetCode" playlist'i) ·
yozma dars: [haywan.uz/lab/youtube/dsa#dsa-a-06](https://haywan.uz/lab/youtube/dsa#dsa-a-06)

> **Go versiyasi.** Go 1.27 (`go.mod`: `go 1.27`, oldingi DSA papkalaridagidek; oʻlchovlar `GOTOOLCHAIN=go1.27.4`).
> `slices.BinarySearch` Go 1.21'da qoʻshilgan; `for b.Loop()` Go 1.24'da.

Oldingi DSA darsi: [`dsa-b-02-two-pointers`](../dsa-b-02-two-pointers) (ikki indeks, Two Sum II) · keyingi: `dsa-b-03`
(javob boʻyicha binary search).
Kerakli Go darslari: [`gb-1-03-pul-tiyinda`](../gb-1-03-pul-tiyinda) (int oʻlchami, `int32` overflow, two's complement),
[`gb-1-06-for-sikl`](../gb-1-06-for-sikl) (`for`), [`gb-2-09-defer-panic`](../gb-2-09-defer-panic) (`panic`,
`exit status 2`), [`gb-3-04-generics`](../gb-3-04-generics) (generics, `func(T) bool`),
[`gb-3-05-iterator`](../gb-3-05-iterator) (`slices` paketi), [`gb-6-01-middleware`](../gb-6-01-middleware) (closure).
Oʻlchash va tekshirish: [`dsa-a-02-two-sum`](../dsa-a-02-two-sum) (benchmark, `benchstat`),
[`dsa-a-03-contains-duplicate`](../dsa-a-03-contains-duplicate) (O-notatsiya, `log₂`, doubling),
[`dsa-a-01-kesh`](../dsa-a-01-kesh) (L2/L3 kesh), [`dsa-a-07-longest-consecutive`](../dsa-a-07-longest-consecutive)
(oracle, `stress`, `JADVAL.md`).

**Bu darsdan keyin:** binary search'ni sikl invariantidan keltirib chiqarasiz va ±1 xatosiz yozasiz; standart
kutubxonadagi `sort.Search` va `slices.BinarySearch` manbasini oʻqiy olasiz; oʻrtani `(i+j)/2` bilan hisoblash qachon
real xato ekanini bilasiz.

**Bitta gʻoya:** binary search — bitta invariantni (`nums[i-1] < target`, `nums[j] >= target`) har qadamda saqlab,
koʻrilmagan oraliq `[i, j)`ni yarmiga qisqartirish; sikl tugaganda invariantning oʻzi javobni aytadi: `i` — target'dan
kichik boʻlmagan birinchi joy (lower bound).

## Masalalar (oʻz soʻzlarimiz bilan)

**Asl masalalar** (bepul): [LeetCode 704. Binary Search](https://leetcode.com/problems/binary-search/) ·
[LeetCode 35. Search Insert Position](https://leetcode.com/problems/search-insert-position/). Imzolar asl masaladagidek.

- **704 (`search`).** `nums` — oʻsish tartibidagi, takrorsiz narxlar (soʻmda). `target` qaysi indeksda? Yoʻq boʻlsa, `-1`.
  `[1200 2500 3100 4000 5200 6400 7700]`: `5200 → 4`, `3000 → -1`.
- **35 (`searchInsert`).** `target` bor boʻlsa uning indeksi, yoʻq boʻlsa tartib buzilmasligi uchun u qoʻyiladigan joy:
  `4500 → 4` (5200 dan oldin), `9000 → 7` (`len(nums)`).
- Asl masalalarda `n ≤ 10⁴`, qiymatlar takrorsiz, saralangan va O(log n) vaqt talab qilinadi (shartlarni havoladan
  oʻqing; biz nusxa olmaymiz).

### Qanday taniladi

- `n ≤ 10⁴` va bitta soʻrov boʻlsa, chiziqli qidiruv ham yetadi: bu noutbukda n = 8192 … 16 384 da bitta qidiruv
  1,1–2,3 µs (`natija/`, ikkala oʻlchov).
- Binary search'ni chaqiradigan signallar: **saralangan** maʼlumot + savol «birinchi qaysi joyda … boʻladi?» (birinchi
  `>= target`, birinchi `> target`); soʻrovlar koʻp yoki n katta; vazifa matnida O(log n); umumiy holda — monoton shart:
  `false … false true … true` (`sort.Search` aynan shuni qidiradi).
- Jadval: [`JADVAL.md`](JADVAL.md) (DSA-A.07 dan; bu dars qatori qoʻshildi).

## Papka

| Fayl | Nima |
|---|---|
| `search.go` | `search` (704), `searchInsert` (35), `lowerBound` — invariant izohda; videoning oxiridagi holat (`int(uint(i+j) >> 1)`) |
| `oracle.go` | sekin, lekin aniq versiyalar: `searchLinear`, `lowerBoundLinear`, `searchRangeLinear` (vazifa oracle'i) |
| `searchrange.go` | **vazifa**: `firstTrue` (oʻz `sort.Search`ingiz) hozir `n`, `searchRange` (LeetCode 34) hozir `[-1 -1]` qaytaradi |
| `main.go` | `go run .` — videodagi misollar |
| `tekshiruv_test.go` | tekshiruv: misollar, chekka holatlar, `stress.Check` oracle bilan; vaqt yoʻq |
| `bench_test.go` | videodagi oʻlchovlar (`BenchmarkMillion`, `BenchmarkDoubling`); tekshiruvga kirmaydi |
| `olchov.sh`, `natija/` | oʻlchovlarni qayta ishga tushirish va xom natijalar (`muhit.txt`, `million.txt`, `doubling.txt`, `benchstat-*.txt`, `median.sh`, `qiyalik.sh`, `2-aylanish/`, `eski-1024/`, `ekran/video.txt`) |
| `_video/` | videoning alohida dasturlari: `stdlib`, `sanoq`, `int32`, `toshish`, `osilish` |
| `stress/` | DSA-A.07 dagi `stress.Check` (koʻchirma) |
| `solution/` | vazifa javobi (oʻz `go.mod`i bilan) |

`bigo/` (DSA-A.03) bu yerda ishlatilmaydi: u vaqtni millisekundda uch xona bilan chiqaradi, binary search'ning bitta
chaqiruvi esa 20–800 ns. Doubling shu sababli `go test -bench` sub-benchmark'lari (`n=1024 … 16777216`) bilan
oʻlchanadi; usul oʻsha: har n uchun 10 oʻlchov medianasi va qoʻshni n'lar nisbati (`natija/median.sh`).

## Videodagi buyruqlar va natijalari

Hammasi shu papkada, `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` (xom: `natija/ekran/video.txt`).

```
$ go run .
4 -1
4 7
$ go test -run TestSearch .
ok  	dsa	0.003s
$ go run ./_video/stdlib            # slices.BinarySearch(prices, 5200), (…, 4500), sort.Search(len(prices), prices[i] >= 4500)
4 true
4 false
4
$ benchstat -col /impl natija/million.txt   # sarlavha qisqartirildi
        │     linear      │                binary                │
        │     sec/op      │    sec/op     vs base                │
Million   166706.0n ± 11%   252.6n ± 12%  -99.85% (p=0.000 n=10)
$ grep -m 1 '^1024' natija/benchstat-doubling.txt
1024         147.95n ±  5%   50.47n ± 13%  -65.89% (p=0.000 n=10)
$ go run ./_video/sanoq             # sort.Search(n, …) shartini necha marta chaqiradi (oxirgi sonni qidiradi)
1000 10
30000 15
1000000 20
1000000000 30
$ go run ./_video/int32             # (i+j)/2 va int32(uint32(i+j) >> 1), i = 1,5·10⁹, j = 2·10⁹
-397483648
1750000000
$ go run ./_video/toshish           # 0 … math.MaxInt oraligʻida x >= 7·10¹⁸ birinchi x: (i+j)/2 vs sort.Search
0 9223372036854775807 4611686018427387903
4611686018427387904 9223372036854775807 -2305843009213693952
million qadam: tugamadi
7000000000000000000
$ go run ./_video/osilish           # keng tarqalgan xato: i <= j bilan [i, j) yangilanishlari
ming qadam: tugamadi, i = 4 j = 4
panic: runtime error: index out of range [7] with length 7
…
exit status 2
```

- `int32`: `1 500 000 000 + 2 000 000 000 = 3 500 000 000` `int32`ga sigʻmaydi (eng kattasi 2 147 483 647):
  `3 500 000 000 − 2³² = −794 967 296`, ikkiga boʻlinsa `−397 483 648`. Oʻsha 32 bit `uint32` sifatida aynan
  3 500 000 000; `>> 1` bitlarni bitta oʻngga suradi (= ikkiga boʻlish, qoldiq tashlanadi) va natija `int32`ga sigʻadi.
- **64 bitda nima real.** `make` bilan olingan `[]int` slice'ida `i+j` toshmaydi:
  linux/amd64'da `make` slice xotirasini `maxAlloc = 2⁴⁸` bayt bilan cheklaydi (`runtime/slice.go` L104,
  `malloc.go` L213–L220; foydalanuvchi adres maydoni esa 47 bit, `malloc.go` L180), `[]int` da `len ≤ 2⁴⁵`, demak
  `i + j < 2⁴⁶`, `int` esa `2⁶³ − 1` gacha. Istisno: nol oʻlchamli element (`make([]struct{}, math.MaxInt)` — 0 bayt,
  tekshiruvdan oʻtadi) yoki `unsafe.Slice`; u yerda `(i+j)/2` haqiqatan manfiy chiqadi. Lekin
  `sort.Search(n, f)`ning `n`i slice uzunligi emas, istalgan manfiy boʻlmagan `int`: «javob boʻyicha» qidiruvda (keyingi dars, DSA-B.03)
  oraliq `0 … math.MaxInt` boʻlishi mumkin. `toshish` shuni koʻrsatadi: `(i+j)/2` bilan ikkinchi qadamda `h` manfiy
  boʻladi, `i` orqaga qaytadi va sikl hech qachon tugamaydi (biz million qadamda toʻxtatamiz); `sort.Search` 63 qadamda
  toʻgʻri javob beradi. Boshqa toʻgʻri yozuv: `h := i + (j-i)/2` (`0 ≤ j−i`, ayirma toshmaydi).
- `osilish`: yopiq oraliq sharti `i <= j` yarim ochiq yangilanish `j = h` bilan aralashgan (yopiq oraliqda `j = h − 1`
  boʻlardi). `5200` da `i = j = 4` boʻlganda `h = 4`, `nums[4] >= target` → `j = h = 4`: `j − i` kamaymaydi
  (dastur ming qadamda toʻxtatadi). `9000` da `i` `7` ga yetadi, `h = 7`, `nums[7]` slice'dan tashqarida: panic.

## Oʻlchovlar

`bash olchov.sh 6` (10 aylanish, har aylanishda `Million` va `Doubling` bir martadan, `-count 1`, interleaved; bitta
P-yadro `taskset -c 6`; har aylanishda sibling cpu7 dagi 5 % dan ortiq jarayonlar ham yoziladi). Qidiruv qiymatlari:
2²⁰ ta, qatʼiy seed bilan tasodifiy, hammasi slice ichida (`bench_test.go`, `pool`).

| oʻlchov | vaqt (2026-12-03) | loadavg | fayllar |
|---|---|---|---|
| 1 (videoda) | 12:29–12:38 | 4,6 oldin, 3,7 … 4,6, keyin 4,2; cpu7 boʻsh | `natija/` |
| 2 | 12:23–12:29 | 11,6 oldin, 4,8 … 14,9, keyin 4,6 | `natija/2-aylanish/` |

Render navbati (`yt-queue`) ikkalasida `active` edi.

| daʼvo | fayl | 1-oʻlchov (mediana ± medianing aniqligi) | 2-oʻlchov |
|---|---|---|---|
| n = 2²⁰, tasodifiy target: chiziqli vs binary | `benchstat-million.txt` | 166,7 µs ± 11 % vs 252,6 ns ± 12 % (p = 0,000), ~660×; juft nisbatlar 626 … 683× | 184,3 µs ± 69 % vs 244,2 ns ± 43 %; juft 697 … 1416× (juft nisbatlar medianasi ~755; medianalar nisbati ~755) |
| toʻliq qidiruv, n = 1024 | `benchstat-doubling.txt` (1-qator) | binary 50,5 ns, 10–11 shart chaqiruvi; chiziqli 148 ns, oʻrtacha 512,5 tekshiruv | binary 51,1 ns; chiziqli 160 ns |
| chiziqli: n×2 → ×2 (O(n)) | `doubling.txt` (`bash natija/median.sh`) | 1,90 … 2,28 (2,28 — n = 2²⁰ da) | 1,88 … 2,36 |
| binary: n×2 → eng koʻp qadam chegarasi +1 (O(log n)), n = 2¹⁰ … 2¹⁶ | `bash natija/qiyalik.sh` | +7,6 ns har ikki barobarda | +8,5 ns |
| binary: n ≥ 2¹⁸ (slice L2 dan katta) | `doubling.txt` | +25 … +138 ns har ikki barobarda | +21 … +130 ns |
| n > 0: qadamlar soni ≤ ⌊log₂ n⌋ + 1; n = 0: 0 | `_video/sanoq` (deterministik) | 10³ → 10, 3·10⁴ → 15, 10⁶ → 20, 10⁹ → 30 | — |

Mavjud target teng ehtimolda tanlansa, n = 2²⁰ da chiziqli oʻrtacha 524 288,5 tekshiruv, binary 20–21 shart
chaqiruvi (~20 oʻrtacha) talab qiladi; `search` oxirida yana tenglik tekshiruvi bor. Sanoq nisbati taxminan 26 000,
vaqt medianalari nisbati ~660 va ~755. Juft nisbatlar medianasi mos ravishda 657,2 va 755,2; medianalar nisbati
660,1 va 754,9 — bular boshqa statistikalar. n = 1024 da binary vaqtini ~10 chaqiruvga boʻlish ~5 ns beradi,
lekin bu wrapper va benchmark xarajatlarini ham oʻz ichiga oladi; alohida qadam narxi oʻlchanmagan.
Kichik n uchun qiyalik ~8 ns, n ≥ 2¹⁸ da qoʻshilish +21…138 ns: maksimum 7,6 ns qiyalikdan ~18 barobar katta.
L2/L3 belgisi faqat narx slice'i baytlarini hisoblaydi; target pool yana 8 MiB. Xotira taʼsiri mumkin, lekin kesh,
TLB, tarmoqlanish va boshqa jarayonlar taʼsiri ajratilmadi. Chiziqli nisbatning n = 2²⁰ da 2 dan kattaligi ikkala
oʻlchovda bor, sababi oʻlchanmadi.

**Eski oʻlchovlar** (`natija/eski-1024/`, 09:38–12:22): oʻsha benchmark, lekin 1024 ta qidiruv qiymati aylanib
takrorlangan. Expert tanqidchi koʻrsatdi: bunday sikl protsessorga yoʻllarni qisman yodlab olishga imkon beradi va
ishchi toʻplamni kichraytiradi. Haqiqatan, n = 1024 da binary 26–36 ns chiqqan (2²⁰ ta qiymat bilan 50 ns). Nisbatlar
840–1225× edi. Video yangi usuldagi raqamlarni ishlatadi; eskilari solishtirish uchun qoldi.

Ish olib tashlanmaganini tekshirish: `go tool objdump -s 'BenchmarkMillion.func1$'` — `b.Loop` ichida qidiruv
funksiyasi funksiya qiymati orqali `CALL R8` bilan chaqiriladi (ikkala versiyada bir xil), natija `b.Loop` tomonidan
tirik saqlanadi (`go doc testing.B.Loop`). Kirish va qidiruv qiymatlari `b.Loop`dan oldin yasaladi.

## Qayerda yashaydi

- [`sort.Search`, `src/sort/search.go` L58–L73 (go1.27.4)](https://github.com/golang/go/blob/go1.27.4/src/sort/search.go#L58-L73):
  izohlarda aynan invariant: `// Define f(-1) == false and f(n) == true.`, `// Invariant: f(i-1) == false, f(j) == true.`,
  har yangilanishda `// preserves …`; oʻrta `h := int(uint(i+j) >> 1) // avoid overflow when computing h`.
- [`slices.BinarySearch`, `src/slices/sort.go` L126–L143](https://github.com/golang/go/blob/go1.27.4/src/slices/sort.go#L126-L143):
  `// Invariant: x[i-1] < target, x[j] >= target.` — bizning `lowerBound`; `(indeks, topildimi)` qaytaradi; hujjati
  (L122–L125) «earliest position» deydi: takrorlarda birinchisi.
- [`runtime/slice.go` L102–L104](https://github.com/golang/go/blob/go1.27.4/src/runtime/slice.go#L102-L104)
  (`makeslice`: `mem > maxAlloc` → panic) va [`runtime/malloc.go` L213–L220](https://github.com/golang/go/blob/go1.27.4/src/runtime/malloc.go#L213-L220)
  (`heapAddrBits`, linux/amd64'da 48; `maxAlloc`).

## Vazifa

[`TASK.md`](TASK.md), ikki qism: (1) `firstTrue(n, f)` — oʻz `sort.Search`ingiz; test `f` chaqiruvlarini sanaydi
(`≤ ⌊log₂ n⌋ + 1`, `n = math.MaxInt` da ham) va `f` oraliqdan tashqarida chaqirilmasligini tekshiradi; (2) LeetCode 34
(Find First and Last Position of Element in Sorted Array) — takrorli saralangan narxlarda narxning birinchi va oxirgi
indeksi. `go test -timeout 10s .` oʻtguncha. Javob: [`solution/`](solution/).

## Manbalar

- Go spec: [Arithmetic operators](https://go.dev/ref/spec#Arithmetic_operators) (`>>`, integer overflow),
  [Integer overflow](https://go.dev/ref/spec#Integer_overflow), [Conversions](https://go.dev/ref/spec#Conversions),
  [Numeric types](https://go.dev/ref/spec#Numeric_types) (`uint` — `int` bilan bir xil oʻlcham).
- [pkg.go.dev: sort.Search](https://pkg.go.dev/sort#Search), [slices.BinarySearch](https://pkg.go.dev/slices#BinarySearch),
  [cmp.Ordered, cmp.Less](https://pkg.go.dev/cmp).
- Sikl invarianti: Cormen, Leiserson, Rivest, Stein, *Introduction to Algorithms*, 4-nashr, §2.1 (initialization,
  maintenance, termination); Bentley, *Programming Pearls*, 2-nashr, 4-bob (binary search'ni invariant bilan isbotlash).
- J. Bloch, «Extra, Extra — Read All About It: Nearly All Binary Searches and Mergesorts are Broken» (Google Research
  blog, 2006): `(low + high) / 2` toshishi katta massivlarda topilgan xato.
- LeetCode: [704](https://leetcode.com/problems/binary-search/), [35](https://leetcode.com/problems/search-insert-position/),
  [34](https://leetcode.com/problems/find-first-and-last-position-of-element-in-sorted-array/) (bepul; masala matni
  nusxalanmagan, oʻz soʻzlarimiz va misollarimiz).
- benchstat: `golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`.
