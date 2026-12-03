# DSA-A.07 · Cheklovdan yondashuvgacha: brute force oracle, stress test va fuzz

Kurs: **DSA + LeetCode (Go'da)** · dars 4 · video: YouTube'dagi "Golang DSA #4" (kanaldagi "DSA + LeetCode" playlist'i) ·
yozma dars: [haywan.uz/lab/youtube/dsa#dsa-a-07](https://haywan.uz/lab/youtube/dsa#dsa-a-07)

> **Go versiyasi.** Go 1.27 (`go.mod`: `go 1.27`; oʻlchovlar `GOTOOLCHAIN=go1.27.4`). `testing.F` (fuzz) Go 1.18'da,
> `max` Go 1.21'da, `for i := range n` Go 1.22'da, `b.Loop` Go 1.24'da qoʻshilgan.

Oldingi DSA darsi: [`dsa-a-01-kesh`](../dsa-a-01-kesh) (protsessor keshi: ketma-ket va aralash oʻqish) · undan oldin:
[`dsa-a-03-contains-duplicate`](../dsa-a-03-contains-duplicate) (Big O, doubling, `bigo`),
[`dsa-a-02-two-sum`](../dsa-a-02-two-sum) (benchmark, `benchstat`, oracle) · keyingi: [`dsa-b-01-group-anagrams`](../dsa-b-01-group-anagrams) (hash va Go map ichida).
Kerakli Go darslari: [`gb-1-08-birinchi-test`](../gb-1-08-birinchi-test) (`go test`, jadvalli test, `t.Run`),
[`gb-1-06-for-sikl`](../gb-1-06-for-sikl) (`for shart { }`, `range n`, `continue`),
[`gb-2-02-map-qidirish`](../gb-2-02-map-qidirish) (map, yoʻq kalit → `false`),
[`gb-3-04-generics`](../gb-3-04-generics) (generics, `comparable`) — videolari kanaldagi "Go backend" playlist'ida.

**Bu darsdan keyin:** n, vaqt byudjeti va shu mashinada oʻlchangan amal narxidan maqsad murakkablikni taxmin
qilasiz ([JADVAL.md](JADVAL.md)), birinchi boʻlib sekin, lekin toʻgʻriligi koʻrinib turgan yechimni yozasiz va uni
**oracle** qilib tez yechimni **stress test** (`stress/` paketi) va **fuzz test** (`testing.F`) bilan tekshirasiz.
`stress/` va `JADVAL.md`ni keyingi DSA darslari oʻz papkasiga koʻchiradi.

## Masala (oʻz soʻzlarimiz bilan)

**Asl masala:** [LeetCode 128. Longest Consecutive Sequence](https://leetcode.com/problems/longest-consecutive-sequence/)
(bepul) — imzo asl masaladagidek: `func longestConsecutive(nums []int) int`.

`nums` — mahsulot sotilgan kunlarning raqamlari: tartibsiz, takrorlari bilan. Ketma-ket kunlarning eng uzun zanjiri
necha kun? `[5 1 9 3 2 4 9]` → `5` (1, 2, 3, 4, 5); `[]` → `0`; `[-2 -1 0 10]` → `3`. Asl masalada n ≤ 10⁵, qiymatlar
−10⁹ … 10⁹, va O(n) vaqtli yechim soʻraladi (shartni havoladan oʻqing).

### Qanday taniladi

- n ≤ 10⁵ → har juftlik n²/2 ≈ 5·10⁹ amal: bitta ketma-ket solishtirish narxida shu noutbukda taxminan 2–3 soniya
  (DSA-A.03 da xuddi shu 5·10⁹ solishtirish 1,55 s oʻlchangan edi) → taxminiy bir soniyalik byudjetda **O(n log n) yoki O(n)** nomzod ([JADVAL.md](JADVAL.md)); vaqt amal va mashinaga bogʻliq.
- «ketma-ket», «zanjir», kirish tartibsiz → **saralab yonma-yon qilish** (O(n log n)) yoki **set + faqat zanjir
  boshidan yurish** (O(n)).
- Takrorlar bor deyilgan → saralangan oʻtishda takror qiymat zanjirni na uzaytiradi, na uzadi (videodagi xato).

## Papka

| Fayl | Nima |
|---|---|
| `longest.go` | videodagi uch yechim: `longestBrute` (oracle, O(n³)), `longestSort` (O(n log n), tuzatilgan), `longestConsecutive` (set, O(n)) |
| `longest_test.go` | videodagi testlar: `TestMisollar`, `TestStress` (oracle bilan), `FuzzLongest` |
| `testdata/fuzz/FuzzLongest/38b458c678c40a0b` | fuzzer topgan kirish `[5 4 3 4]`: endi regressiya testi (`go test -count=1` keshsiz tekshiradi) |
| `stress/stress.go` | **yangi**: `Check[In any, Out comparable](t, seed, runs, gen, fast, oracle)` va `Ints(r, n, lo, hi)` |
| `bigo/bigo.go` | DSA-A.03 dagi doubling asbobi, oʻzgarishsiz koʻchirilgan |
| `main.go` | `go run . brute|sort|set <n0>` → doubling jadvali; kirish `shuffledDays(n)`: 0 … n−1 aralash (bitta uzun zanjir) |
| `bench_test.go` | `BenchmarkAmal` (bitta solishtirish narxi), `BenchmarkLongest` (n = 10⁵, sort va set) |
| `JADVAL.md` | **yangi**: cheklov → yondashuv jadvali, amal narxlari shu mashinada |
| `pairs.go` | **vazifa** (LeetCode 1679): `maxOperations` — hozir `0` qaytaradi |
| `tekshiruv_test.go` | vazifa tekshiruvi: misollar, stress (oracle `maxOperationsBrute`), fuzz kirishlari, kod shakli |
| `_video/xato/` | videodagi xatoli holat: takror kunni hisobga olmaydigan `longestSort` |
| `_video/sanash/` | brute'ning solishtirishlarini sanaydi (vaqt emas) |
| `natija/` | hamma xom oʻlchovlar va skriptlar (`olchov.sh`, `olchov2.sh`, `median.sh`) |
| `solution/` | vazifa javobi bilan toʻliq nusxa (oʻz `go.mod`'i bilan) |

## Videodagi buyruqlar va natijalari

Hammasi shu papkada, `GOTOOLCHAIN=go1.27.4`, `CGO_ENABLED=0`, i5-12450H. Xom chiqish: `natija/video.txt`,
`natija/fuzz-xato.txt`. Fayl nomlari: `-render` — render ishlayotganda, `-tinch` — render yoʻq paytda; mashina va
yuklama yozuvi `natija/muhit*.txt`, `natija/yuklama*.txt`.

**1. Bitta amal narxi.** `taskset -c 4` testni 4-yadroga bogʻlaydi, `-run '^$'` oddiy testlarni oʻtkazib yuboradi:

```
$ taskset -c 4 go test -run '^$' -bench Amal .
BenchmarkAmal 	    2650	    425270 ns/op
ok  	dsa	1.131s
```

Bir chaqiruv = 1 000 000 solishtirish → bitta solishtirish ≈ 0,43 ns. 10 oʻlchov medianasi: 0,35 ns (render yoʻq) …
0,58 ns (render paytida) → n²/2 = 5·10⁹ solishtirish ≈ 1,8–2,9 s.

**2. Brute force: doubling** (`bigo.Doubling`, DSA-A.03):

```
$ taskset -c 4 go run . brute 32
       n         ms  nisbat
      32      0.005       -
      64      0.039    7.08
     128      0.297    7.66
     256      1.898    6.39
     512     13.217    6.96
    1024    110.331    8.35
    2048    864.683    7.84
```

Nisbat ≈ 8 → O(n³): `slices.Contains` ichki for ichidagi yashirin uchinchi sikl. Vaqtsiz tekshiruv — solishtirishlarni
sanash (`go run ./_video/sanash`, `natija/sanash.txt`): nisbat 7,66 … 8,07, son = n³/4 ning 0,99–1,09 qismi.
n = 10⁵ da n³/4 ≈ 2,5·10¹⁴ solishtirish × 0,35–0,58 ns ≈ **24–40 soat** (hisob).

**3. Xatoli saralangan yechim misollardan oʻtadi** (`_video/xato/longest.go`: takror kun «zanjir uzildi» deb hisoblanadi):

```
$ go test -run Misollar ./_video/xato
ok  	dsa/_video/xato	0.002s
```

**4. Stress test xatoni topadi — faqat kichik oraliqda:**

```
$ go test -v -run Stress ./_video/xato
    longest_test.go:35: seed 1, 23-urinish: kirish [4 5 1 5 1 1 10 6 10 6 8]: javob 2, oracle 3
--- FAIL: TestStress (0.00s)
    --- FAIL: TestStress/10 (0.00s)
    --- PASS: TestStress/1000000000 (0.00s)
FAIL	dsa/_video/xato	0.002s
```

(`=== RUN` qatorlari qisqartirilgan.) Kunlar 0 … 10 boʻlsa takror va qoʻshni kunlar koʻp; 0 … 10⁹ da
11 ta son orasida ular deyarli chiqmaydi, xato esa aynan ularda. Seed qatʼiy: bu urinish har safar aynan shu kirish
bilan yiqiladi.

**5. Fuzzer ham topadi** (`-run` qolgan testlarni oʻchiradi — aks holda yiqilayotgan `TestStress` fuzz'dan oldin
ishlaydi; `-fuzztime`siz xato topilguncha yoki toʻxtatilguncha ishlaydi; `-fuzztime` faqat fuzz bosqichini chegaralaydi; bitta yadroga bogʻlangani uchun `1 workers`). Videodagi
ishga tushirish boʻsh `GOCACHE` bilan (fuzz keshi ham boʻsh) — iliq keshda fuzzer avval saqlangan «qiziq» kirishlardan
boshlaydi:

```
$ GOCACHE=$(mktemp -d) taskset -c 4 go test -run FuzzLongest -fuzz FuzzLongest -fuzztime 60s ./_video/xato
fuzz: elapsed: 0s, gathering baseline coverage: 0/1 completed
fuzz: elapsed: 0s, gathering baseline coverage: 1/1 completed, now fuzzing with 1 workers
fuzz: minimizing 55-byte failing input file
fuzz: elapsed: 0s, minimizing
--- FAIL: FuzzLongest (0.01s)
    --- FAIL: FuzzLongest (0.00s)
        longest_test.go:45: kirish [5 4 3 4]: javob 2, oracle 3

    Failing input written to testdata/fuzz/FuzzLongest/38b458c678c40a0b
    To re-run:
    go test -run=FuzzLongest/38b458c678c40a0b
FAIL
exit status 1
FAIL	dsa/_video/xato	0.008s
```

Fuzzer mutatsiyasi tasodifiy: uch marta boʻsh kesh bilan ishga tushirganda uch xil kirish topildi (`[5 4 3 4]`,
`[48 48 48 50 48 48 48 48 49 48 49]`, `[33 1 48 49 50 49]`), har safar 0,01–0,02 s ichida (`natija/fuzz-xato.txt`).
Bu vaqt va kirish kafolatlanmagan. `55-byte` — korpus faylining serializatsiya hajmi; kichraytirish eng kichik
qarshi misolni kafolatlamaydi. `kunlar` kirishni 32 kunga cheklaydi: oracle O(n³), uzun kirishda fuzz target sekinlashadi (`go doc testing.F.Fuzz`:
«should be fast»); cheklovsiz birinchi yozuvda bajarilish soniyasiga ~90 ta edi, cheklov bilan ~34 000.

Fayl (asosiy papkaga koʻchirilgan):

```
$ cat testdata/fuzz/FuzzLongest/38b458c678c40a0b
go test fuzz v1
[]byte("\x05\x04\x03\x04")
```

Oddiy test keshdan javob qaytarishi mumkin; `-count=1` saqlangan kirishni qayta bajaradi:

```
$ go test -count=1 -run FuzzLongest .
ok  	dsa	0.002s
```

**6. Tuzatish** (`longest.go`): `if i > 0 && s[i] == s[i-1] { continue }` — takror kun oʻtkaziladi. Set yechimi ham
qoʻshildi; ikkalasi stress va fuzz'dan oʻtadi, topilgan fayl ham:

```
$ go test -count=1 -v -run 'TestStress|FuzzLongest' .
    --- PASS: TestStress/10 (0.00s)
    --- PASS: TestStress/1000000000 (0.00s)
    --- PASS: FuzzLongest/seed#0 (0.00s)
    --- PASS: FuzzLongest/38b458c678c40a0b (0.00s)
ok  	dsa	0.005s
```

(`=== RUN` va ota test qatorlari qisqartirilgan.) Tuzatilgan versiyada ham fuzzer'ni ishga tushirib koʻring:
`go test -run FuzzLongest -fuzz FuzzLongest -fuzztime 30s .`

## Oʻlchovlar

Usul: hamma versiya navbatma-navbat (interleaved), har biri 10 marta, bitta P-yadroga bogʻlangan; mediana va chorak
oraligʻi `natija/median.sh` bilan; A va B solishtiruvi `benchstat` bilan (`golang.org/x/perf
v0.0.0-20261117185222-4febdb082b2c`). Mashinada YouTube render navbati (`yt-queue`) ishlab turgan; uni toʻxtatmadik,
shuning uchun ikki holatni alohida oʻlchadik.

| Oʻlchov | Fayllar | Holat | Natija |
|---|---|---|---|
| `bash natija/olchov.sh`, `OUT=-render CPU=4` (13:52) | `natija/*-render.txt` | render ishlayotgan (chrome-headless ~490 %, ffmpeg ~170 % CPU), loadavg 15–20 | amal 0,58 ns ± 50 %; sort 10,44 ms ± 15 %, set 11,84 ms ± 17 %, **set +13 %** (p = 0,023; 10 aylanishning har birida set sekinroq, 3–50 %) |
| `OUT=-tinch CPU=6` (14:05) | `natija/*-tinch.txt` | render yoʻq (ovoz bosqichi), qolgan yadrolar 28–40 % band | amal 0,35 ns ± 8 %; sort 8,04 ms ± 7 %, set 6,26 ms ± 8 %, **set −22 %** (p = 0,000) |
| `bash natija/olchov2.sh` (14:00, 30 aylanish) va `-b` (14:01, 20) | `natija/yuklama*.txt`, `bench3*.txt` | qolgan yadrolar 21–52 % band | set/sort 0,67 … 0,91 (50 aylanishning 47 tasida set tezroq; 3 tasida 1,00–1,18) |

```
$ benchstat -col /impl natija/longest-tinch.txt
        │    sort     │                 set                 │
        │   sec/op    │   sec/op     vs base                │
Longest   8.044m ± 7%   6.261m ± 8%  -22.16% (p=0.000 n=10)

$ benchstat -col /impl natija/longest-render.txt
        │     sort     │                 set                  │
        │    sec/op    │    sec/op     vs base                │
Longest   10.44m ± 15%   11.84m ± 17%  +13.37% (p=0.023 n=10)
```

**Xulosa:** n = 10⁵ da gʻolib mashina holatiga bogʻliq. Ikki yozuv orasida set vaqti +89 %, sort +30 %.
Bogʻlangan CPU ham boshqa (render: 4, tinch: 6), shuning uchun renderning taʼsiri ajratilmagan.
Sabab ajratib oʻlchanmagan; ikki ehtimol: render umumiy L3 kesh uchun raqobatni oshirishi mumkin, set'ning map'i esa
xotirani aralash oʻqiydi (DSA-A.01); set yana koʻproq xotira ajratadi (2,25 MiB va 257 ajratish, sort'da 784 KiB va 1;
GC bosimi). Render paytidagi ± 15 % dan katta, shuning uchun u son taxminiy. Sinab koʻring: `map[int]struct{}`.

**Doubling, medianalar** (`OUT=-tinch bash natija/median.sh`, render yoʻq):

| n | brute nisbat | n | sort nisbat | set nisbat | sort ms | set ms |
|---|---|---|---|---|---|---|
| 64 | 6,83 | 32 768 | 2,13 | 2,50 | 2,24 | 2,08 |
| 128 | 7,91 | 65 536 | 2,16 | 1,76 | 4,82 | 3,65 |
| 256 | 6,41 | 131 072 | 2,06 | 2,83 | 9,94 | 10,32 |
| 512 | 6,30 | 262 144 | 2,20 | 2,85 | 21,87 | 29,43 |
| 1024 | 7,56 | 524 288 | 2,16 | 2,55 | 47,17 | 75,18 |
| 2048 | 7,58 | 1 048 576 | 2,06 | 2,26 | 97,11 | 169,54 |

Sort nisbati ≈ 2,1 (n log n), set nisbati koʻpincha 2 dan katta (lekin notekis): set'ning bitta kunga vaqti n bilan
oʻsadi — ehtimol map katta boʻlgan sari keshdan chiqadi (oʻlchanmagan gipoteza) — shuning uchun ~10⁵ dan katta n'da sort
tezroq. DSA-A.03 da million ID'da sort va map deyarli teng edi (107 va 111 ms): u yerda map bir element uchun 2 amal
(qidirish + yozish) qiladi, bu yerda set ~3 amal (yozish, «x−1 bormi?», zanjir ichida) va map ustida `range`. Render paytidagi doubling:
`natija/doubling-render.txt` (brute 6,5–7,9; sort 2,09–2,16; set 1,90–3,35).

## Qayerda yashaydi

Go standart kutubxonasi oʻzini xuddi shunday tekshiradi. `net/netip` paketining `FuzzParse` testi
([go1.27.4, `src/net/netip/fuzz_test.go` L127–141](https://github.com/golang/go/blob/go1.27.4/src/net/netip/fuzz_test.go#L127-L141))
`corpus`dagi IP manzil va prefiks satrlarini boshlangʻich kirish qiladi, har satrni yangi `ParseAddr` bilan oʻqiydi va
satrda `%` (zona) boʻlmasa, eski `net.ParseIP` bilan solishtiradi (L137 izoh: "Check that we match the net's IP
parser, modulo zones"; L138 `if !strings.Contains(s, "%") {`): bu tekshiruvda eski paket — oracle (faqat «toʻgʻri
manzilmi» va matn koʻrinishi solishtiriladi). Xuddi shu papkada `encoding/json/fuzz_test.go` ham bor.

## Vazifa

[TASK.md](TASK.md): LeetCode 1679 (sovgʻa toʻplamlari), tez yechim, `go test .` oʻtguncha. Javob: `solution/pairs.go`.

## Manbalar

- LeetCode 128 https://leetcode.com/problems/longest-consecutive-sequence/ , 1679 https://leetcode.com/problems/max-number-of-k-sum-pairs/ (oʻz soʻzlarimiz bilan; matn koʻchirilmagan).
- `go doc testing.F.Fuzz`, `go doc testing.F.Add`, `go doc testing` (Fuzzing), `go help testflag` (`-fuzz`, `-fuzztime`, `-parallel`) — go1.27.4.
- Go Fuzzing: https://go.dev/doc/security/fuzz/ · Tutorial: https://go.dev/doc/tutorial/fuzz
- `go doc slices.Contains`; Go 1.21 release notes (`max`): https://go.dev/doc/go1.21#language
- A. Laaksonen, *Competitive Programmer's Handbook* (2018), §2.3 "Estimating efficiency": https://cses.fi/book/book.pdf
- go1.27.4 `src/net/netip/fuzz_test.go`: https://github.com/golang/go/blob/go1.27.4/src/net/netip/fuzz_test.go#L127-L141
