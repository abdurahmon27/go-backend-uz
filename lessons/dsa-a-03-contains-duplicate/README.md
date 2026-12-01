# DSA-A.03 · Big-O'ni oʻlchab topamiz: Contains Duplicate uch usulda va doubling

Kurs: **DSA + LeetCode (Go'da)** · dars 2 · video: YouTube'dagi "Golang DSA #2" (kanaldagi "DSA + LeetCode" playlist'i) ·
yozma dars: [haywan.uz/lab/youtube/dsa#dsa-a-03](https://haywan.uz/lab/youtube/dsa#dsa-a-03)

> **Go versiyasi.** Go 1.27 (`go.mod`: `go 1.27`; oʻlchovlar `GOTOOLCHAIN=go1.27.4`). `b.Loop` Go 1.24'da,
> `math/rand/v2` Go 1.22'da qoʻshilgan. Eskiroq Go'da `go test` kerakli versiyani oʻzi yuklab oladi.

Oldingi DSA darsi: [`dsa-a-02-two-sum`](../dsa-a-02-two-sum) (benchmark, `b.Loop`, `-count`, `benchstat`, `b.Run`) ·
keyingi: `dsa-a-01-kesh` (RAM modeli va protsessor keshi: nega katta map'da nisbat 2 dan oshadi).
Kerakli Go darslari: [`gb-2-02-map-qidirish`](../gb-2-02-map-qidirish) (map, zero value, `slices.Sort`),
[`gb-3-04-generics`](../gb-3-04-generics) (`[T any]`, funksiya turidagi parametr),
[`gb-3-05-iterator`](../gb-3-05-iterator) (`slices.Clone`), [`gb-3-06-bozor-cli`](../gb-3-06-bozor-cli) (`Load`dagi `seen` map'i).

**Bu darsdan keyin:** algoritmning Big O bahosini amallarni sanab chiqarasiz (n(n−1)/2 → O(n²)) va uni **doubling**
bilan tekshirasiz: n ikki barobar oshganda vaqt necha barobar oshadi — 2 ≈ O(n), 4 ≈ O(n²), 8 ≈ O(n³), 2 dan sal
koʻp ≈ O(n log n). Buning uchun `bigo` paketi bor (keyingi DSA darslari uni oʻz papkasiga koʻchiradi).

## Masala (oʻz soʻzlarimiz bilan)

**Asl masala:** [LeetCode 217. Contains Duplicate](https://leetcode.com/problems/contains-duplicate/) (bepul) — imzo
asl masaladagidek: `func containsDuplicate(nums []int) bool`.

`nums` — bozor katalogidagi mahsulot ID'lari. Biror ID ikki marta uchrasa `true`, hammasi har xil boʻlsa `false`.
Misollar: `[12 7 40 3 12]` → `true` (12 ikki marta), `[12 7 40 3]` → `false`. Asl masalada n ≤ 10⁵ va qiymatlar
−10⁹ … 10⁹ (shartni havoladan oʻqing).

### Qanday taniladi

- Savol: «bu qiymat **oldin koʻrilganmi**?» → koʻrilganlar toʻplami (map) yoki saralab qoʻshnilarni solishtirish.
- n ≤ 10⁵: har juftlik n(n−1)/2 ≈ 5·10⁹ solishtirish. Bu mashinada n = 10⁵ da brute **1,55 s** (oʻlchov quyida) —
  bitta soʻrov uchun juda koʻp → O(n) (map) yoki O(n log n) (sort).
- n = 10⁵ da map va sort ikkalasi brute'dan ~200 barobar tez; qaysi biri tezroq — yadroga bogʻliq (P-yadroda map
  29 % tez, E-yadroda sort 12 % tez). Map 6–9 barobar koʻp xotira oladi; n = 2²³ da sort aniq tezroq.

| cheklov | yondashuv | bu darsda oʻlchangan |
|---|---|---|
| n ≤ ~10⁴, «takror bormi» | brute O(n²) ham yetadi | n = 8192: ~10 ms |
| n ≤ 10⁵ … 10⁶, «takror bormi» | map O(n) yoki sort O(n log n) | n = 10⁵: map 5,3 ms, sort 7,4 ms (P-yadro; E-yadroda aksincha), brute 1,55 s |
| xotira tor yoki n katta (taxminan 10⁶ dan) | sort + qoʻshnilar O(n log n) | n = 2²³: sort 0,80 s / 64 MiB, map 1,06 s / 577 MiB |

## Papka

| Fayl | Nima |
|---|---|
| `dup.go` | uch yechim: `containsDuplicateBrute` (O(n²)), `containsDuplicateSort` (O(n log n)), `containsDuplicate` (map, O(n)) |
| `main.go` | `distinctIDs(n)` (qatʼiy seed, takrorsiz kirish) va `go run . brute\|sort\|map <n0>` — doubling jadvali |
| `bigo/bigo.go` | `bigo.Doubling`: n0 … 64·n0, har n uchun `testing.Benchmark` bilan vaqt va T(2n)/T(n) |
| `nearby.go` | **vazifa** (LeetCode 219): hozir har doim `false` qaytaradi |
| `tekshiruv_test.go` | uch yechim + vazifani tekshiradi (`go test .`); oʻzgartirmang |
| `bench_test.go` | `BenchmarkContainsDuplicate` (n = 10⁵) va `BenchmarkKatta` (n = 2²³); tekshiruvga kirmaydi |
| `_video/takror/` | videodagi xato: tasodifiy (takrorli) kirish bilan doubling |
| `_video/sanash/` | Chuqurroq: `slices.SortFunc` solishtirishlarini sanash |
| `natija/` | oʻlchov skriptlari va xom natijalar (`olchov.sh`, `olchov-katta.sh`, `median.sh`, `*.txt`) |
| `solution/` | javob: `nearby.go` (+ qolgan fayllar, `bigo/` nusxasi va oʻz `go.mod`'i), alohida ishlaydi: `cd solution && go test ./...` |
| `_video/birinchi-takror/` | `randomIDs` kirishida birinchi takror indeksi (quyidagi roʻyxat) |

`_` bilan boshlangan papkalarni `go test ./...` va `go vet ./...` chetlab oʻtadi; ularni nomi bilan ishga tushiring.

## Videodagi buyruqlar va natijalari

Mashina: Intel i5-12450H, go1.27.4 linux/amd64, `CGO_ENABLED=0`, `taskset -c 6` (bitta P-yadro). Oʻlchov paytida
video render navbati ishlab turgan edi (loadavg 13 → 5); shuning uchun har oʻlchov 10 marta, yechimlar
navbatma-navbat, grafik va jadvallar — mediana. Sizda sonlar boshqa boʻladi; **nisbatlar** yaqin chiqishi kerak.

```
$ go run . brute 1024
       n         ms  nisbat
    1024      0.183       -
    2048      0.760    4.15
    4096      2.836    3.73
    8192     11.454    4.04
   16384     45.793    4.00
   32768    175.734    3.84
   65536    704.469    4.01
```

```
$ go run . sort 16384
       n         ms  nisbat
   16384      1.129       -
   32768      2.472    2.19
   65536      5.316    2.15
  131072     11.083    2.08
  262144     23.289    2.10
  524288     48.319    2.07
 1048576    106.537    2.20
```

```
$ go run . map 131072
       n         ms  nisbat
  131072     10.395       -
  262144     21.527    2.07
  524288     50.819    2.36
 1048576    110.572    2.18
 2097152    245.505    2.22
 4194304    551.272    2.25
 8388608   1156.105    2.10
```

Xato (tasodifiy kirishda takror bor, map birinchi takrorda toʻxtaydi — vaqt oʻsmaydi; uch aylanishda 0,030–0,106 ms):

```
$ go run ./_video/takror map 1024
       n         ms  nisbat
    1024      0.065       -
    2048      0.079    1.21
    4096      0.037    0.47
    8192      0.041    1.13
   16384      0.032    0.78
   32768      0.070    2.18
   65536      0.036    0.51
```

Shu seed'larda birinchi takror indeksi (`go run ./_video/birinchi-takror`): n = 1024 — takror yoʻq; 2048 → 1390; 4096 → 692; 8192 → 865;
16384 → 480; 32768 → 1247; 65536 → 701. Kutilgan qiymat ≈ √(πN/2) ≈ 1253 (N = 10⁶,
[birthday problem](https://en.wikipedia.org/wiki/Birthday_problem#Average_number_of_people_to_get_at_least_one_shared_birthday)).

Chuqurroq (vaqt emas, solishtirishlar soni — deterministik):

```
$ go run ./_video/sanash
       n solishtirish  nisbat  /n·log2n
   16384       238365       -      1.04
   32768       517007    2.17      1.05
   65536      1112071    2.15      1.06
  131072      2355709    2.12      1.06
  262144      4981426    2.11      1.06
  524288     10545796    2.12      1.06
 1048576     22132674    2.10      1.06
```

n log n uchun nazariy nisbat 2·(log₂n + 1)/log₂n: n = 2¹⁴ da 2,14, n = 2²⁰ da 2,10.

## Oʻlchovlar

Hammasi `bash natija/olchov.sh` (10 aylanish, navbatma-navbat) va `bash natija/olchov-katta.sh` bilan; mediana va
chorak oraligʻi: `bash natija/median.sh` (natija `natija/mediana.txt`).

**Doubling, 10 oʻlchov medianasi, T(n)/T(n/2):**

| n | brute | sort | map |
|---|---|---|---|
| 2048 | 3.92 | (4.48)* | 2.03 |
| 4096 | 4.00 | (3.04)* | 2.11 |
| 8192 | 3.91 | (2.39)* | 1.96 |
| 16384 | 4.01 | 2.28 | 1.95 |
| 32768 | 3.92 | 2.21 | 2.21 |
| 65536 | 3.88 | 2.13 | 2.04 |
| 131072 |  | 2.09 | 2.12 |
| 262144 |  | 2.24 | 2.24 |
| 524288 |  | 2.07 | 2.29 |
| 1048576 |  | 2.12 | 2.30 |
| 2097152 |  | 1.96 | 2.11 |
| 4194304 |  | 2.00 | 2.23 |
| 8388608 |  | 2.12 | 2.13 |

\* Kichik n'da sort nisbati 2 dan ancha katta va ishonchsiz: n = 1024 da bitta chaqiruv 13 µs, oʻlchov bir xil
kirishni minglab marta saralaydi. Sababini bu darsda oʻlchamadik (doimiy xarajatlar va protsessorning bir xil
kirishni «oʻrganib olishi» — taxmin); shuning uchun videoda sort 16384 dan boshlanadi.
Map oʻrtacha: n ≤ 131072 da 2,06, n ≥ 262144 da 2,22 — har nuqtada 2 dan katta. Taxminiy sabab: katta map protsessor
keshiga sigʻmaydi (bu darsda oʻlchanmagan; DSA-A.01 keshni oʻlchaydi). n = 2²³ da map 577 MiB ajratadi, GC ulushi ham
bu vaqtga kiradi.

**n = 10⁵ (asl masala chegarasi), `benchstat natija/bench.txt`:**

```
                             │ natija/bench.txt │
                             │      sec/op      │
ContainsDuplicate/impl=brute         1.554 ± 9%
ContainsDuplicate/impl=sort         7.448m ± 5%
ContainsDuplicate/impl=map          5.318m ± 8%
```

B/op: brute 0, sort 784 KiB (1 ajratish: `slices.Clone`), map 4,51 MiB (530 ajratish). Sort va map
(`benchstat -filter '/impl:(sort OR map)' -col /impl natija/bench.txt` → `natija/benchstat-sort-map.txt`): map −28,60 %
(p=0.000 n=10) — P-yadroda (cpu6). Xuddi shu benchmark E-yadroda (cpu10, `natija/bench-ecore.txt`):
sort 10,24 ms ± 2 %, map 11,49 ms ± 4 %, map **+12,29 %** (p=0.000 n=10). Kichik farqda gʻolib apparatga bogʻliq.

**n = 2²³ = 8 388 608, `benchstat -col /impl natija/bench-katta.txt`:**

```
      │    sort     │                 map                  │
      │   sec/op    │    sec/op     vs base                │
Katta   802.3m ± 9%   1063.9m ± 2%  +32.61% (p=0.000 n=10)

      │     sort     │                  map                   │
      │     B/op     │     B/op       vs base                 │
Katta   64.00Mi ± 0%   577.25Mi ± 0%  +801.96% (p=0.000 n=10)
```

Big O oʻsishni aytadi, qaysi kod tezroq ekanini emas: O(n) map n = 10⁵ da P-yadroda tezroq, E-yadroda va n = 2²³ da sekinroq.

p-qiymatlar haqida: aylanishlar yuklama oʻzgarib turgan paytda navbatma-navbat oʻlchangan, benchstat esa namunalarni
mustaqil deb hisoblaydi — p biroz optimistik. Aytilgan har farq ≥ 12 % va ± oraliqlari kesishmaydi.

`natija/muhit.txt`: sana, `go version`, CPU, bogʻlash, benchstat versiyasi
(`golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`), navbat holati va har aylanishdagi loadavg.

## Qayerda yashaydi

- **bozor:** GB-3.06 `Load` katalogni oʻqiganda ID takrorini aynan map yechimi bilan tekshiradi —
  [`internal/store/file.go#L26-L35`](https://github.com/abdurahmon27/go-backend-uz/blob/820727abd7667279391930a6c59edb278536e2d0/lessons/gb-3-06-bozor-cli/internal/store/file.go#L26-L35)
  (`seen := make(map[int64]bool)` … `if seen[p.ID] { … takrorlangan … }` … `seen[p.ID] = true`).
- **Go standart kutubxonasi:** `slices.Compact` saralangan slice'dagi takrorlarni olib tashlaydi va har elementni
  oldingisi bilan solishtiradi — [`src/slices/slices.go#L371-L390`](https://github.com/golang/go/blob/go1.27.4/src/slices/slices.go#L371-L390)
  (go1.27.4, L375–376: `for k := 1; k < len(s); k++ { if s[k] == s[k-1] {`). Shuning uchun
  `len(slices.Compact(slices.Sorted(slices.Values(nums)))) < len(nums)` ham takrorni topishning bir usuli.
- `slices.Sort` — pdqsort ([`src/slices/zsortordered.go#L57-L63`](https://github.com/golang/go/blob/go1.27.4/src/slices/zsortordered.go#L57-L63)):
  yomon pivot'lar koʻpaysa heapsort'ga oʻtadi, shuning uchun eng yomon holatda ham O(n log n).
  `slices.SortFunc` xuddi shu algoritm, solishtirish funksiyasi bilan ([`sort.go#L30-L33`](https://github.com/golang/go/blob/go1.27.4/src/slices/sort.go#L30-L33)).

## Vazifa

[`TASK.md`](TASK.md): LeetCode 219 (Contains Duplicate II) — `containsNearbyDuplicate`ni map bilan yozing, `go test .`
oʻtguncha. Javob: [`solution/nearby.go`](solution/nearby.go).

## Manbalar

- Asl masalalar: [LeetCode 217](https://leetcode.com/problems/contains-duplicate/), [LeetCode 219](https://leetcode.com/problems/contains-duplicate-ii/)
- Big O taʼrifi: Cormen, Leiserson, Rivest, Stein, *Introduction to Algorithms*, 4-nashr, §3.2 (O-notation)
- Doubling: Sedgewick, Wayne, *Algorithms* 4e, §1.4 ([algs4.cs.princeton.edu/14analysis](https://algs4.cs.princeton.edu/14analysis/))
- [`testing.Benchmark`](https://pkg.go.dev/testing#Benchmark), [`testing.B.Loop`](https://pkg.go.dev/testing#B.Loop),
  [`math/rand/v2`](https://pkg.go.dev/math/rand/v2) (`NewPCG`, `Rand.Perm`, `Rand.IntN`), [`slices`](https://pkg.go.dev/slices),
  [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat)
- Go spec: [Index expressions](https://go.dev/ref/spec#Index_expressions) (map'da yoʻq kalit → zero value)
