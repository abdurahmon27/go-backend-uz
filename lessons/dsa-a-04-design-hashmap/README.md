# DSA-A.04 · Amortized narx: `append` va hash jadval qanday oʻsadi

Oʻsadigan hash jadvalda bitta `Put` baʼzan butun jadvalni koʻchiradi, lekin har qanday n ta `Put` jami
**O(n)** koʻchirish qiladi (n > 0 da `Moved < 2n + log₂n`): bu koʻchirishlar uchun **amortized O(1)** —
ehtimolsiz kafolat. Bitta savatga hamma kalit tushmasligi esa
hash'ga bogʻliq: **expected O(1)** — hash yaxshi tarqaladi degan farazda seed boʻyicha oʻrtacha. Go'ning `append`i va map'i aynan shu ikki gʻoya
ustida qurilgan. `Put` — ikkalasi birga: **expected amortized O(1)**.

[Video / yozma dars](https://haywan.uz/lab/youtube/dsa#dsa-a-04) ·
[Oldingi DSA-B.05](../dsa-b-05-prefix-sum) ·
[Tayanch DSA-B.01: Go map ichida](../dsa-b-01-group-anagrams) ·
[DSA-A.07: oracle va stress](../dsa-a-07-longest-consecutive) ·
[DSA-A.03: doubling](../dsa-a-03-contains-duplicate) ·
[GB-2.01: slice va append](../gb-2-01-slice) ·
[GB-2.02: map](../gb-2-02-map-qidirish).
Keyingi: DSA-B.06 — Stack va monotonic stack.

## Masala, oʻz soʻzlarimiz bilan

**LeetCode 706. Design HashMap.** Go'ning `map`idan foydalanmay `MyHashMap` turini yozing:

- `Constructor()` — boʻsh jadval;
- `Put(key, value)` — kalitga qiymat yozadi; kalit bor boʻlsa, qiymat almashtiriladi;
- `Get(key)` — qiymatni qaytaradi, kalit yoʻq boʻlsa `-1`;
- `Remove(key)` — kalitni oʻchiradi (yoʻq kalitni oʻchirish xato emas).

Bizning misol (bozor: mahsulot ID → qoldiq): `Put(1037, 7)`, `Put(1037, 5)`, `Get(1037)` → `5`; `Get(9999)` → `-1`.

Asl masala: https://leetcode.com/problems/design-hashmap/ (bepul). Asl shartda kalit va qiymat 0 … 10⁶, chaqiruvlar
10⁴ tagacha. LeetCode shablonida receiver nomi `this`; biz Go'da odatiy qisqa nom `m` ni oldik — imzo bir xil.

## Qanday taniladi

- Kalitlar **kichik zich oraliqda** (0 … 10⁶): `[1_000_001]int` massiv — 8 MB, har amal bitta indeks. Asl masalada
  bu ham oʻtadi (DSA-B.01 qoidasi: zich kalit → massiv).
- Kalitlar **keng** (bozor'da `int64` ID, buyurtma raqami, idempotency kaliti) va **soni oldindan nomaʼlum**, koʻp
  `Put`/`Get` → **hash jadval**, va u **oʻsishi** kerak: savatlar soni yozuvlar bilan birga ikki barobar.
- Kalitlarni **tashqaridan kelgan soʻrov tanlasa** → hash **seed bilan** boʻlsin (`hash/maphash`), aks holda
  hujumchi hamma kalitni bitta savatga tushiradi.

`JADVAL.md` — cheklov → yondashuv jadvalining shu darsdagi snapshot'i (pastda DSA-A.04 qatori).

## Kod

| Fayl | Nima |
|---|---|
| `hashmap.go` | `MyHashMap`: separate chaining (`buckets [][]entry`), `n > len(buckets)` boʻlganda ×2 `grow`, `maphash` seed'li `index`, `Moved` sanogʻi, `Buckets()`. **Starter** — videoning oxiridagi kod: `Remove` jadvalni kichraytirmaydi. |
| `oracle.go` | `pairMap`: hamma yozuv bitta slice'da, har amal hammasini koʻradi — sekin, lekin aniq oracle (DSA-A.07). |
| `variants.go` | `countMap`: oʻlchov uchun nusxa — oʻsish qoidasi (`royxat`, `yoq`, `plyus` = +8, `karra` = ×2) va indeks (`key % len` yoki seed) tanlanadi, solishtirish va koʻchirishlar sanaladi. |
| `main.go` | `go run . sanoq …`, `osish`, `hujum 1024`, `seed 1024`. |
| `_video/xato` | koʻp uchraydigan xato: `grow`da qayta joylash oʻrniga `copy`. |
| `_video/append` | `[]int64` ga append: cap har oʻzgarganda len, cap va koʻchgan elementlar. |
| `_video/kichraymaydi` | Go map'idan hamma kalit oʻchirilgach ham xotira qaytmaydi. |
| `bigo/`, `stress/` | DSA-A.03 va DSA-A.07 dan aynan koʻchirilgan (har papka mustaqil). |
| `tekshiruv_test.go` | tekshiruv (pastda), `bench_test.go` — videodagi oʻlchovlar. |

## Ishga tushirish va haqiqiy chiqishlar

Go versiyasi: `GOTOOLCHAIN=go1.27.4`, `go.mod` dagi `go 1.27` — DSA trekining konvensiyasi. `CGO_ENABLED=0`, gcc kerak emas.

**Amallar soni** (deterministik; amal = bitta kalit solishtirish yoki oʻsishda bitta yozuvni koʻchirish; indeks `key % len`):

```text
$ go run . sanoq royxat yoq
     n     roʻyxat nisbat    oʻsmaydi nisbat
  1024      523776      -       65475      -
  2048     2096128   4.00      261502   3.99
  4096     8386560   4.00     1048102   4.01
  8192    33550336   4.00     4194629   4.00
 16384   134209536   4.00    16777892   4.00
 32768   536854528   4.00    67111290   4.00
 65536  2147450880   4.00   268409455   4.00

$ go run . sanoq plyus karra
     n    +8 savat nisbat          ×2 nisbat
  1024       66153      -        1778      -
  2048      263386   3.98        3594   2.02
  4096     1051139   3.99        7140   1.99
  8192     4199283   3.99       14259   2.00
 16384    16787415   4.00       28578   2.00
 32768    67129549   4.00       57385   2.01
 65536   268476216   4.00      114686   2.00
```

Roʻyxat (oracle) — n(n−1)/2 solishtirish; 8 savatli, oʻsmaydigan jadval undan 8 barobar kam, lekin baribir n².
+8 savat qoʻshib oʻsish ham n²: oʻsishlar soni n/8, har biri hamma yozuvni koʻchiradi. Faqat ×2 — chiziqli.

**MyHashMap'ning oʻz sanoqlari:**

```text
$ go run . osish
        n  savatlar     Moved Moved/n   bittada
    10000     16384     16387    1.64      8193
   100000    131072    131078    1.31     65537
  1000000   1048576   1048585    1.05    524289
  1048576   1048576   1048585    1.00    524289
  1048577   2097152   2097162    2.00   1048577
```

`bittada` — bitta `Put` ichida koʻchirilgan eng koʻp yozuv. 2²⁰ dan bitta ortiq kalit: shu bitta `Put` 1 048 577
yozuvni koʻchiradi, `Moved/n` ikkidan sal oshadi (`2.00` — yaxlitlangan). Aniq chegara: oʻsish `n = L+1` da boshlanib L+1 yozuvni koʻchiradi,
L = 8, 16, …; koʻchirishlar 9, 17, 33, …; ularning yigʻindisi `2·L_oxirgi + oʻsishlar soni` dan kichik, `L_oxirgi < n` — demak
`Moved < 2n + log₂n`. `TestOsish` aniq yigʻindini, jumladan n = 2²⁰+1 ni tekshiradi. Oʻsishsiz `Moved=0`.

**Xato: copy bilan oʻsish** — savatlar eski indeksida qoladi:

```text
$ go run ./_video/xato
savatlar: 16
Get(3) = 300
Get(9) = -1
```

3 % 8 = 3 % 16 = 3 — topiladi; 9 % 8 = 1 da qoldi, `Get` esa 9 % 16 = 9 ga qaraydi.

**append qanday oʻsadi** (`[]int64`, go1.27.4):

```text
$ go run ./_video/append
     len      cap   koʻchdi
       1        4         0
       5        8         4
       9       16         8
      17       32        16
      33       64        32
      65      128        64
     129      256       128
     257      512       256
     513      848       512
     849     1280       848
    1281     1792      1280
    1793     2560      1792
    2561     3408      2560
jami koʻchdi 7500, n 3000, nisbat 2.50

$ go run ./_video/append 1000000 | tail -2
  843777  1055744    843776
jami koʻchdi 4154012, n 1000000, nisbat 4.15
```

`runtime/slice.go` `nextslicecap` (go1.27.4 L326–L357): bittadan qoʻshishda eski cap < 256 → ×2; aks holda
`newcap += (newcap + 3*256) >> 2` (×2 dan ×1.25 ga silliq oʻtish). 512 → 832, keyin `growslice` baytlarni size
class'ga yaxlitlaydi (`[]int64` uchun `et.Size_ == goarch.PtrSize` tarmogʻi, L217–L222, `roundupsize` L220): 832·8 = 6656 → 6784 bayt (`internal/runtime/gc/sizeclasses.go` class 49) → **848**.
`newLen > 2*oldCap` boʻlsa `nextslicecap` darhol `newLen`ni tanlaydi. Nol oʻlchamli elementlar alohida yoʻldan oʻtadi.
`nextslicecap` faqat *taklif*: `growslice` kichik ajratmalarni size class'ga, kattalarini sahifaga yaxlitlaydi; 256 dan kichik
cap ham har doim aniq ×2 emas (`make([]int64, 17)` + append → cap 36; 3 baytli struct'lar 3 → 8). `[]int64` da
256 gacha size class'lar aniq ikkining darajasi boʻlgani uchun jadvalda ×2 koʻrinadi (GB-2.01: «odatda, kafolat emas»).

Shu bittadan, oʻzgarmas oʻlchamli `int64` qoʻshish misolida koʻchirish/n: ×2 oʻsishda ≤ 2, ×1.25 dan katta oʻsishda ≤ 5 (har qadam oldingisidan kamida 1.25 marta katta:
oldingi koʻchirishlar geometrik qator 1 + 0.8 + 0.8² + … = 5 dan oshmaydi). Oʻlchangan (`natija/append-nisbat.txt`):

| n | 10³ | 10⁴ | 10⁵ | 843 777 | 10⁶ | 1 055 745 | 10⁷ |
|---|---|---|---|---|---|---|---|
| koʻchirish / n | 1.87 | 3.24 | 4.02 | 4.92 | 4.15 | 4.93 | 4.92 |

Nisbat arra tishli: oʻsishdan keyin eng katta (≈ 4.9), keyingi oʻsishgacha kamayadi; 5 ga yaqinlashadi, oshmaydi.
Birinchi qator `1 4` haqida: Chuqurroq.

**Hujum kalitlari** (0, 2²⁰, 2·2²⁰, …; savatlar soni 2 ning darajasi va 2²⁰ dan oshmasa, `key % len` = 0).
Ikkala variant ham bitta kod (`countMap`, ×2 oʻsish), farqi faqat indeks:

```text
$ go run . hujum-sanoq            # solishtirishlar: key%len deterministik, seed ustuni oʻzgaradi
     n  key%len/Put     seed/Put
  1024       511.50         0.78
  2048      1023.50         0.79
  4096      2047.50         0.76
  8192      4095.50         0.75
 16384      8191.50         0.74
 32768     16383.50         0.75
 65536     32767.50         0.75

$ bash natija/median.sh hujum     # 10 aylanish medianasi (natija/doubling.txt, olchov.sh yozadi)
       n         ms  nisbat
    1024      0.227       -
    2048      0.829    3.65
    4096      3.166    3.82
    8192     12.447    3.93
   16384     51.211    4.11
   32768    202.098    3.95
   65536    804.070    3.98

$ bash natija/median.sh seed
       n         ms  nisbat
    1024      0.082       -
    2048      0.163    1.98
    4096      0.341    2.10
    8192      0.700    2.05
   16384      1.478    2.11
   32768      3.361    2.27
   65536      7.976    2.37
```

`go run . hujum 1024` / `go run . seed 1024` — bitta ishga tushirish (DSA-A.03 `bigo.Doubling`); bitta qatordagi
nisbat yuklamaga qarab sakraydi, shuning uchun videoda 10 aylanish medianalari. Seed'li variantda solishtirishlar
har Put'ga ~0.75 da qoladi (yuqoridagi sanoq), katta n da vaqt nisbati 2 dan sal koʻp (2.3–2.4): 65 536 kalitning
savatlari va yozuvlari keshdan chiqadi (DSA-A.01) va har savatning birinchi `append`i alohida kichik ajratish qiladi.

**Go map kichraymaydi:**

```text
$ go run ./_video/kichraymaydi
boshida:            0.2 MiB
1 mln kalit:       36.3 MiB, len 1000000
hammasi oʻchdi:    36.3 MiB, len 0
yangi boʻsh map:    0.3 MiB, len 0
```

## Oʻlchovlar

`bash olchov.sh 6`: sanoqlar bir marta (seed'li solishtirishlar oʻzgaradi); vaqtlar 10 aylanishda navbat bilan (interleaved), variantlar
tartibi har aylanishda almashadi (toq: ours/mod oldin, juft: gomap/seed oldin): `BenchmarkPut`, `BenchmarkHujum`
(`-benchtime 3x -benchmem`), `BenchmarkMaxPut` (`-benchtime 1x`: bitta namuna = bitta qurish), keyin `hujum` va `seed`
doubling. `b.Loop`, kalitlar oldindan tayyor (vaqtga kirmaydi). benchstat `golang.org/x/perf
v0.0.0-20261117185222-4febdb082b2c`. Xom fayllar `natija/`: `muhit.txt`, `bench.txt`, `put.txt`, `hujum.txt`,
`maxput.txt`, `doubling.txt`, `benchstat-*.txt`. Oldingi ikki oʻtish (`natija/first-pass/`, `natija/pass2/`) kuchli
yuklama ostida (loadavg 15–17) va hujum A/B'da ikki xil kod bilan oʻlchangan; ular saqlangan, lekin qoʻshilmagan.

| Daʼvo | Natija (mediana ± 95 % CI, n = 10) | Fayl |
|---|---|---|
| 2²⁰ ta `Put`, oʻrtacha bitta | MyHashMap **179.5 ns ± 9 %**, Go map 75.9 ns ± 10 % (p = 0.000) | `benchstat-put.txt` |
| eng sekin bitta `Put` (GC oʻchiq), n = 2¹² … 2²⁰ | MyHashMap 69 µs → 448 µs → 1.68 ms → 7.6 ms → **37.6 ms ± 12 %**; Go map 22.7 → 30.5 → 39.8 → 46.2 → **56.1 µs** | `benchstat-maxput.txt` |
| hujum, n = 8192 | `key % len` **12.3 ms ± 10 %**, seed **0.77 ms ± 9 %**, −93.8 % (p = 0.000) | `benchstat-hujum.txt` |
| hujum doubling | `key % len` nisbat 3.65 … 4.11; seed 1.98 … 2.37 | `doubling.txt`, `median.sh` |
| tebranish (yarmida kichrayish) | 4000 amalda 2 048 000 koʻchirish; toʻrtdan birida — 0 | `checker-probes.txt` |

Eng sekin `Put`: MyHashMap har ×4 n da ×4 atrofida (6.5, 3.8, 4.5, 4.9) — bitta `Put` butun jadvalni koʻchiradi,
O(n). Go map n ×256 boʻlganda ×2.5: bitta oʻsish ≤ 1024 slotli bitta jadval (896 yozuv), directory'ning
ikki barobar boʻlishi (jadval koʻrsatkichlari massivi), kesh va sahifa xatolari ham vaqtga taʼsir qilishi mumkin. Bitta qurishning max'i
shovqinli (Go map 2²⁰ da ±176 %: 10 namunadan ikkitasi 155 va 229 µs) — shuning uchun mediana va «taxminan».
GC: `taskset` bitta yadro = `GOMAXPROCS=1`, GC ishi Put bilan bitta yadroda; prototipda GC yoqiq holda Go map'ning
max'i 8 ms gacha yetdi (GC bosqichi), shuning uchun faqat `BenchmarkMaxPut` qurishida `debug.SetGCPercent(-1)`; oʻrtacha Put va hujumda GC yoqiq.

**Mashina** (`natija/muhit.txt`): go1.27.4 linux/amd64, i5-12450H, `taskset -c 6` (P-yadro, HT qoʻshnisi cpu7; boshqa
benchmark bu yadroga bogʻlanmagan, `ps` + `taskset -cp` bilan tekshirildi), `GOMAXPROCS=1`. Render navbati
(`yt-queue`) **faol** edi butun oʻlchov davomida; loadavg 2.38 oldin → 2.98 … 4.18 aylanishlarda → 3.78 keyin.
Navbat toʻxtatilmadi.

## Haqiqiy kodda qayerda

- **append:** go1.27.4 `src/runtime/slice.go` `nextslicecap` L326–L357 (yuqorida) va `growslice` L178–L287
  (size class yaxlitlash L233, eski elementlarni koʻchirish `memmove` L284).
  https://github.com/golang/go/blob/go1.27.4/src/runtime/slice.go#L326-L357
- **Go map oʻsishi:** go1.27.4 `src/internal/runtime/maps/table.go` L20 `const maxTableCapacity = 1024`;
  `rehash` L1208–L1231: `newCapacity := 2 * t.capacity`, ≤ 1024 boʻlsa `t.grow`, aks holda `t.split` (ikki yangi
  1024 slotli jadval). `group.go` L20 `maxAvgGroupLoad = 7` (7/8 byudjetga oʻchirilgan slot belgilari ham kiradi; 1024 slotda ≤ 896 tirik yozuv).
  `map.go` L86–L123 «Growth»: «In order to support incremental growth, the map splits its contents across multiple
  tables … The maximum size of a single grow is limited by limiting the maximum size of a table». Shuning uchun
  bitta oʻsish ≤ 896 yozuvni koʻchiradi (split paytida yana directory ikki barobar boʻlishi mumkin —
  `installTableSplit` map.go L382–L404 — bu oʻsadigan jadval koʻrsatkichlari massivi, toʻliq Put vaqti chegarasi emas).
  https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/table.go#L1208-L1231
- **Go map kichraymaydi:** `table.Delete` (table.go L478) slotni boʻsh yoki «deleted» (tombstone) qiladi, jadvalni
  kichraytirmaydi; `clear` ham directory'ni qisqartirmaydi (`map.go` L780 `// TODO: shrink directory?`).
  Yuqoridagi `_video/kichraymaydi` chiqishi. Ochiq muhokama: https://github.com/golang/go/issues/20135
- **Seed:** `hash/maphash` — `MakeSeed`, `Comparable[T comparable](seed, v) uint64` (Go 1.24+), «Each different
  instance of a hash table … should use its own Seed» (`go doc hash/maphash`). Go map'ning oʻzi ham har map'ga
  tasodifiy seed oladi (DSA-B.01, map.go).

## Chuqurroq: nega birinchi qatorda `len 1, cap 4`?

go1.27.4 kompilyatori qochmaydigan (escape qilmaydigan) slice uchun birinchi `append`da 32 baytlik **stekdagi**
buferni ishlatadi (`src/cmd/compile/internal/ssagen/ssa.go` L3925–L3945): `[]int64` uchun 4 element. Shuning uchun
`_video/append`da cap 1 dan emas, 4 dan boshlanadi. Slice keyinroq heap'ga chiqadigan boʻlsa, kompilyator
`growsliceBuf` bilan bufer ichida size class zinapoyasidan bittadan yuradi: `go build -gcflags=-m` va global
oʻzgaruvchiga yozilgan slice bilan oʻlchaganimizda cap 1, 2, 3, 4, 8, 16 … chiqdi. 32 baytdan keyin har doim
`growslice` qoidasi (yuqorida).

## Chuqurroq: Put va Remove aralash boʻlsa nega baribir amortized O(1)

Faqat `Put` boʻlsa yigʻindi yetadi (9 + 17 + 33 + … < 2n + log₂n, n > 0). `Remove` ham kichraytirsa, potensial usul kerak (CLRS 4-nashr
§16.4): yuklama α = n / savatlar. Φ = 2n − savatlar (α ≥ ½ da) va Φ = savatlar/2 − n (α < ½ da) deb olinsa, har oddiy
`Put`/`Remove` Φ ni koʻpi bilan bir necha birlikka oʻzgartiradi, oʻsish (α ≈ 1 → ½) va toʻrtdan birda kichrayish
(α < ¼ → ½) esa Φ dan oʻz koʻchirishiga yetadigan birlikni oladi: har amalning amortized narxi O(1) (koʻchirishlar
uchun). Yarmida kichraytirilsa, kichrayish α ≈ ½ da keladi, u yerda Φ ≈ 0: koʻchirishni toʻlashga hech narsa
yigʻilmagan, kichrayishdan keyin esa α ≈ 1 — keyingi `Put` darhol yana oʻstiradi. Shuning uchun tebranish (`TestVazifaTebranish`: 4000 amalda 2 048 000 koʻchirish) yuz beradi. Savatlar soni doim
≤ 4n + 8 (xotira ham O(n)).

Kalit solishtirishlari esa hash'ga bogʻliq: hash yaxshi tarqaladi degan farazda qidirilayotgan kalit savatida oʻrtacha ≤ 1 + α ≤ 2 yozuv (seed
boʻyicha kutiladi, kalitlar seed'ni bilmasdan tanlangan boʻlsa). Shuning uchun `Put`/`Remove` — **expected
amortized O(1)**, `Get` — expected O(1). Go'ning `maphash`i isbotlangan universal oila emas, lekin hujjati aynan shu
maqsadni aytadi (`src/hash/maphash/hasher.go` L108–L117: «hash flooding … an unpredictable Seed that varies from
one hash table to another mitigates this attack»).

## Ishda boshqacha yozilardi

- LeetCode shabloni `Constructor() MyHashMap` qiymat qaytaradi, metodlar esa pointer receiver: qiymatni nusxalasangiz,
  ikki nusxa bitta `buckets` slice'ini boʻlishadi (GB-2.01). Ishda — `func New() *MyHashMap`.
- «Topilmadi» uchun `-1` — LeetCode kontrakti; Go'da `Get(key) (int, bool)` (comma-ok, GB-2.02) odatiy.
- Videoning birinchi `index`i (`key % len`) manfiy kalitda manfiy indeks berib panic qiladi; seed'li `index` har
  qanday `int` uchun ishlaydi (`uint64` hash).
- `Moved` — oʻqitish uchun ochiq sanagich; ishda metrika sifatida (masalan, `Stats()` metodi) beriladi.
- LeetCode'ning Go versiyasi `maphash.Comparable` (Go 1.24+) ni qoʻllamasa: `maphash.Hash` + `SetSeed` va kalitning
  8 baytini `Write` qiling (Go 1.14+) — gʻoya oʻsha.

## Vazifa va tekshirish

[TASK.md](TASK.md): `Remove` jadvalni kichraytirsin — yozuvlar savatlarning toʻrtdan biridan kam qolsa ×½
(8 dan kam emas), qayta joylash `Moved`ga qoʻshilsin.

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test .           # starter: FAIL — TestVazifaKichrayish
(cd solution && GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...)   # ok
```

Tekshiruv (`tekshiruv_test.go`) vaqt oʻlchamaydi; hash taqsimoti testlari ehtimolli:

- `TestMasala706` — bizning misol; `TestOracle` — `stress.Check` 2 × 1000 tasodifiy amallar ketma-ketligi
  (kalitlar 0 … 19 va 0 … 499: takror, yangilash, yoʻq kalitni oʻchirish, oʻsish va kichrayish) `pairMap` oracle bilan;
- `TestOsish` — n kalitdan keyin savatlar aynan ≥ n boʻlgan eng kichik 8·2ᵏ, `Moved = Σ(8·2ᵏ+1)` (0, 1, 8 va oʻsish chegaralari ham tekshiriladi);
- `TestHujum` — 2²⁰ ga karrali 8192 kalitda eng uzun savat ≤ 32 (`key % len` da 8192 boʻladi; seed tasodifiy, lekin
  ideal bir tekis mustaqil hash modelida, 8192 kalit 8192 savatda: bitta savatda ≥ 33 kalit boʻlish ehtimoli ≤ 8192 · C(8192, 33) / 8192³³ < 10⁻³³ — amalda nol)
  va ikki yangi jadval 64 kalitni bir xil joylashtirmasligi (seed'siz qatʼiy hash shu yerda yiqiladi; tasodifan bir
  xil chiqish ehtimoli (1/8)⁶⁴);
- `TestVazifaKichrayish` — 16 384 kalit birma-bir oʻchirilganda **har `Remove`dan keyin** savatlar soni aynan
  qoidadagidek (`n < len/4` → ÷2, ≥ 8; 10 kalit qolganda 32), qolganlar topiladi, oʻchirilganlar `-1`,
  kichrayishlarda `Moved` ≥ 4000 ga oshadi, hammasi oʻchsa savatlar aynan 8;
- `TestVazifaTebranish` — endi oʻsgan chegarada (1025 kalit, 2048 savat) `Remove, Remove, Put, Put` × 1000: koʻpi
  bilan 4000 koʻchirish. Yarmida kichraytirilsa 2 048 000 koʻchirish boʻladi va test yiqiladi.

Tekshiruv rad etadigan notoʻgʻri yechimlar (sinab koʻrilgan, `natija/checker-probes.txt`): kichrayish `len/2`, `len/3`,
`len/8` yoki `<=` da; ÷4 kichrayish; savatlarni qayta joylamay kesish (`buckets[:len/2]`); kichrayishda `Moved`
sanalmasa; `n--` unutilsa; 8 dan pastga kichrayish; indeks `key % len` yoki seed'siz qatʼiy hash; oʻsish +8.

## Manbalar

- LeetCode 706. Design HashMap — https://leetcode.com/problems/design-hashmap/ (bepul; `natija/links.json`).
- Go manbasi, go1.27.4 tegi: `runtime/slice.go`, `internal/runtime/maps/{map,table,group}.go`,
  `internal/runtime/gc/sizeclasses.go`, `cmd/compile/internal/ssagen/ssa.go` (havolalar yuqorida;
  `$(go env GOROOT)/src` dagi fayllar bilan bir xil).
- `hash/maphash` — https://pkg.go.dev/hash/maphash ; Go blog «Faster Go maps with Swiss Tables» — https://go.dev/blog/swisstable
- Amortizatsiya (aggregate usul, dinamik jadval, toʻrtdan birda kichraytirish): CLRS 4-nashr, 16-bob (Amortized
  Analysis, §16.4 Dynamic tables); MIT 6.006 Spring 2020, Lecture 2/4 (dynamic arrays, hashing).
- Hash flooding: Klink & Wälde, «Efficient Denial of Service Attacks on Web Application Platforms», 28C3 (2011);
  Go: https://go.dev/issue/25237 (map seed'ini almashtirish; map.go L784–L785 dagi izohda havola).
