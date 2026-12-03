# DSA-A.05 · Rekursiya, call stack va goroutine stack'i

Rekursiv funksiyaning narxi ikki xil: **chaqiruvlar soni** (vaqt) va **chuqurlik** (goroutine stack'idagi xotira).
Oddiy `fib(n)` daraxti eksponensial: `fib(40)` — 331 160 281 chaqiruv, memo bilan 79. `x`ning `n`-darajasini
`powRec` bilan hisoblasak, base case bilan `n+1` mantiqiy chaqiruv boʻladi; fizik kadrlar soni kompilyatorga bogʻliq.
go1.27.4 da boshlangʻich stack 2 KiB (linux/amd64; GC keyingi boshlanishlarni moslaydi). Joy yetmasa kamida ikki barobar
oʻsib, ishlatilgan qism koʻchadi. Keyingi ajratish 1 000 000 000 baytdan oshsa — `fatal error: stack overflow`,
uni `recover` ushlamaydi va butun jarayon toʻxtaydi. Yechim — daraja har qavatda **yarmiga** boʻlinsin:
`2³¹−1` uchun 62 koʻpaytirish, 31 musbat qavat va base case.

Platforma: hamma stack raqamlari **linux/amd64** uchun (boshqa tizimlarda boshlangʻich oʻlcham boshqacha, pastda).

[Video / yozma dars](https://haywan.uz/lab/youtube/dsa#dsa-a-05) ·
Oldingi DSA darsi: DSA-B.09 (intervallar; papkasi chiqqanda havola qoʻshiladi) ·
[DSA-A.04: amortized narx (×2 oʻsish)](../dsa-a-04-design-hashmap) ·
[DSA-A.03: Big-O va doubling](../dsa-a-03-contains-duplicate) ·
[GB-2.09: defer, panic, recover](../gb-2-09-defer-panic) ·
[GB-6.01: middleware va recovery](../gb-6-01-middleware) ·
[GB-7.01: goroutine](../gb-7-01-goroutine-hayoti) ·
[GB-7.02: channel](../gb-7-02-channel) ·
[GB-4.06: JSON body](../gb-4-06-json-body).
Keyingi DSA darsi papkasi chiqqanda shu yerga havola qoʻshiladi.

**Go versiyasi.** Hamma chiqish `GOTOOLCHAIN=go1.27.4`, `CGO_ENABLED=0` bilan olingan. `go.mod`da `go 1.27`
(DSA papkalaridagi kabi; bu mashinada `GOTOOLCHAIN=go1.27.4 go mod init dsa` endi `go 1.27.4` yozadi).

## Masalalar, oʻz soʻzlarimiz bilan

**LeetCode 509. Fibonacci Number.** `fib(0) = 0`, `fib(1) = 1`, keyingi har biri oldingi ikkitasining yigʻindisi.
`fib(n)` ni qaytaring. Bizning misol: `fib(10)` → `55`, `fib(7)` → `13`. Asl masalada `0 ≤ n ≤ 30`.
Imzo: `func fib(n int) int`. Asl masala: https://leetcode.com/problems/fibonacci-number/ (bepul).

**LeetCode 50. Pow(x, n).** `x` (kasr son) ning `n`-darajasini qaytaring; `n` manfiy ham boʻladi (`x⁻ⁿ = 1/xⁿ`).
Bizning misollar: `myPow(3, 4)` → `81`, `myPow(2, -3)` → `0.125`. Asl masalada `n` −2³¹ … 2³¹−1.
Imzo: `func myPow(x float64, n int) float64`. Asl masala: https://leetcode.com/problems/powx-n/ (bepul).
`int` oʻlchami platformaga bogʻliq (GB-1.03: amd64 da 64 bit, 386 da 32 bit). 32 bitli `int`da `n = −2³¹` uchun `-n`
yana `−2³¹` boʻlib qoladi (toʻlib ketadi) va `1 / myPow(x, -n)` cheksiz rekursiyaga — stack overflow'ga — olib
keladi (`GOARCH=386` da tekshirildi). Shuning uchun `myPow` manfiy darajani `1 / (x · x^(−(n+1)))` qilib aylantiradi:
`−(n+1)` har qanday `int`da sigʻadi; `powLoop` esa darajani `int64`ga oʻtkazadi.

Vazifa: **LeetCode 1922. Count Good Numbers** — [TASK.md](TASK.md).

## Qanday taniladi

- **Bir xil qism-masala qayta-qayta hisoblanadi** (rekursiya daraxtida `fib(2)` ikki marta, `fib(1)` uch marta) →
  natijani bir marta hisoblab saqlang: **memo**. `fib`da chaqiruvlar n bilan eksponensial oʻsadi (`n+5` → ×11,
  `n+20` → ×15 128), memo bilan `2n − 1` (`n ≥ 1`; `n = 0` da 1).
- **`n` juda katta** (2³¹ yoki 10¹⁵) va javobni **yarim `n`** dan qurish mumkin (`n` juft boʻlsa `xⁿ = (x^(n/2))²`, toq boʻlsa yana
  `· x`) → har qadamda `n` yarmiga: **O(log n)**. `n` ta koʻpaytirish 2³¹ da shu noutbukda ~4,3 s (`muls` hisoblagichi bilan; hisoblagichsiz oddiy sikl ~2,3 s); rekursiya bilan
  esa `n+1` mantiqiy qavat — stack toʻladi.
- **Rekursiya chuqurligi tashqi maʼlumotga bogʻliq** (foydalanuvchi yuborgan ichma-ich JSON, daraxt, kategoriyalar) →
  chuqurlikka **chegara** qoʻying yoki siklga oʻtkazing: stack overflow `recover` bilan ushlanmaydi.

Bu qatorlar `JADVAL.md`ning «Darslar» jadvaliga qoʻshildi.

## Kod

| Fayl | Nima |
|---|---|
| `fib.go` | `calls` hisoblagich, `fib` (oddiy rekursiya), `fibMemo` (`var dfs func(int) int` + `memo` slice) |
| `pow.go` | `muls` hisoblagich va `mul`, `powLoop` (sikl, O(n)), `powRec` (rekursiya, n+1 mantiqiy chaqiruv), `myPow` (yarmiga boʻlish, O(log n)) |
| `stack.go` | `stackBytes(d)`: `powRec`ni yangi goroutine'da `d` argumenti bilan yuborib, `MemStats.StackInuse` oʻsishini qaytaradi |
| `main.go` | `go run . sanoq / pow / stack / sikl` |
| `vazifa.go` | **vazifa**: `mulMod` (sanaydi), `countGoodNumbers` (hozir O(n)) |
| `tekshiruv_test.go` | tekshiruv: video kodi + vazifa (vaqt oʻlchamaydi, sanaydi) |
| `bench_test.go` | `BenchmarkFib`, `BenchmarkPow` (videodagi raqamlar) |
| `_video/xato` | `dfs :=` bilan yozilgan closure — kompilyatsiya xatosi |
| `_video/toshish` | `powRec(1, math.MaxInt32)` — stack overflow; `kichik` argumenti bilan `debug.SetMaxStack(1 << 20)` |
| `_video/ikki` | oraliq savol: `half`siz `myPow` |
| `_video/json` | `encoding/json` 10 000 / 10 001 qavat |
| `_video/boshlangich` | Chuqurroq: GC chuqur stack koʻrgach yangi goroutine'lar kattaroq boshlanadi |
| `bigo/`, `stress/` | DSA-A.03 va DSA-A.07 dagi yordamchi paketlar (nusxa; `stress.Check` tekshiruvda) |
| `natija/` | hamma xom chiqish, `olchov.sh` yozadi |

`calls`, `muls` faqat oʻlchov uchun: LeetCode'ga yuborishda ularni olib tashlang (`mul(a, b)` → `a * b`).

## Ishga tushirish va haqiqiy chiqishlar

Hammasi papka ildizida. Vaqtli raqamlar `taskset -c 4` (bitta P-yadro) bilan, render navbati fonda ishlagan.

### `fib`: chaqiruvlar va vaqt (`go run . sanoq`)

`natija/sanoq.txt` — `olchov.sh` dagi 10 aylanishning medianasi (`bash natija/median.sh`); chaqiruvlar
deterministik, `ms` — bitta `fib(n)` (`testing.Benchmark`), `nisbat` — oldingi qatorga (`n − 5`):

```
   n     chaqiruv         ms  nisbat   memo
  20        21891      0.044       -     39
  25       242785      0.480   10.92     49
  30      2692537      5.280   10.99     59
  35     29860703     58.260   11.03     69
  40    331160281    658.725   11.31     79
```

Chaqiruvlar aniq `2·fib(n+1) − 1`; `n+5` da ×11.09 (= φ⁵, φ ≈ 1.618 — oltin nisbat). Memo: `2n − 1` (`n ≥ 1`): faqat hisoblanmagan `i ≥ 2` ikkita kichik chaqiruv qiladi. `n = 0` da 1 chaqiruv.

### `dfs :=` xatosi (`go run ./_video/xato`)

```
# dsa/_video/xato
_video/xato/main.go:13:14: undefined: dfs
```

Go spec, «Declarations and scope»: funksiya ichida eʼlon qilingan oʻzgaruvchining koʻrinish doirasi **eʼlon tugagan
joydan** (VarSpec yoki ShortVarDecl oxiridan) boshlanadi. Closure tanasi esa shu eʼlonning ichida — u yerda `dfs`
hali yoʻq. `var dfs = func(i int) int { … dfs(i-1) … }` ham xuddi shu xatoni beradi: sabab `:=` emas, **eʼlon va
qiymat bitta statement'da**. Yechim: avval `var dfs func(int) int`, keyin alohida `dfs = func(i int) int { … }`.

### `powRec` chuqurligi → stack (`go run . stack`)

```
yangi goroutine: 2032 bayt (1000 tasining oʻrtachasi)
 chuqurlik      stack   bayt/qavat
     10000    256 KiB         26.2
    100000      2 MiB         21.0
   1000000     16 MiB         16.8
  10000000    256 MiB         26.8
```

Uch marta ishlatildi (`natija/stack3.txt`), har safar bir xil. `stack` — `StackInuse` oʻsishi (`StackInuse` —
«bytes in stack spans»: stack'lar uchun band span'lar, boʻsh oʻrinlari bilan). Bitta stack ikki barobar oʻsadi,
lekin jarayon boʻyicha umumiy `StackInuse` yoki uning farqi doim ikkining darajasi emas.
`2032 B` — ming goroutine uchun span farqining oʻrtachasi, aynan boshlangʻich ajratish emas.
`bayt/qavat` = band stack baytlari ÷ argument `d`: jadvalda taxminan **17–27 B/qavat**; bu fizik kadr narxi emas.
Millionlik qatorda 16,8 B/qavat. Shu binary'da haqiqiy kadr 32 bayt: kompilyator `powRec`ni oʻziga bir marta inline
qilgan, bitta kadr ikki mantiqiy qavatni bajaradi (Chuqurroq). Oʻlchov paytida GC oʻchiq
(`debug.SetGCPercent(-1)`, `main.go` `stackJadval`): stack'ni GC kichraytirishi mumkin (`shrinkstack`).

### Stack overflow (`go run ./_video/toshish`)

`natija/toshish.txt` (kuzatuv qatorlari qisqartirilgan):

```
$ go run ./_video/toshish
runtime: goroutine stack exceeds 1000000000-byte limit
runtime: sp=0x35e697d60390 stack=[0x35e697d60000, 0x35e6b7d60000]
fatal error: stack overflow
… (278 qator; 'recover:' qatorlari: 0)
exit status 2
$ go run ./_video/toshish kichik
runtime: goroutine stack exceeds 1048576-byte limit
runtime: sp=0x62b54ce0390 stack=[0x62b54ce0000, 0x62b54de0000]
fatal error: stack overflow
… (272 qator; 'recover:' qatorlari: 0)
exit status 2
```

Ikkinchi qatordagi `stack=[lo, hi]`: `0x35e6b7d60000 − 0x35e697d60000 = 0x20000000` = 512 MiB. Keyingi ikki
barobar 1 GiB = 1 073 741 824 bayt > 1 000 000 000 → `throw("stack overflow")`. `kichik` bilan oʻsha xato
1 MiB stack'dan keyingi oʻsishda (`0x100000`). `SetMaxStack` faqat kelgusi oʻsishni cheklaydi.
`exit status 2` bola binary haqida; `go run` qobiqqa 1 qaytaradi. Ikkalasida `main`dagi `defer` + `recover` qatori **chiqmadi**.

### `myPow`: koʻpaytirishlar (`go run . pow`, `go run . sikl`)

```
           n         sikl  myPow
          10           10      6
        1000         1000     16
     1000000      1000000     27
  1000000000   1000000000     43
  2147483647   2147483647     62
```

`2³¹−1` da hamma 31 bit bir: 31 musbat qavat × 2 koʻpaytirish = 62; base case bilan 32 mantiqiy chaqiruv. `go run . sikl` (`natija/sikl.txt`, uch marta):
`powLoop(x, 2147483647)` — 4.355 s, 4.318 s, 4.339 s; hisoblagichsiz `r *= x` sikli — 2.492 s, 2.349 s, 2.318 s
(`muls++` har koʻpaytirishga xotiraga yozish qoʻshadi: vaqt deyarli ikki barobar).
`x = 1.0000001, n = 2³¹−1` — faqat oʻlchov kirishi: javobi asl masalaning `−10⁴ … 10⁴` chegarasidan tashqarida.

### Oraliq savol: `half`siz (`go run ./_video/ikki`)

```
n = 1000: 2023 koʻpaytirish
n = 1000000: 2048575 koʻpaytirish
```

`mul(myPow(x, n/2), myPow(x, n/2))` — har qavat ikki chaqiruv: musbat `n` va `h = bitlen(n)` uchun daraxtda
`2^(h+1)−1` tugun. Bu son 4n ga yaqinlashishi mumkin, lekin undan kichik; natija oʻsha, narx O(n).

### `encoding/json` chuqurlik chegarasi (`go run ./_video/json`)

```
10000 <nil>
10001 exceeded max depth
```

10 000 — Go tanlagan chegara; RFC 8259 §9 chegaralashga ruxsat beradi. Handler qaytgan error'ni tekshirib, soʻrovni rad etishi kerak.

## Oʻlchovlar

`bash olchov.sh 4` (2026-12-03): sanoqlar bir marta (deterministik), vaqt — 10 aylanish, variantlar tartibi har
aylanishda almashadi (interleaved), hammasi `taskset -c 4`.

| Daʼvo | Buyruq | Fayl | Raqamlar |
|---|---|---|---|
| `fib(40)` 331 160 281 chaqiruv, memo 79 | `go run . sanoq` ×10 → `bash natija/median.sh` | `natija/sanoq.txt`, `sanoq-all.txt` | `n+5` → ×10.92 … ×11.31 (vaqt medianasi), chaqiruvlar ×11.09 |
| fib(30): oddiy ~5.4 ms, memo ~300 ns (hisoblagich bilan) | `benchstat -col /impl natija/fib.txt` | `natija/benchstat-fib.txt` | 5 376 581 ns ± 16 % vs 292.8 ns ± 56 %, p = 0.000, n = 10; memo 256 B, 1 ajratish (birinchi oʻtishda: 5 715 109 ns ± 9 % vs 317.3 ns ± 16 %) |
| myPow `2³¹−1` da 62 koʻpaytirish | `go run . pow` | `natija/pow.txt` | 6, 16, 27, 43, 62 (n = 10 … 2³¹−1) |
| n = 10⁶: sikl ~1.9 ms, myPow ~77 ns (ikkalasi `mul` hisoblagichi bilan) | `benchstat -col /impl natija/powbench.txt` | `natija/benchstat-pow.txt` | 1 908 751 ns ± 10 % vs 77.49 ns ± 41 %, p = 0.000; ikkalasi 0 B (videoda aytilmaydi) |
| `2³¹−1` ta koʻpaytirish: powLoop ~4.3 s, hisoblagichsiz ~2.3 s | `go run . sikl` ×3 | `natija/sikl.txt` | 4.355 / 4.318 / 4.339 s; 2.492 / 2.349 / 2.318 s |
| chuqurlik → stack | `go run . stack` | `natija/stack.txt`, `stack3.txt` | 10⁴ → 256 KiB … 10⁷ → 256 MiB, yangi goroutine 2032 B |
| stack overflow 512 MiB da, recover yoʻq | `go run ./_video/toshish` | `natija/toshish.txt` | `stack=[…]` farqi 0x20000000; `recover:` qatori 0 |
| `half`siz: O(n) koʻpaytirish | `go run ./_video/ikki` | `natija/ikki.txt` | 10⁶ → 2 048 575 |
| kadr oʻlchami | `go build -gcflags=-S`, `go tool objdump` | `natija/kadr.txt` | `powRec $24-16`; `SUBQ $0x10, SP`, `ADDQ $-0x2, AX`, `CALL main.powRec` |
| tekshiruv notoʻgʻri yechimlarni rad etadi | 10 variant | `natija/checker-probes.txt` | 9 ta notoʻgʻri/aldov yechim rad (O(n) sikl, n qavatli rekursiya, half ikki marta, juft/toq almashgan, toq koʻpaytuvchisiz, off-by-one, `mulMod`siz, xom arifmetika + bitta `mulMod` ×2); toʻgʻri sikl-yechim oʻtadi |

**Mashina:** 12th Gen Intel i5-12450H (P-yadrolar cpu0–7 HT bilan, E-yadrolar cpu8–11), `taskset -c 4` (sibling
cpu5), shuning uchun Go runtime bitta CPU koʻradi. Render navbati (`yt-queue`) butun oʻlchov davomida **active**;
loadavg 3.47 → 3.46 … 4.24 → 4.10 (`natija/muhit.txt`, oxirgi oʻtish 2026-12-03 15:58). Mediana ishonch oraliqlari (benchstat `±`) 10–56 %, shuning
uchun vaqtlar videoda «atrofida», «taxminiy» deb aytiladi; nisbatlar (×11 har `n+5` da, ~18 000×) ikki oʻtishda ham
yoʻnalishini oʻzgartirmagan. `calls`/`muls` hisoblagichlari vaqtga kiradi (oddiy sikl bilan farq yuqorida). `p=0.000` yaxlitlangan, aynan nol emas.

## Haqiqiy kodda qayerda

- **Goroutine stack'ining oʻsishi** — `runtime/stack.go`, `newstack`:
  https://github.com/golang/go/blob/go1.27.4/src/runtime/stack.go#L1177-L1216 — `newsize := oldsize * 2` (L1179; L1181–L1191: yangi kadr sigʻmasa, yana ×2 — shuning uchun «kamida ×2»),
  chegara tekshiruvi va `throw("stack overflow")` (L1200–L1207), `copystack(gp, newsize)` (L1216). `copystack`
  (L929–L1031) yangi stack ajratadi, ishlatilgan qismini `memmove` bilan koʻchiradi, kadrlardagi pointer'larni
  `adjustframe` bilan toʻgʻrilaydi va eskisini `stackfree` qiladi. Boshlangʻich oʻlcham `stackMin = 2048` (L78).
  Funksiya boshidagi tekshiruv: faylning boshidagi izoh (L24–L27) va `natija/kadr.txt` dagi `CMPQ SP, 0x10(R14)`
  (objdump'da) — joy yetmasa `morestack` → `newstack`. `nosplit` funksiyalar tekshiruvdan mustasno.
  Kichrayishsiz oʻsish ketma-ketligida jami koʻchirilgan baytlar oxirgi sigʻimdan kam; GC bilan kichrayish/qayta oʻsish boʻlsa, bu umrboqiy chegara emas.
- **Chegara** — `runtime/proc.go` L159–L172: 64 bitda `maxstacksize = 1000000000` («Using decimal instead of binary
  GB and MB because they look nicer in the stack overflow failure message»), `maxstackceiling = 2 * maxstacksize`.
  `runtime/debug.SetMaxStack` (`runtime/debug/garbage.go` L105–L117): «If any goroutine exceeds this limit while
  growing its stack, the program crashes … useful mainly for limiting the damage done by goroutines that enter an
  infinite recursion. It only limits future stack growth.»
- **Nega tiklanmaydi** — `runtime/panic.go`: `throw` L1215–L1217 («throw triggers a fatal error that dumps a stack
  trace and exits»), `fatalthrow` L1431–L1433 («implements an unrecoverable runtime throw. It freezes the system,
  prints stack traces starting from its caller, and terminates the process»), oxirida `exit(2)`. Panic'ning defer
  zanjiri (`gopanic`) bu yoʻlda umuman chaqirilmaydi.
- **Kichrayish** — `shrinkstack` (stack.go L1286–L1330): GC paytida goroutine stack'ining choragidan kami
  ishlatilayotgan boʻlsa, stack yarmiga kichraytiriladi (2 KiB dan kam emas).
- **Yarmiga boʻlib daraja** — `math/pow.go` L131–L156:
  https://github.com/golang/go/blob/go1.27.4/src/math/pow.go#L131-L156 — `for i := int64(yi); i != 0; i >>= 1`,
  `if i&1 == 1 { a1 *= x1 … }`, `x1 *= x1`: rekursiyasiz, oʻsha O(log n). Videoda parcha:
  `yi` mutlaq darajaning butun qismidan boshlanadi, kasr tarmogʻida oshishi mumkin; `xe`/`ae` va normalizatsiya qismlari yashirilgan.
- **Chuqurlik chegarasi backend'da** — `encoding/json/jsontext/state.go` L51–L53: «Per RFC 8259, section 9,
  implementations may enforce a maximum depth. Such a limit is necessary to prevent stack overflows.»
  `const maxNestingDepth = 10000`. go1.27.4 da `encoding/json` (v1 API) shu v2 dvigatelida ishlaydi
  (`go list -f '{{.GoFiles}}' encoding/json` → `v2_*.go`); eski skaner ham `maxNestingDepth = 10000`
  (`scanner.go` L146–L148).

Hamma fayl GitHub'dagi `go1.27.4` tegidagi bilan bayt-ma-bayt bir xil (`cmp`, 2026-12-03).

## Chuqurroq: nega bir qavat 16 bayt, agar kadr 32 bayt boʻlsa?

`go build -gcflags=-S` `powRec` uchun `$24-16` deydi: 24 bayt lokal kadr (saqlangan `BP` bilan), 16 bayt argument
(registrda keladi). Qaytish manzili bilan bitta chaqiruv 32 bayt. Lekin `go tool objdump` koʻrsatadi: `powRec`
ichidagi chaqiruv `ADDQ $-0x2, AX` dan keyin keladi — kompilyator `powRec`ni oʻziga **bir marta inline** qilgan,
bitta kadr ikki qavatni bajaradi. Shuning uchun million qavat 16 MiB ga sigʻdi (1 000 000 × 16 = 16 000 000 <
16 777 216). Oʻlchash kodini (`runtime.ReadMemStats`) rekursiv funksiyaning ichiga qoʻysangiz, kadr kattalashadi:
`runtime.MemStats` ~5,7 KB, inline qilinsa, u har qavat kadriga tushadi (prototipda `$5800-16`). Shuning uchun
`stackBytes` oʻlchovni `powRec` qaytgandan keyin oladi. Boshqa funksiyaning kadri boshqacha: oʻz funksiyangiz uchun
`go build -gcflags=-S` dagi `TEXT … $kadr-argumentlar` qatoriga qarang yoki shu papkadagi `stackBytes` usulida oʻlchang.

## Chuqurroq: boshlangʻich stack doim 2 KiB emas

Birinchidan, platforma: `startingStackSize = fixedStack` (stack.go L1419), `fixedStack` = `stackMin + stackSystem`
ikkining darajasiga yaxlitlangan (L75–L89). Linux'da `stackSystem = 0` → 2 KiB; Windows'da +4096 → **8 KiB**;
iOS/arm64 va Plan 9 da 4 KiB. Ikkinchidan, GC:

`stack.go` L1415–L1459, `gcComputeStartingStackSize`: har GC skanerlangan stack'larning oʻrtacha oʻlchamini
hisoblaydi, himoya joyini qoʻshib, limit bilan cheklaydi va ikkining darajasiga yaxlitlaydi;
**yangi goroutine'lar shu moslangan oʻlchamda** boshlanadi
(`GODEBUG=adaptivestackstart=1` — boshlangʻich qiymat, `runtime1.go` L397). `go run ./_video/boshlangich`
(`natija/boshlangich.txt`):

```
boshida:                 starting-size     2048 bayt, yangi goroutine ~1966 bayt
GC chuqur stack koʻrdi:  starting-size  4194304 bayt, yangi goroutine ~4192665 bayt
yana bitta GC'dan keyin: starting-size     2048 bayt
```

Bitta chuqur rekursiya GC paytida tirik boʻlsa, keyingi GC'gacha har yangi goroutine 4 MiB stack oladi. Serverda bu
har soʻrov goroutine'i uchun xotira sakrashi boʻladi. `GODEBUG=adaptivestackstart=0` bilan qaytadan 2048.

## Ishda boshqacha yozilardi

- Foydalanuvchi maʼlumotida rekursiya (kategoriya daraxti, ichma-ich JSON, izohlar zanjiri) — **chuqurlik
  hisoblagichi** bilan (`if depth > 100 { return errTooDeep }`) yoki aniq stack (slice) bilan siklga oʻtkazilgan.
- `debug.SetMaxStack` — xizmat ishga tushganda kichikroq chegara (masalan, 64 MiB): cheksiz rekursiya 1 GB xotira
  yemasdan oldin yiqiladi. Baribir fatal: chegara — xotirani himoya qiladi, jarayonni emas.
- `calls`, `muls`, `mulMods` — paket darajasidagi hisoblagichlar faqat dars uchun: ular goroutine'lar orasida xavfsiz
  emas (`t.Parallel`, `-race`), ishda sanoq kerak boʻlsa koʻpaytirish funksiyasini parametr qilib bering.
- Memo uchun `map[int]int` faqat kalitlar siyrak boʻlsa; zich `0 … n` uchun slice tezroq va bitta ajratish.

## Vazifa va tekshirish

[TASK.md](TASK.md): LeetCode 1922 — chegirma kodlarini O(log n) koʻpaytirish bilan sanash, `go test .` oʻtguncha.
Javoblar: `solution/` (`powMod` — `myPow` kabi rekursiya, `countGoodNumbers` = `5^((n+1)/2) · 4^(n/2)` mod).

```bash
go test .                       # hozir: FAIL (TASK.md)
(cd solution && go test ./...)  # ok
```

## Manbalar

- LeetCode 509 https://leetcode.com/problems/fibonacci-number/ , 50 https://leetcode.com/problems/powx-n/ ,
  1922 https://leetcode.com/problems/count-good-numbers/ — hammasi bepul (`isPaidOnly: false`,
  `natija/links.json`: faqat id, nom, bepulligi va Go imzosi; masala matni koʻchirilmagan).
- Go spec, Declarations and scope: https://go.dev/ref/spec#Declarations_and_scope
- `runtime.MemStats` (`StackInuse`: «bytes in stack spans»): https://pkg.go.dev/runtime#MemStats
- `runtime/metrics` `/gc/stack/starting-size:bytes`: https://pkg.go.dev/runtime/metrics
- `runtime/debug.SetMaxStack`: https://pkg.go.dev/runtime/debug#SetMaxStack
- go1.27.4 manbasi: `runtime/stack.go`, `runtime/proc.go`, `runtime/panic.go`, `runtime/runtime1.go`,
  `runtime/debug/garbage.go`, `math/pow.go`, `encoding/json/jsontext/state.go` (havolalar yuqorida).
- RFC 8259 §9 (JSON parser chuqurlik chegarasi): https://www.rfc-editor.org/rfc/rfc8259#section-9
- CLRS 4-nashr, 4-bob (Divide-and-Conquer) va 14-bob (Dynamic Programming: memoization).
