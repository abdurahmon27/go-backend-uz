# DSA-A.01 · RAM modeli va haqiqiy protsessor: cache qanchalik muhim (LeetCode 867)

Kurs: **DSA + LeetCode (Go'da)** · video: YouTube'dagi "Golang DSA #3" (kanaldagi "DSA + LeetCode" playlist'i) · yozma dars:
[haywan.uz/lab/youtube/dsa#dsa-a-01](https://haywan.uz/lab/youtube/dsa#dsa-a-01)

> **Go versiyasi.** Papka Go 1.27 bilan yozilgan (`go.mod`: `go 1.27`). Sizda eskiroq Go boʻlsa, `go test` birinchi marta
> kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`). `GOTOOLCHAIN=local` qoʻygan boʻlsangiz, Go'ni go.dev/dl'dan
> yangilang.

Oldingi DSA darsi: [`dsa-a-03-contains-duplicate`](../dsa-a-03-contains-duplicate) (Big-O va doubling) · keyingi DSA darsi:
`dsa-a-07` (cheklovdan yondashuvgacha: brute force oracle, stress test, fuzz). Kerakli Go darslari:
[`dsa-a-02-two-sum`](../dsa-a-02-two-sum) (benchmark, `b.Loop`, `b.Run`, `benchstat`, `taskset`),
GB-2.01 slice (elementlar bitta massivda), GB-2.03 struct, GB-2.04 pointer (kanaldagi "Go backend" playlist'i).

**Bu darsdan keyin:** sikl xotirani qaysi tartibda yurishiga qarab uning narxini oldindan aytasiz va benchmark bilan
tekshirasiz: bir xil O(n) ish ketma-ket, aralash tartibda va zanjir boʻylab bitta elementga ⅓ ns dan 100+ ns gacha vaqt
oladi; ikki oʻlchovli `[][]int` jadvalni transpose qilish nusxalashdan nega oʻn barobardan koʻp sekin ekanini bilasiz.

## Masala (bizning soʻzlarimiz bilan)

Asl masala: [LeetCode 867. Transpose Matrix](https://leetcode.com/problems/transpose-matrix/) (bepul).

Savdo jadvalida har qator bitta mahsulot, har ustun bitta kun, qiymat — sotilgan dona. Hisobot kunlar boʻyicha kerak:
`m×n` jadvaldan `n×m` jadval, `i`-qator `j`-ustundagi son `j`-qator `i`-ustunga oʻtadi. `[[5 0 2] [1 4 0]]` (olma, non ×
3 kun) → `[[5 1] [0 4] [2 0]]`. Asl masalada `m, n ≤ 1000`, `m·n ≤ 10⁵`: har elementni bir marta yozish shart, shuning
uchun O(m·n) dan tezi yoʻq. Qoladigan yagona tanlov — **sikl tartibi**, va u tezlikni oʻn barobardan koʻproq oʻzgartiradi.

Vazifa: [TASK.md](TASK.md) (`transpose` istalgan m×n uchun; 🟡 bloklab), tekshirish `go test .`.

## Papka

| Fayl | Nima |
|---|---|
| `transpose.go` | videodagi `nusxa`, `qatorlab`, `ustunlab` (n×n, natija jadvali tayyor) + vazifa uchun boʻsh `transpose`, `transposeBlok` |
| `bench_test.go` | `BenchmarkTranspose`: uch usul, n = 64 … 4096; hech qachon yiqilmaydi, vazifa tekshiruviga kirmaydi |
| `tekshiruv_test.go` | vazifani tekshiradi (`go test .`); oʻzgartirmang |
| `kesh/` | 1-oʻlchovli tajriba: `Ketma`, `Aralash`, `Zanjir`, `TartibliZanjir`, `Qadam`, pointer'li `Royxat` + benchmark'lar |
| `jadval/` | `go test -bench` natijasini jadval va grafikka aylantiruvchi dastur (`go run ./jadval -h`) |
| `olchov.sh` | videodagi hamma oʻlchov: 10 aylana, navbat bilan, `taskset -c 2` |
| `natija/` | xom natijalar: `kesh.txt`, `qadam.txt`, `royxat.txt`, `transpose.txt`, `blok.txt`, `ikki-darajasi.txt`, `benchstat.txt` (hamma solishtirishlar), `muhit.txt` (mashina va yuklama); `pilot-go1.26.8/` — 2026-11-26 dagi eski oʻlchov, go1.26.8, eski papka nomi bilan (sys-11-latency unga havola qiladi) |
| `solution/` | javob: `transpose.go` (+ xuddi shu testlar va `BenchmarkBlok`) |

## Mashina va shovqin

- go version go1.27.4 linux/amd64
- 12th Gen Intel(R) Core(TM) i5-12450H
- pin: taskset -c 2
- boshlandi:  2026-12-01T11:00:50+05:00, load 12.97; tugadi: load 3.71; load average (1 daqiqa) aylanalar boʻyicha: 12.97, 9.50, 7.33, 5.54, 4.86, 6.28, 4.20, 3.84, 5.09, 5.13, 3.71
- yt-queue: active (butun oʻlchov davomida)
- toʻliq jurnal: `natija/muhit.txt`

Hamma oʻlchov bitta unumdor (P) yadroga bogʻlangan (`taskset -c 2`, DSA-A.02). Mashinada shu paytda video render navbati
(`yt-queue`) va boshqa benchmark'lar ham ishladi, navbat toʻxtatilmadi. Shuning uchun har oʻlcham 10 marta, **navbat bilan**
(`-count 1` × 10 aylana: bitta shovqinli daqiqa bitta oʻlchamning hamma natijasini buzmaydi) oʻlchandi va **mediana**
olindi. Tarqoqlik (`go run ./jadval -tarqoq < natija/kesh.txt`, IQR/mediana va (max−min)/mediana):

```
tarqoqlik, 10 o'lchov: IQR/median · (max-min)/median
ketma    IQR  8.9% (eng ko'pi 16.7%) · max-min 20.2% ( 39.0%)
aralash  IQR 10.0% (eng ko'pi 31.2%) · max-min 56.9% ( 84.4%)
zanjir   IQR 12.0% (eng ko'pi 36.6%) · max-min 52.1% (746.2%)
t.zanjir IQR  9.3% (eng ko'pi 14.9%) · max-min 24.2% (100.0%)
```

Sizning kompyuteringizda raqamlar boshqacha boʻladi; shakli (zinapoya, nisbatlar) bir xil chiqishi kerak.

## Videodagi buyruqlar va natijalari (go1.27.4 linux/amd64, i5-12450H)

Keshlar (Linux sysfs'dan):

```
$ go run ./jadval -kesh
12th Gen Intel(R) Core(TM) i5-12450H
cpu2 (P): L1d 48K · L2 1280K · L3 12M · cache line 64 bayt
cpu8 (E): L1d 32K · L2 2M · L3 12M · cache line 64 bayt
```

Toʻliq oʻlchov (~20 daqiqa): `./olchov.sh`. Bittasi: `taskset -c 2 go test -run '^$' -bench 'Ketma|Aralash|Zanjir' -count 1 ./kesh`.

Har kesh qavati ichidagi oʻlchamlar, bitta element (ns), 10 oʻlchov mediani; `slice` = 8·n bayt:

```
$ go run ./jadval -daraja < natija/kesh.txt
qayer slice           ketma    aralash     zanjir
L1    8K…32K      0.29…0.30  0.35…0.37        1.5
L2    64K…1M      0.29…0.31  0.38…0.71    2.5…7.4
L3    2M…8M       0.30…0.44    1.1…3.3      16…76
DRAM  16M…512M    0.53…0.55    5.1…9.8     98…140
```

Doubling (DSA-A.03): vaqt nisbati T(n)/T(n/2). Chiziqli kodda 2, kesh chegarasidan oʻtishda 2 dan katta:

```
$ go run ./jadval -nisbat Zanjir < natija/kesh.txt
zanjir: n, slice, ns/element, vaqt ÷ oldingi qatordagi vaqt
2^10      8K    1.5
2^11     16K    1.5   1.9
2^12     32K    1.5   2.1
2^13     64K    2.5   3.3
2^14    128K    3.7   3.0
2^15    256K    4.0   2.2
2^16    512K    4.9   2.4
2^17      1M    7.4   3.0
2^18      2M     16   4.3
2^19      4M     40   5.0
2^20      8M     76   3.8
2^21     16M     98   2.6
2^22     32M    104   2.1
2^23     64M    107   2.1
2^24    128M    110   2.1
2^25    256M    118   2.1
2^26    512M    140   2.4
```

2×2: prefetcher'ga tartib kerak, parallel kutishga — mustaqil oʻqishlar:

```
$ go run ./jadval -ikki < natija/kesh.txt
n = 2^26 (512M), ns/element    mustaqil   zanjir
ketma-ket tartib                0.54      1.7
aralash tartib                   9.8      140
```

Kichik va katta slice (videodagi "keng tarqalgan xato"):

```
$ go run ./jadval -n 1024 < natija/kesh.txt
n = 2^10, slice 8K, 10 o'lchov mediani
ketma      302 ns   0.29 ns/el     1×
aralash    383 ns   0.37 ns/el     1×
zanjir     1.6 µs    1.5 ns/el     5×
$ go run ./jadval -n 16777216 < natija/kesh.txt
n = 2^24, slice 128M, 10 o'lchov mediani
ketma      9.2 ms   0.55 ns/el     1×
aralash    143 ms    8.5 ns/el    16×
zanjir      1.9 s    110 ns/el   200×
```

Har 8-element (oraliq savol; `k` — qadam):

```
$ go run ./jadval -median < natija/qadam.txt
Qadam/n=2^12/k=1  1.6 µs  [1.3 µs … 2.0 µs]
Qadam/n=2^12/k=8  210 ns  [171 ns … 274 ns]
Qadam/n=2^24/k=1   10 ms  [9.2 ms … 12 ms]
Qadam/n=2^24/k=8  6.5 ms  [6.1 ms … 7.8 ms]
```

Pointer'li roʻyxat (`kesh/royxat.go`): `yangi` — tugunlar birin-ketin `&Tugun{}` bilan yaratilgan va shu tartibda bogʻlangan;
`sochilgan` — xuddi shunday yaratilgan tugunlar, lekin aralash tartibda bogʻlangan (uzoq ishlagan dasturda qoʻshish va
oʻchirishdan keyingi holat); `slice` — oʻsha sonlar `[]int64`da. `royxat.txt` sochilgan roʻyxat tuzilishi tuzatilgandan keyin
alohida oʻlchangan (10 × `-count 1`, `muhit.txt`dagi "royxat" qatorlari):

```
$ go test -run YonmaYon -v ./kesh
=== RUN   TestYonmaYon
    royxat_test.go:19: 1048576 tugun: 99.8% da keyingisi roppa-rosa +16 bayt
--- PASS: TestYonmaYon (0.04s)
PASS
ok  	dsa/kesh	0.047s
$ go run ./jadval -median < natija/royxat.txt
Royxat/yangi      1.8 ms  [1.7 ms … 1.8 ms]  1.7 ns/el
Royxat/sochilgan  101 ms  [100 ms … 109 ms]  97 ns/el
Royxat/slice      381 µs  [350 µs … 467 µs]  0.36 ns/el
```

Transpose (`nusxa`, `qatorlab`, `ustunlab`), bitta element (ns), 10 oʻlchov mediani:

```
Transpose/n=2^6/usul=nusxa  3.3 µs  [2.8 µs … 5.1 µs]  0.80 ns/el
Transpose/n=2^6/usul=qator  3.5 µs  [3.1 µs … 6.0 µs]  0.85 ns/el
Transpose/n=2^6/usul=ustun  3.4 µs  [3.0 µs … 5.9 µs]  0.83 ns/el
Transpose/n=2^7/usul=nusxa   12 µs  [9.7 µs … 18 µs]  0.70 ns/el
Transpose/n=2^7/usul=qator   40 µs  [34 µs … 44 µs]  2.5 ns/el
Transpose/n=2^7/usul=ustun   15 µs  [13 µs … 25 µs]  0.92 ns/el
Transpose/n=2^8/usul=nusxa   45 µs  [37 µs … 69 µs]  0.69 ns/el
Transpose/n=2^8/usul=qator  187 µs  [161 µs … 223 µs]  2.9 ns/el
Transpose/n=2^8/usul=ustun   66 µs  [57 µs … 76 µs]  1.0 ns/el
Transpose/n=2^9/usul=nusxa  181 µs  [149 µs … 203 µs]  0.69 ns/el
Transpose/n=2^9/usul=qator  1.0 ms  [869 µs … 1.2 ms]  3.8 ns/el
Transpose/n=2^9/usul=ustun  775 µs  [626 µs … 909 µs]  3.0 ns/el
Transpose/n=2^10/usul=nusxa  961 µs  [833 µs … 1.1 ms]  0.92 ns/el
Transpose/n=2^10/usul=qator  6.0 ms  [4.8 ms … 6.8 ms]  5.7 ns/el
Transpose/n=2^10/usul=ustun  5.2 ms  [4.3 ms … 5.9 ms]  5.0 ns/el
Transpose/n=2^11/usul=nusxa  4.2 ms  [3.7 ms … 5.3 ms]  0.99 ns/el
Transpose/n=2^11/usul=qator   40 ms  [38 ms … 43 ms]  9.4 ns/el
Transpose/n=2^11/usul=ustun   39 ms  [37 ms … 41 ms]  9.4 ns/el
Transpose/n=2^12/usul=nusxa   17 ms  [15 ms … 21 ms]  0.99 ns/el
Transpose/n=2^12/usul=qator  217 ms  [206 ms … 254 ms]  13 ns/el
Transpose/n=2^12/usul=ustun  200 ms  [189 ms … 218 ms]  12 ns/el
```

`qatorlab` va `ustunlab` farqi `benchstat` bilan (`-col /usul` — usul nomi boʻyicha ustunlarga ajratadi; `-filter` nusxani
chiqarib tashlaydi):

```
$ benchstat -col /usul -filter '/usul:(qator OR ustun)' natija/transpose.txt
# benchstat golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c, go1.27.4

$ benchstat -col /usul -filter '/usul:(qator OR ustun)' natija/transpose.txt
goos: linux
goarch: amd64
pkg: dsa
cpu: 12th Gen Intel(R) Core(TM) i5-12450H
                 │     qator     │                ustun                 │
                 │    sec/op     │    sec/op     vs base                │
Transpose/n=64      3.464µ ± 11%   3.389µ ± 14%        ~ (p=0.481 n=10)
Transpose/n=128     40.21µ ± 13%   15.00µ ± 14%  -62.69% (p=0.000 n=10)
Transpose/n=256    187.31µ ± 12%   66.49µ ± 10%  -64.50% (p=0.000 n=10)
Transpose/n=512    1008.5µ ± 11%   775.1µ ± 10%  -23.14% (p=0.000 n=10)
Transpose/n=1024    5.953m ± 11%   5.204m ± 11%  -12.57% (p=0.011 n=10)
Transpose/n=2048    39.57m ±  7%   39.38m ±  5%        ~ (p=0.353 n=10)
Transpose/n=4096    217.2m ±  5%   200.2m ±  5%   -7.85% (p=0.001 n=10)
geomean             1.043m         727.2µ        -30.31%

                 │     qator     │                 ustun                 │
                 │    sec/el     │    sec/el      vs base                │
Transpose/n=64     0.8456n ± 11%   0.8274n ± 14%        ~ (p=0.481 n=10)
Transpose/n=128    2.4540n ± 13%   0.9156n ± 14%  -62.69% (p=0.000 n=10)
Transpose/n=256     2.858n ± 12%    1.014n ± 10%  -64.50% (p=0.000 n=10)
Transpose/n=512     3.847n ± 11%    2.957n ± 10%  -23.15% (p=0.000 n=10)
Transpose/n=1024    5.677n ± 11%    4.963n ± 11%  -12.57% (p=0.011 n=10)
Transpose/n=2048    9.436n ±  7%    9.389n ±  5%        ~ (p=0.353 n=10)
Transpose/n=4096    12.95n ±  5%    11.94n ±  5%   -7.84% (p=0.001 n=10)
geomean             3.980n          2.774n        -30.31%

$ benchstat -col .name -filter '/n:(1024 OR 16777216 OR 67108864)' natija/kesh.txt
goos: linux
goarch: amd64
pkg: dsa/kesh
cpu: 12th Gen Intel(R) Core(TM) i5-12450H
             │    Ketma    │                 Aralash                  │                TZanjir                 │                   Zanjir                   │
             │   sec/op    │     sec/op      vs base                  │    sec/op      vs base                 │     sec/op       vs base                   │
*/n=1024       301.8n ± 8%     382.9n ± 13%    +26.87% (p=0.000 n=10)   1516.0n ±  8%  +402.32% (p=0.000 n=10)     1551.5n ± 15%    +414.08% (p=0.000 n=10)
*/n=16777216   9.236m ± 8%   143.315m ±  6%  +1451.77% (p=0.000 n=10)   27.277m ±  8%  +195.34% (p=0.000 n=10)   1850.841m ± 13%  +19940.30% (p=0.000 n=10)
*/n=67108864   36.44m ± 8%    655.07m ±  7%  +1697.58% (p=0.000 n=10)   111.59m ± 14%  +206.21% (p=0.000 n=10)    9405.17m ±  6%  +25708.82% (p=0.000 n=10)
geomean        466.6µ          3.300m         +607.34%                   1.665m        +256.81%                     30.00m         +6330.36%

             │    Ketma     │                 Aralash                 │                TZanjir                 │                   Zanjir                   │
             │    sec/el    │    sec/el      vs base                  │    sec/el      vs base                 │     sec/el       vs base                   │
*/n=1024       0.2947n ± 8%   0.3739n ± 13%    +26.85% (p=0.000 n=10)   1.4805n ±  8%  +402.29% (p=0.000 n=10)     1.5150n ± 15%    +413.99% (p=0.000 n=10)
*/n=16777216   0.5505n ± 8%   8.5420n ±  6%  +1451.68% (p=0.000 n=10)   1.6260n ±  8%  +195.37% (p=0.000 n=10)   110.3500n ± 13%  +19945.41% (p=0.000 n=10)
*/n=67108864   0.5430n ± 8%   9.7615n ±  7%  +1697.70% (p=0.000 n=10)   1.6625n ± 14%  +206.17% (p=0.000 n=10)   140.1500n ±  6%  +25710.31% (p=0.000 n=10)
geomean        0.4450n         3.147n         +607.31%                   1.588n        +256.80%                     28.61n         +6330.66%

$ benchstat -col /k natija/qadam.txt
goos: linux
goarch: amd64
pkg: dsa/kesh
cpu: 12th Gen Intel(R) Core(TM) i5-12450H
                 │       1       │                  8                   │
                 │    sec/op     │    sec/op     vs base                │
Qadam/n=4096       1577.5n ± 14%   209.6n ± 11%  -86.72% (p=0.000 n=10)
Qadam/n=16777216   10.223m ± 10%   6.485m ± 20%  -36.57% (p=0.000 n=10)
geomean             127.0µ         36.86µ        -70.97%

$ benchstat -col .name natija/blok.txt
goos: linux
goarch: amd64
pkg: dsa/solution
cpu: 12th Gen Intel(R) Core(TM) i5-12450H
           │    Blok     │
           │   sec/op    │
*/qatorlab   207.1m ± 4%
*/b=8        37.16m ± 4%
*/b=16       58.83m ± 5%
*/b=32       59.23m ± 9%
*/b=64       55.33m ± 6%
geomean      68.28m

           │    Blok     │
           │   sec/el    │
*/qatorlab   12.34n ± 4%
*/b=8        2.215n ± 4%
*/b=16       3.506n ± 5%
*/b=32       3.530n ± 9%
*/b=64       3.298n ± 6%
geomean      4.069n

$ benchstat -col .name natija/royxat.txt
goos: linux
goarch: amd64
pkg: dsa/kesh
cpu: 12th Gen Intel(R) Core(TM) i5-12450H
            │    Royxat    │
            │    sec/op    │
*/yangi       1.752m ±  3%
*/sochilgan   101.3m ±  3%
*/slice       380.9µ ± 15%
geomean       4.074m

            │    Royxat     │
            │    sec/el     │
*/yangi        1.670n ±  3%
*/sochilgan    96.62n ±  3%
*/slice       0.3633n ± 15%
geomean        3.885n
```

`~` — farq statistik ishonchli emas (DSA-A.02). Qolgan solishtirishlar (ketma/aralash/zanjir, qadam, blok, roʻyxat) ham benchstat
bilan: `natija/benchstat.txt`. Oʻrta oʻlchamlarda (n = 128 … 512) `ustunlab` ancha tez: bu mashinada ustun
boʻylab **yozish** ustun boʻylab **oʻqish**dan qimmat chiqdi. Katta jadvalda (ikkalasi L3 dan katta) farq bir necha foizga
tushadi va ikkala tartib ham nusxadan oʻn barobardan koʻp sekin: har birida bitta tomon ustun boʻylab yuradi.

**Bloklab (🟡 vazifa, yechimdan):** n = 4096, `blokla(m, t, b)` va `qatorlab` (`cd solution && taskset -c 2 go test -run '^$' -bench Blok -count 1`, 10 marta):

```
Blok/qatorlab     207 ms  [194 ms … 225 ms]  12 ns/el
Blok/b=8           37 ms  [37 ms … 43 ms]  2.2 ns/el
Blok/b=16          59 ms  [56 ms … 65 ms]  3.5 ns/el
Blok/b=32          59 ms  [57 ms … 69 ms]  3.5 ns/el
Blok/b=64          55 ms  [53 ms … 65 ms]  3.3 ns/el
```

Bu mashinada `b = 8` eng tezi (mediana boʻyicha 5,6 barobar, aylanalar boʻyicha taxminan 5–6). Nega aynan 8 (16–64 dan
yaxshiroq) — oʻlchov buni tushuntirmaydi; eng yaxshi `b`ni ham oʻlchab tanlang. Bloklangan versiya baribir nusxadan (~17 ms) sekinroq.

**2 ning darajasi rol oʻynaydimi?** `natija/ikki-darajasi.txt` (5 aylana, ns/element, qatorlab / ustunlab): n = 128 → 2,1 / 0,8,
n = 130 → 1,6 / 0,8; n = 256 → 2,5 / 0,9, n = 258 → 1,7 / 0,9; n = 512 → 3,4 / 2,6, n = 520 → 2,3 / 1,1; n = 4096 va 4104 — ikkalasi
12–13 / 11–12. Oʻrta oʻlchamlarda 2 ning darajasi `qatorlab`ni qoʻshimcha sekinlashtiradi (qatorlar orasidagi masofa bir xil
kesh toʻplamlariga tushadi, L1d: 12-way, 64 toʻplam), lekin `ustunlab` u yerda ham taxminan ikki barobar tez. Katta jadvalda farq yoʻq.

Eslatma: yechimdagi `transpose` har qatorni alohida `make` bilan yaratadi (videodagi `[][]int` rasmi). Bitta `make([]int, m*n)`
massivini qatorlarga boʻlib berish ham toʻgʻri va keng tarqalgan; u xotira joylashuvini oʻzgartiradi, shuning uchun bu yerda
oʻlchanmagan.

## Qanday taniladi

- **Ichki sikl qaysi indeksni oʻzgartiradi?** Oxirgisini (`m[i][j]`da `j`) — xotirada ketma-ket, sakkiz `int` bitta 64 baytlik
  kesh qatorida. Birinchisini (`i`) — har qadam boshqa qator, boshqa massiv, yangi kesh qatori.
- **Maʼlumot hajmi va kesh:** `8 × elementlar` bayt. L3 (12 MiB) dan ancha katta boʻlsa, tartib farqi oʻnlab barobar (aralash:
  16×, zanjir: 200×). Keshga sigʻsa farq kamroq, lekin yoʻq emas: L2 ichida aralash ~2×, zanjir 8–25× sekin.
  LeetCode cheklovlari (≤ 10⁵ element = 800 KB) keshga sigʻadi: judge katta jadvaldagi narxni koʻrsatmaydi.
- **Keyingi manzil oʻqishdan keladimi?** (`i = s[i]`, `p = p.Next`) — zanjir: har oʻqish oldingisini kutadi, eng qimmat.
- Transpose kabi bir tomoni doim ustun boʻylab yuradigan ishda tartibni almashtirish yetmaydi: **bloklash** (b×b) kerak.

## Qayerda yashaydi

- Go runtime allocator'i: kichik obyektlar oʻlcham sinflariga boʻlinadi va bitta span ichida ketma-ket beriladi —
  [`src/runtime/malloc.go` L10–L15](https://github.com/golang/go/blob/go1.27.4/src/runtime/malloc.go#L10-L15),
  `nextFreeFast`: `result*s.elemsize + s.base()` ([L967–L985](https://github.com/golang/go/blob/go1.27.4/src/runtime/malloc.go#L967-L985)).
  Shuning uchun yangi joyda birin-ketin `&Tugun{}` bilan yaratilgan tugunlar odatda yonma-yon (`TestYonmaYon`); oʻchirish va
  qayta ajratishdan keyin bu tartib kafolatlanmaydi.
- Garbage collector obyektlarni koʻchirmaydi: "non-generational and non-compacting" —
  [`src/runtime/mgc.go` L5–L10](https://github.com/golang/go/blob/go1.27.4/src/runtime/mgc.go#L5-L10). Sochilgan tugunlar
  oʻz joyida qoladi: aralash tartibda bogʻlangan roʻyxat (`Royxat/sochilgan`) shunday qoladi.

## Manbalar

- Cormen, Leiserson, Rivest, Stein, *Introduction to Algorithms* 3e, §2.2 (RAM modeli).
- Bryant & O'Hallaron, *CS:APP* 3e, 6-bob (kesh, memory mountain, blocking); CMU 15-213:
  https://www.cs.cmu.edu/~213/lectures/09-memory-hierarchy.pdf , https://www.cs.cmu.edu/~213/lectures/10-cache-memories.pdf
- Drepper, *What Every Programmer Should Know About Memory* (2007), §3.3.2, §6.2–6.3: https://lwn.net/Articles/252125/
- Hennessy & Patterson, *Computer Architecture* 6e, §2.3 (nonblocking caches).
- Ostrovsky, *Gallery of Processor Cache Effects*: https://igoro.com/archive/gallery-of-processor-cache-effects/
- `go doc testing.B.Loop`, `go doc testing.B.ReportMetric`, `go doc runtime.GC` (go1.27.4); taskset(1).
- Linux sysfs: https://www.kernel.org/doc/Documentation/ABI/testing/sysfs-devices-system-cpu
