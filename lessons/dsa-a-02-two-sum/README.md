# DSA-A.02 · Two Sum va birinchi benchmark: `b.Loop`, `-benchmem` va `benchstat`

Kurs: **DSA + LeetCode (Go'da)** · dars 1 · video: YouTube'dagi "Golang DSA #1" (kanaldagi "DSA + LeetCode" playlist'i) ·
yozma dars: [haywan.uz/lab/youtube/dsa#dsa-a-02](https://haywan.uz/lab/youtube/dsa#dsa-a-02)

> **Go versiyasi.** Go 1.27 (`go.mod`: `go 1.27`; oʻlchovlar `GOTOOLCHAIN=go1.27.4`). `b.Loop` Go 1.24'da qoʻshilgan.
> Eskiroq Go'da `go test` kerakli versiyani oʻzi yuklab oladi (`go: downloading go1.27…`).

Oldingi DSA darsi: yoʻq (bu birinchisi) · keyingi: [`dsa-a-03-contains-duplicate`](../dsa-a-03-contains-duplicate) (Big-O'ni oʻlchab topamiz: Contains Duplicate va doubling).
Kerakli Go darslari: [`gb-1-08-birinchi-test`](../gb-1-08-birinchi-test) (`go test`, `_test.go`, `t.Run`, `-run`),
[`gb-2-01-slice`](../gb-2-01-slice) (`[]int{…}`, `make`), [`gb-2-02-map-qidirish`](../gb-2-02-map-qidirish) (map, comma ok),
[`gb-3-03-jamoa-asboblari`](../gb-3-03-jamoa-asboblari) (`go install …@versiya`, `go/bin`, PATH),
[`gb-5-04-join-group-null`](../gb-5-04-join-group-null) (`JOIN`, `psql -f`).

**Bu darsdan keyin:** Go'da benchmark yozasiz (`func BenchmarkXxx(b *testing.B)` + `for b.Loop() { … }`), uni
`go test -bench … -benchmem` bilan ishga tushirib `ns/op`, `B/op`, `allocs/op`'ni oʻqiysiz, oʻn oʻlchovni (`-count 10`
yoki navbatma-navbat skript) `benchstat` bilan solishtirasiz va eski `b.N` siklidagi dead-code tuzogʻini taniysiz.

## Masala (oʻz soʻzlarimiz bilan)

**Asl masala:** [LeetCode 1. Two Sum](https://leetcode.com/problems/two-sum/) — imzo asl masaladagidek:
`func twoSum(nums []int, target int) []int`.

bozor'da sovgʻa kartasi aniq bir summaga (`target`, tiyinda). `nums` — mahsulot narxlari (tiyinda). Yigʻindisi aynan
`target` boʻlgan ikki *turli* mahsulotning indekslarini qaytaring. Javob doim bitta; bitta mahsulotni ikki marta olib
boʻlmaydi. Indekslar istalgan tartibda. Misol: `nums := []int{500_000, 120_000, 300_000, 700_000}`, `target := 1_000_000` →
`[2 3]` (`500_000` oʻzi bilan juft emas).

### Qanday taniladi

- Ikki son yigʻindisi **aniq** songa teng boʻlishi kerak → har `x` uchun jufti maʼlum: `target - x`.
- Savol «bu juft oldin uchraganmi?» — bu map'ning comma ok savoli: `j, ok := seen[target-x]`.
- Cheklov: asl masalada `n ≤ 10⁴` → hamma juftlar `n·(n−1)/2` ≈ 50 million; bitta oʻtish `n` qadam.

Ikki yechim (`twosum.go`): `twoSumBrute` — hamma juftlar, ichma-ich sikl (sekin, lekin aniq: test uni **oracle** sifatida
ishlatadi); `twoSum` — bitta oʻtish, `seen` map'i (narx → indeks), avval qidiradi, keyin yozadi.

## Papka

| Fayl | Nima |
|---|---|
| `twosum.go` | `twoSumBrute`, `twoSum` (videoning oxiridagi holat: `make(map[int]int, len(nums))`) |
| `goodpairs.go` | vazifa starteri: `numIdenticalPairs` hozir ichma-ich sikl bilan |
| `tekshiruv_test.go` | tekshiruv (`go test .`): Two Sum misollari + oracle, vazifa misollari + oracle + «sikl ichida sikl yoʻq»; oʻzgartirmang |
| `bench_test.go` | videodagi benchmark'lar: `BenchmarkBrute`, `BenchmarkMap` (n = 1000), `BenchmarkTwoSum` (n = 8…4096, `b.Run`) |
| `TASK.md` | vazifa |
| `solution/` | javob (`goodpairs.go` + 🟡 `BenchmarkGoodPairs`), oʻzi alohida ishlaydi |
| `olchov.sh` | butun oʻlchov: 10 aylanish, navbatma-navbat → `natija/` |
| `natija/` | xom natijalar: `bench.txt`, `old.txt`, `new.txt`, `olik.txt`, `olik-objdump.txt`, `sikl.txt`, `sikl-benchstat.txt`, `benchstat.txt`, `bench-stat.txt`, `muhit.txt`, `pg.txt`, `ekran/` (videodagi bir martalik ishga tushirishlar) |
| `_video/literal/` | videodagi `map-run` holati: `twoSum` hali `map[int]int{}` bilan (`old.txt` shu yerda oʻlchanadi) |
| `_video/olik/` | dead-code tuzogʻi: `BenchmarkPairN` (eski `b.N`), `BenchmarkPairLoop`, `BenchmarkEmpty`, `BenchmarkEmptyLoop`; `olchov.sh` |
| `_video/sikl/` | quiz: `worstCase` sikldan oldin (`BenchmarkTashqarida`) va sikl ichida (`BenchmarkIchida`), n = 8 va 1000; `olchov.sh` |
| `_video/pg/` | Postgres'da `JOIN` rejasi (Hash Join): `compose.yaml`, `bozor.sql`, `join.sql` |
| `_video/mediana.sh` | `natija/bench.txt`'dan grafik uchun medianalar |

`_` bilan boshlangan papkani `go test ./...` va `go vet ./...` chetlab oʻtadi.

## Buyruqlar va haqiqiy natijalar (go1.27.4 linux/amd64, `CGO_ENABLED=0`)

Mashina: 12th Gen Intel Core i5-12450H (4 P-yadro + 4 E-yadro), noutbuk. Oʻlchovlar paytida **fonda video render
navbati ishladi** (load average 7,5–11,6; oldin 14,7): shuning uchun `taskset -c 1` (bitta P-yadro) va navbatma-navbat 10 aylanish.
Sizning sonlaringiz boshqacha boʻladi; nisbatlar va kesishish nuqtasi muhim.

```
$ go test -run TwoSum .
ok  	dsa	0.004s
```

`-run '^$'` — boʻsh nomga mos shablon: birorta test ishlamaydi, faqat benchmark (starter'da vazifa testi yiqiladi, test
yiqilsa `go test` benchmark'larni ishga tushirmaydi). `taskset -c 1` — jarayonni 1-yadroga bogʻlash (Linux).

```
$ taskset -c 1 go test -run '^$' -bench Brute
goos: linux
goarch: amd64
pkg: dsa
cpu: 12th Gen Intel(R) Core(TM) i5-12450H
BenchmarkBrute 	    6919	    172754 ns/op
PASS
ok  	dsa	1.197s
```

`seen := map[int]int{}` bilan (hajm maslahatisiz; `_video/literal`, `natija/ekran/map-run-literal.txt`):

```
$ cd _video/literal && taskset -c 1 go test -run '^$' -bench 'Brute|Map' -benchmem
BenchmarkBrute 	    6752	    170028 ns/op	      16 B/op	       1 allocs/op
BenchmarkMap   	   17190	     69330 ns/op	   74280 B/op	      21 allocs/op
```

`make(map[int]int, len(nums))` bilan, 10 oʻlchovning solishtiruvi:

```
$ benchstat natija/old.txt natija/new.txt
    │ natija/old.txt │            natija/new.txt            │
    │     sec/op     │    sec/op     vs base                │
Map     69.10µ ± 15%   19.17µ ± 12%  -72.26% (p=0.000 n=10)

    │      B/op      │     B/op      vs base                │
Map     72.54Ki ± 0%   36.09Ki ± 0%  -50.24% (p=0.000 n=10)

    │   allocs/op    │ allocs/op   vs base                │
Map      21.000 ± 0%   6.000 ± 0%  -71.43% (p=0.000 n=10)
```

`±` — medianing 95% ishonch oraligʻi (sizning oʻlchovlaringiz tarqalishi emas); 12–15% ehtimol fondagi render tufayli.
`p` — Mann–Whitney U testi: farq yoʻq boʻlsa, bunday natija chiqish ehtimoli; `0.000` yaxlitlangan, nol emas. `p` `-alpha`
(standart 0.05) dan kichik boʻlmasa, foiz oʻrnida `~` chiqadi.

`benchstat` oʻrnatish (x/perf'da teg yoʻq, shuning uchun psevdo-versiya):
`go install golang.org/x/perf/cmd/benchstat@v0.0.0-20261117185222-4febdb082b2c`.

### Tayyorlash sikl ichida (`_video/sikl`, `natija/sikl-benchstat.txt`)

`worstCase(n)` `for b.Loop()` ichiga koʻchirilsa, slice yaratish ham oʻlchanadi (`twoSumBrute`, 10 aylanish):

| n | sikldan oldin | sikl ichida | farq |
|---|---|---|---|
| 8 | 29.14 ns, 16 B, 1 alloc | 61.20 ns, 80 B, 2 alloc | +110% (~2×) |
| 1000 | 134.2 µs, 16 B, 1 alloc | 159.8 µs, 8208 B, 2 alloc | +19% (aylanishlar boʻyicha +6…+27%) |

### Oʻlchamlar boʻyicha (10 oʻlchov medianasi, `natija/bench.txt`)

| n | ichma-ich, ns | map (`make`), ns | ichma-ich / map (10 aylanish: min–max) |
|---|---|---|---|
| 8 | 38.05 | 111.8 | 0.32–0.37 (ichma-ich ~3× tez) |
| 16 | 105.2 | 423.6 | 0.12–0.27 |
| 32 | 301.0 | 798.3 | 0.33–0.47 |
| 64 | 1 092 | 1 425 | 0.69–0.86 (ichma-ich hali tez) |
| 128 | 3 833 | 2 624 | 1.26–1.56 (map tez) |
| 256 | 13 317 | 5 200 | 2.22–2.91 |
| 512 | 47 997 | 10 044 | 4.32–4.94 |
| 1024 | 178 923 | 20 583 | 7.12–9.53 |
| 2048 | 703 888 | 41 506 | 14.7–21.0 |
| 4096 | 2 728 420 | 80 421 | 27.4–35.3 (mediana 33.4: map ~33× tez) |

Kesishish **64 va 128 orasida**, 10 aylanishning hammasida. Katta n'da n ikki barobar oshganda ichma-ich sikl ~4 barobar
(n ≥ 512 dan), map ~2 barobar (n ≥ 32 dan) sekinlashadi; kichik n'da ichma-ich ×2.8–2.9, map 8 → 16 da ×3.8.
n = 8 da map oʻzi xotira soʻramaydi (`16 B/op, 1 allocs/op` — bu qaytgan slice); n = 16 da map 632 B va 4 ta ajratish oladi.
Hajm maslahati bilan ham n = 2048 va 4096 da 10 va 18 ta ajratish: 1024 kalitdan (`maxTableCapacity`) keyin jadval boʻlinadi.

### Dead-code tuzogʻi (`_video/olik`, `natija/olik.txt`, medianalar)

Kirish paket darajasidagi oʻzgaruvchilarda (`var x, y, sum = 300, 700, 1000`): `isPair(300, 700, 1000)` kabi
konstanta kirishni kompilyator oldindan hisoblab qoʻyadi va `b.Loop` ham faqat tayyor natijani saqlab qoladi
(`go tool objdump`). `_video/olik/olchov.sh 1` (10 aylanish, navbatma-navbat), `benchstat natija/olik.txt`:

| benchmark | ns/op (mediana) |
|---|---|
| `BenchmarkPairN` — `for i := 0; i < b.N; i++ { isPair(x, y, sum) }` | 0.1473 ± 4% |
| `BenchmarkEmpty` — boʻsh `b.N` sikli | 0.1463 ± 2% |
| `BenchmarkPairLoop` — `for b.Loop() { isPair(x, y, sum) }` | 0.6322 ± 1% |
| `BenchmarkEmptyLoop` — boʻsh `b.Loop` sikli | 0.2853 ± 2% |

Eski sikldagi chaqiruv boʻsh `b.N` sikli bilan bir xil: natija ishlatilmagani uchun kompilyator uni oʻchirgan
(`natija/olik-objdump.txt`: `BenchmarkPairN` faqat hisoblagichni oshiradi). `b.Loop` bilan esa chaqiruv boʻsh `b.Loop`
siklidan har aylanishda 0.30–0.38 ns (mediana 0.34, ≈ uchdan bir nanosekund) koʻp: `x` va `y` oʻqiladi, qoʻshiladi,
`sum` bilan solishtiriladi va natija saqlanadi.
`b.Loop` ichidagi chaqiruvlarning argumentlari va natijasi tirik saqlanadi (`go doc testing.B.Loop`; Go 1.24'da qoʻshilgan).

## Qayerda yashaydi: Postgres JOIN

```
$ cd _video/pg && docker compose up -d --wait && docker compose exec db psql -q -f /lab/bozor.sql
$ docker compose exec db psql -f /lab/join.sql      # PostgreSQL 18.7
                     QUERY PLAN
-----------------------------------------------------
 Hash Join
   Hash Cond: (order_items.product_id = products.id)
   ->  Seq Scan on order_items
   ->  Hash
         ->  Seq Scan on products
(5 rows)
$ docker compose down -v
```

Jadvallar GB-5 bozor jadvallari; maʼlumot — shu laboratoriya uchun sinov maʼlumoti (`bozor.sql`). Hash Join `products`'dan
hash jadval quradi (bizning `seen`) va `order_items`'ning har qatori uchun undan qidiradi (bizning `nums` ustidagi sikl);
`Hash Cond` — qidirish sharti, oddiy tenglik (`target - x` emas). Farqi: Hash Join hash jadvalni avval toʻliq quradi, `twoSum` esa uni oʻtish davomida toʻldiradi. Nested Loop esa ichki jadvalni tashqi jadvalning har qatori uchun
qayta koʻradi (bizning ichma-ich sikl). Qaysi birini tanlashni reja tuzuvchi statistikadan (qatorlar soni, indekslar)
narxni hisoblab hal qiladi ([PostgreSQL 18: Planner/Optimizer](https://www.postgresql.org/docs/18/planner-optimizer.html)).
`EXPLAIN` toʻliq GB-11.06'da.

Go map'ining oʻsishi: [go1.27.4 `internal/runtime/maps/map.go` L100–102](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/map.go#L100-L102)
(toʻlganda ikki barobar katta jadval; `maxTableCapacity` = 1024 dan keyin jadval ikkiga boʻlinadi), hajm maslahati («oʻrtacha holatda oʻsmasdan»): [L310–311](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/map.go#L310-L312).

## Vazifa

[TASK.md](TASK.md): LeetCode 1512 ([Number of Good Pairs](https://leetcode.com/problems/number-of-good-pairs/)) —
`numIdenticalPairs`'ni map bilan bitta oʻtishga qayta yozing; `go test .` oʻtguncha. 🟡 `BenchmarkGoodPairs` + `benchstat`.

## Oʻlchovni qaytarish

```bash
./olchov.sh 1        # 1 — yadro raqami (lscpu -e); ~9 daqiqa, natija/ ga yozadi
_video/olik/olchov.sh 1   # dead-code oʻlchovi, ~15 soniya → natija/olik.txt
_video/sikl/olchov.sh 1   # quiz: worstCase sikl ichida, ~1 daqiqa → natija/sikl.txt
```

## Manbalar

- `go doc testing.B.Loop`, https://pkg.go.dev/testing#hdr-Benchmarks, https://go.dev/blog/testing-b-loop
- benchstat: https://pkg.go.dev/golang.org/x/perf/cmd/benchstat · psevdo-versiyalar: https://go.dev/ref/mod#pseudo-versions
- Go spec, map hajm maslahati: https://go.dev/ref/spec#Making_slices_maps_and_channels
- PostgreSQL 18: https://www.postgresql.org/docs/18/planner-optimizer.html , https://www.postgresql.org/docs/18/sql-explain.html
- LeetCode 1: https://leetcode.com/problems/two-sum/ · LeetCode 1512: https://leetcode.com/problems/number-of-good-pairs/
