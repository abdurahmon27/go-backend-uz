# DSA-B.05: Prefix sum va difference array

Oʻzgarmas kunlik tushumdan oraliq hisobotini ikki chegara yordamida oling. Koʻp kvota oʻzgarishini esa chegaralarga yozib, oxirida bir marta yigʻing.

Go versiyasi: `GOTOOLCHAIN=go1.27.4`, `CGO_ENABLED=0`; modul `dsa`, `go 1.27`. C kompilyatori talab qilinmaydi.

Video: [DSA playlist](https://haywan.uz/lab/youtube/dsa#dsa-b-05). Yozma dars: [haywan.uz/lab](https://haywan.uz/lab/youtube/dsa#dsa-b-05).
Oldingi: [DSA-B.04 Sliding window](https://haywan.uz/lab/youtube/dsa#dsa-b-04). Keyingi: [DSA-A.04 Amortized narx: `append` va hash jadval qanday oʻsadi](https://haywan.uz/lab/youtube/dsa#dsa-a-04).
Avvalgi yakunlangan papkalar: [benchmark](../dsa-a-02-two-sum), [doubling va bigo](../dsa-a-03-contains-duplicate), [cache](../dsa-a-01-kesh), [oracle va stress](../dsa-a-07-longest-consecutive), [frequency map](../dsa-b-01-group-anagrams), [ikki indeks](../dsa-b-02-two-pointers).
Go tayanchi: GB-1.03 tiyin/int64, GB-1.06–1.08 sikl/funksiya/test, GB-2.01–2.05 slice/map/struct/pointer/metod, GB-5.04 GROUP BY, GB-7.05 atomic. [Go backend kursi](https://haywan.uz/lab/youtube/gb).

## Masalalar: oʻz soʻzlarimiz bilan

**303.** Kunlik qiymatlar bir marta beriladi. `Constructor(nums []int) NumArray` bilan tayyorlang; `SumRange(left int, right int) int` ikkala chegara ham kiradigan kunlar yigʻindisini qaytarsin. Orada qiymatlar yangilanmaydi. Bizning misol: `[4,-2,6,5,3]`, `[1,3]` → `9`. Asl chegaralar: n va soʻrovlar soni 10⁴ gacha; qiymat moduli 10⁵ gacha. Natija shu chegaralarda 32 bitga ham sigʻadi; bozor pulida alohida `[]int64` ishlatamiz.

Asl masala: https://leetcode.com/problems/range-sum-query-immutable/

**560.** Berilgan sonlardan qoʻshni elementlarning boʻsh boʻlmagan oraliqlarini tanlang. Yigʻindisi `k` boʻlgan oraliqlar nechta? Imzo: `func subarraySum(nums []int, k int) int`. `[4,-4,4]`, k=4 → `3`: ikki bitta element va butun uchlik. Manfiy sonlar mumkin; yigʻindilar monoton boʻlishi shart emas.

Asl masala: https://leetcode.com/problems/subarray-sum-equals-k/

**238.** Har indeksga oʻsha indeksdan tashqaridagi barcha sonlarning koʻpaytmasini yozing. Boʻlish ishlatilmaydi. Imzo: `func productExceptSelf(nums []int) []int`. `[3,0,-2,4]` → `[0,-24,0,0]`. Asl masala prefix, suffix va javob koʻpaytmalari 32 bitga sigʻishini kafolatlaydi. Bizning qoʻshimcha empty/singleton testlarimiz asl cheklovdan tashqaridagi kelishuv: boʻsh → boʻsh, bir element → `[1]`.

Asl masala: https://leetcode.com/problems/product-of-array-except-self/

## Bitta chegara modeli

`p[i]` — dastlabki **i ta** elementning yigʻindisi. `p[0]=0`; `p[i+1]=p[i]+nums[i]`. Shuning uchun `[left,right]` uchun `p[right+1]-p[left]`: ikkala prefixdagi umumiy bosh qism qisqaradi. Prefix qurishda n qoʻshish, q soʻrovda q ayirish; jami O(n+q). Har soʻrovning oʻzi ikki oʻqish va bir ayirish.

560 uchun `sum - oldingi = k`, demak `oldingi = sum-k`. `freq` oldin uchragan prefixlar sonini saqlaydi. Dastlab `freq[0]=1`: birinchi element oldidagi chegara. Avval qidirish, **keyin** joriy prefixni yozish: aks holda k=0 da uzunligi nol oraliq ham sanaladi. Map murojaatlari 3n; vaqtning oʻrtacha O(n) bahosi hash murojaati oʻrtacha oʻzgarmas narxli degan shartga tayanadi. Sanash hash narxini yoki eng yomon holatni isbotlamaydi.

238 uchun yigʻish amali koʻpaytirish, boshlanish qiymati 1. Birinchi oʻtish `out[i]` ga faqat chapdagilarni yozadi. Teskari oʻtish faqat oʻngdagilarni koʻpaytiradi. Natijaga i elementining oʻzi hech qachon kirmaydi. Uch n koʻpaytirish, ikki oʻtish, chiqish sliceʼi va ikkita skalyar; yordamchi slice yoʻq. Nollar alohida shartsiz ishlaydi.

Difference array — qoʻshni qiymatlar farqi. `[Left,Right]` oraliqqa Delta qoʻshish uchun `diff[Left]+=Delta`, `diff[Right+1]-=Delta`. n+1 uzunlik oxirgi kundan keyingi bekor qilishga ham joy beradi. Oxirida prefix yigʻindisi kunlik qiymatlarni tiklaydi: 2q chegara yozuvi va n qoʻshish. Bu **batch**: yangilashlar tugagach chiqish olinadi. Har yangilash orasida soʻrovga javob berish talabi bu yechimning shartiga kirmaydi.

## Qanday taniladi

- Oʻzgarmas maʼlumot + koʻp oraliq yigʻindisi: prefix. Qayta skan n·q gacha boradi.
- Yigʻindisi k boʻlgan qoʻshni oraliqlar **soni**, manfiy sonlar ham bor: oldingi prefixlar frequency mapʼi.
- Oʻz elementisiz natija: chap prefix va oʻng suffixni birlashtirish. Koʻpaytmada boʻlishga tayanmang.
- Koʻp ustma-ust range update, faqat yakuniy qiymatlar kerak: difference array va bitta scan.

[JADVAL.md](JADVAL.md) — DSA-B.02 gacha yakunlangan snapshot + bugungi qatorlar. Parallel yozilayotgan darslar taxmin qilinmagan.

## Shu mashinada bajarish

Quyidagi buyruqlar papka ichida. Muhit oʻzgaruvchilarini bir marta oʻrnating:

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
go test -run 'Range|Subarray|Product' .
```

Natija `ok dsa` (vaqt har safar oʻzgaradi). Bu faqat videoda tugallangan yechimlar; vazifa hali bajarilmagan.

```sh
go run ./_video/demo 303
```

```text
p = [0 4 2 8 13 16]
SumRange(1, 3) = 9
```

```sh
go run ./_video/demo 560
go run ./_video/demo mistake
```

```text
[4 -4 4], k=4: 3
avval yozish: 5
avval qidirish: 3
```

```sh
go run ./_video/demo 238
go run ./_video/demo quota
```

```text
[3 0 -2 0] -> [0 0 0 0]
diff = [0 7 -2 0 -7 2]
quota = [0 7 5 5 -2]
```

`ApplyQuota` videodagi difference array yechimi sifatida tayyor. TASK.md yangi variant: **FirstOverQuota**, yakuniy kvotasi limitdan oshgan birinchi kunning indeksi. Tenglik oshish emas; hech biri oshmasa -1. Tayyor ApplyQuotaʼdan foydalanish mumkin.

```sh
go test .
```

Starter ataylab yiqiladi:

```text
TASK.md: n=1, updates=[{0 0 7}], limit=6: birinchi oshgan kun 0 kutilgan, -1 qaytdi
```

Vazifani tugatish: [TASK.md](TASK.md), FirstOverQuota stubʼini yozing. Javobni tekshirish: `(cd solution && go test ./...)` → `ok dsa`. Checker misollar, chekka holatlar va har bir variant uchun 2000 qatʼiy seedʼli tasodifiy kirishni mustaqil oracle bilan solishtiradi. updates oʻzgarmasligi ham tekshiriladi; oracle kutilgan natijani topshirilgan funksiyadan oldin yoki ajratilgan kirishda hisoblaydi. Vaqt boʻyicha test yoʻq; sekin toʻgʻri yechim ham funksional tekshiruvdan oʻtishi mumkin. Murakkablikni `cmd/counts` va benchmark bilan alohida baholang.

## Oʻlchovlar va shovqin

`bash olchov.sh 2` — CPU 2 ga bogʻlangan, oʻn aylanish: har aylanishda brute/prefix navbatma-navbat, `-count 1`, jami oʻntadan namuna (`-count 10` ga teng namuna soni). `b.Loop` ishlatilgan; kirish va soʻrovlar tayyorlash sikldan tashqarida, **prefix qurish sikl ichida**. q=n, har soʻrov toʻliq oraliq. `GOMAXPROCS=1`; render navbati toʻxtatilmagan.

`go run ./cmd/counts` amallarni haqiqiy instrumentlangan sikllarda sanaydi va tez/sekin javoblar bir xilligini tekshiradi. `bigo/` DSA-A.03 dan oʻzgarmas koʻchirilgan; `cmd/doubling` uni ikki variantga ulaydi. Yetti oʻlcham: 64…4096, olti doubling. Vaqtning mayda farqlari darajani isbotlamaydi; kod va deterministik sanash bilan birga oʻqing.

```sh
taskset -c 2 go run ./cmd/doubling -test.benchtime=60ms
taskset -c 2 go run ./cmd/doubling -prefix -test.benchtime=60ms
benchstat -col /impl natija/bench.txt
```

`-test.benchtime` ushbu main ichidagi `testing.Init()` orqali bigoʼning programmatik benchmarkʼiga uzatiladi. `benchstat` versiyasi `golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`; `natija/benchstat-version.txt` tekshirilgan binary maʼlumoti.

Mashina: Intel i5-12450H, Linux amd64, Go 1.27.4, CPU2 (P-core1, HT sibling CPU3). Boshqa agent benchmarkʼi CPU6 ga bogʻlangan edi; CPU2 ga bogʻlangan boshqa benchmark topilmadi. Fonda yt-queue active. `natija/muhit.txt` — sana, toʻliq CPU modeli, har aylanish load averageʼi. `natija/first-pass/` — qisqaroq namunalar bilan dastlabki tekshiruv; shovqinli oʻlchamlar sabab takrorlangan. Yakuniy raqamlar pastdagi jadvalga xom fayllardan yozilgan.

| n=q | qayta skan mediana | prefix mediana | skan doubling | prefix doubling |
|---|---|---|---|---|
| 64 | 1.542 µs | 0.199 µs | — | — |
| 128 | 5.076 µs | 0.371 µs | 3.29 | 1.87 |
| 256 | 17.805 µs | 0.724 µs | 3.51 | 1.95 |
| 512 | 68.603 µs | 1.385 µs | 3.85 | 1.91 |
| 1024 | 256.414 µs | 2.640 µs | 3.74 | 1.91 |
| 2048 | 1029.961 µs | 5.524 µs | 4.02 | 2.09 |
| 4096 | 4104.865 µs | 11.640 µs | 3.99 | 2.11 |
| 10000 | 24034.685 µs | 28.081 µs | — | — |

4096 da benchstat ±6% / ±3%, p=0.000, n=10; 10000 da ±5% / ±8%. `p=0.000` yaxlitlangan, nol ehtimol degani emas. Yakuniy sweepʼdagi barcha ± ustunlari 9% dan oshmadi; birinchi sweepʼda 14% gacha edi. Shuning uchun takrorlandi.


4096 ta int kirish 32768 bayt (32 KiB), 4096 ta `[2]int` soʻrov 65536 bayt. Bitta kirish L1 hajmidan kichik; bu natija barcha katta datasetlar uchun universal nisbat emas. 10000 son kirish 80000 bayt, soʻrovlar 160000 bayt. Prefixning mantiqiy hajmi `(n+1)*8`; `B/op` allocator oʻlcham sinfi tufayli kattaroq (4096 da 40960 bayt). DSA-A.01: xotira tartibi va hajmi vaqt nisbatini oʻzgartiradi.

## Production: classic histogram — prefix

Prometheus classic histogramʼida `le` = **less than or equal**. Har yuqori chegara undan oshmagan kuzatuvlarning barchasini qamraydi. Chegaralar 0.1, 0.3, 1 sekund, kuzatuvlar 0.05, 0.09, 0.2, 0.7: ichki alohida sanoqlar `[2,1,1]`, chiqadigan yigʻma sanoqlar `[2,3,4]`.

Aniq versiya: [client_golang v1.23.2 histogram.go L809–815](https://github.com/prometheus/client_golang/blob/v1.23.2/prometheus/histogram.go#L809-L815). Oʻqilgan manba aynan `cumCount += atomic.LoadUint64(&coldCounts.buckets[i])` qiladi. `_video/histogram/` shu versiyani yuklab haqiqiy collectorʼni ishga tushiradi; oʻz `go.mod`/`go.sum` bor:

```sh
(cd _video/histogram && go run .)
cat natija/histogram.txt
```

```text
# HELP latency_seconds Sinov latency.
# TYPE latency_seconds histogram
latency_seconds_bucket{le="0.1"} 2
latency_seconds_bucket{le="0.3"} 3
latency_seconds_bucket{le="1"} 4
latency_seconds_bucket{le="+Inf"} 4
latency_seconds_sum 1.04
latency_seconds_count 4
```

`+Inf` barcha kuzatuvlar, `_count` bilan bir xil. 0.1 va 0.3 bucketʼlarini qoʻshish ikki kuzatuvni ikki marta sanaydi. `(0.1,0.3]` intervali `3−2=1`. Bu gaplar classic histogramʼning `le` qatorlariga tegishli; native histogram encodingʼiga daʼvo qilinmaydi. `_sum` toʻrt davomiylik yigʻindisi, alohida sanoq emas.

## bozor: kunlik tushum

GB-5.04 dagi `GROUP BY` + `SUM` bilan buyurtma qatorlaridan kunlik jami olinadi: **rollup**. Kun chegarasi va vaqt zonasi kelishiladi; savdosiz kunga nol qoʻyiladi; qaytarish manfiy yozuv boʻlishi mumkin. `RevenuePrefix(days []int64)` qiymatlarni tiyinda yigʻadi. Daromad snapshotʼi oʻzgarsa, prefix ham qayta quriladi. Bu papka bozor bazasiga yozmaydi; kunlar oldindan tartiblangan kichik kirish bilan ishlaydi. Yigʻindilar int64ʼga sigʻishi kirish sharti; universal overflow himoyasi deb qabul qilmang.

## Manbalar

- Asl masala: https://leetcode.com/problems/range-sum-query-immutable/
- Asl masala: https://leetcode.com/problems/subarray-sum-equals-k/
- Asl masala: https://leetcode.com/problems/product-of-array-except-self/
- [USACO Guide: Prefix Sums](https://usaco.guide/silver/prefix-sums), [Difference Arrays](https://usaco.guide/silver/more-prefix-sums#difference-arrays): recurrence, interval farqi, ikki chegara hodisasi.
- [Prometheus histogram amaliyoti](https://prometheus.io/docs/practices/histograms/): classic bucket cumulative, qoʻshilganda takror sanash.
- [Prometheus client_golang v1.23.2](https://github.com/prometheus/client_golang/blob/v1.23.2/prometheus/histogram.go#L809-L815): bajarilgan source.
- [Go: testing.B.Loop](https://go.dev/blog/testing-b-loop), [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat): usul, mediananing ishonch oraligʻi va p qiymati.
