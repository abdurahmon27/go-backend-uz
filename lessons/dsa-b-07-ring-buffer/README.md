# Queue, deque va ring buffer: channel har doim queue emas — DSA-B.07

Darsdan keyin sigʻimi qatʼiy halqa navbat (ring buffer) va oyna maksimumi uchun monotonic deque yozasiz, `q = q[1:]`
navbat nega boʻshagandan keyin ham xotirani ushlab qolishini oʻlchaysiz va buffered channel ichidagi halqani
`runtime/chan.go` kodida oʻqiysiz.

## Ikki masala, oʻz soʻzlarimiz bilan

- **622 Design Circular Queue:** sigʻimi `k` boʻlgan FIFO navbat. `Constructor(k)`; `EnQueue(v)` va `DeQueue()`
  amal bajarildimi — `bool`; `Front()` boshidagini, `Rear()` oxiridagini qaytaradi, boʻsh boʻlsa `-1`; `IsEmpty()`,
  `IsFull()`. Bizning misol: sigʻim 3, 900, 600, 800 qoʻshiladi (uchalasi `true`), 700 — `false` (toʻla);
  `DeQueue` → `Front` 600; 1000 qoʻshiladi va halqa boʻylab 0-slotga tushadi, `Rear` 1000, `IsFull` true.
  Asl masalada `k ≤ 1000`, qiymatlar 0…1000, jami ≤ 3000 chaqiruv.
- **239 Sliding Window Maximum:** `nums` ustida `k` uzunlikdagi oyna bir qadamdan suriladi; har oynaning eng
  kattasini qaytaring. `[900 600 800 700 650 950]`, `k=3` → `[900 800 800 950]`. Asl masalada `n ≤ 10⁵`,
  `−10⁴ ≤ nums[i] ≤ 10⁴`, `1 ≤ k ≤ n`.

Asl masala: https://leetcode.com/problems/design-circular-queue/

Asl masala: https://leetcode.com/problems/sliding-window-maximum/

## Go versiyasi va ishga tushirish

Mustaqil modul `dsa`, `go 1.27`. Hamma buyruq `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` bilan ishlatildi (C kompilyatorisiz).
`go run .` joriy paketni yigʻib ishga tushiradi; birinchi soʻz rejim. `_video/qoldiq` — xotira tajribasi.

### 1. Slice navbat boʻshadi, xotira-chi?

Tajriba `go run ./_video/qoldiq <rejim>`; `ring` rejimi `_video/qoldiq/ring.go`dagi darsdagi `Ring`ning aynan nusxasini
ishlatadi (alohida `main` paket ildizdagi `package main`ni import qila olmaydi).

```go
q = append(q, x) // oxiriga qoʻshish
x = q[0]         // birinchisi
q = q[1:]        // boshidan olish
```

```bash
go run ./_video/qoldiq slice
go run ./_video/qoldiq slice-nol
```

```text
slice     len=0 tirik=64.02 MiB
slice-nol len=0 tirik=0.02 MiB
```

1024 ta buyurtma, har biri aniq 64 KiB (`ID` + `[64<<10 - 8]byte`), navbatga kiradi va hammasi chiqadi.
`runtime.GC()` dan keyin `runtime.ReadMemStats` → `HeapAlloc`, boshlangʻichdan farq (DSA-B.06 usuli);
`runtime.KeepAlive` navbatni oʻlchov oxirigacha tirik tutadi. Oʻnta alohida jarayonda bir xil: `natija/qoldiq.txt`.

Nega 64 MiB? `go run ./_video/sarlavha` aynan shu ketma-ketlikni takrorlab, sarlavhani chop etadi:

```text
array slots 1535 bytes 12280 len 0 cap 511 offset slots 1024
```

1024 ta `append` 1535 joyli massiv ochgan (12 KiB, `append` oʻsishi, DSA-A.04). Hammasi olingandan keyin `len` 0,
lekin `cap` 511 va sarlavhaning pointeri massivning 1024-slotida — **hali massiv ichida**. Massiv bitta heap obyekt:
unga pointer bor ekan, GC uni butunligicha tirik deb biladi va ichidagi barcha slotlarni, jumladan olingan 1024 ta
buyurtma pointerini ham kuzatadi. `slice-nol` kesishdan oldin `q[0] = nil` qiladi — buyurtmalar boʻshaydi, faqat
~12 KiB massiv qoladi (keyingi `append` qayta ajratganda u ham ketadi).

(Chekka holat: massiv aniq toʻlgan va `cap` 0 gacha kesilsa ham pointer massiv ichida qoladi — kompilyator uni keyingi
obyektga surmaydi, [ssa.go L5869–L5882](https://github.com/golang/go/blob/go1.27.4/src/cmd/compile/internal/ssagen/ssa.go#L5869-L5882).
Bizning tajribada bu holat yoʻq: `cap` 511.)

### 2. Ring buffer va LeetCode 622

Sigʻim 3, 900, 600, 800 qoʻshilib, bittasi olinib, 1000 qoʻshilsa 1000 0-slotga tushadi (videodagi xotira sahnasi).

`ring.go`: `Ring[T]` (`buf`, `head`, `n`), `NewRing`, `Push`, `Pop` (slotni `zero` bilan tozalaydi), `Front`, `Back`,
`at`. `buf` — oʻsmaydigan `[]T`; qurish O(k), `int` bilan keyingi amallar O(1). Videoda avval indeks `%` bilan yozildi; oʻsha versiya oʻlchov uchun `ringmod.go`da `RingMod` nomi bilan turibdi.

Umumiy xato — oxirgi indeksni halqaga qaytarmaslik (`RingMod.badBack`):

```bash
go run . xato
```

```text
head: 1 n: 3
panic: runtime error: index out of range [3] with length 3
…
exit status 2
```

900, 600, 800 qoʻshildi, bittasi olindi, 1000 qoʻshildi: `head=1`, `n=3`, `head+n-1 = 3`, uzunlik esa 3.
1000 aslida 0-slotda. Tuzatish: `(head+n-1) % len` yoki `at()`.

```bash
go run . demo
```

```text
-1 true
true true true false
true true true true
800 950 true
oyna: [900 800 800 950]
```

Sigʻim 3: boʻsh navbatda `Front` −1, `IsEmpty` true; 900, 600, 800 kiradi, 700 rad etiladi; ikki `DeQueue`dan keyin
1000 va 950 halqa boʻylab 0- va 1-slotga yoziladi; `Front` 800, `Rear` 950, `IsFull` true.

### 3. Narx: ring, slice va channel

`BenchmarkQueue`: aylanish boshida va oxirida 1024 element, Push dan keyin 1025; op = Push+Pop (bitta goroutine).

| variant | sec/op (1-oʻlchov, 200ms) | sec/op (2-oʻlchov, 500ms) | B/op |
|---|---|---|---|
| ring-mod (`%`) | 7.442n ± 8% | 7.653n ± 13% | 0 |
| ring-at (`at()`, runtime usuli) | 2.327n ± 7% | 2.344n ± 11% | 0 |
| slice (`q = q[1:]`) | 3.475n ± 8% | 3.549n ± 7% | 24 / 23.5 |
| chan (buffered, 1025) | 30.660n ± 2% | 31.975n ± 3% | 0 |

`benchstat -col /impl`, ikkala oʻlchovda hamma farq `p=0.000 n=10` (`natija/benchstat-queue*.txt`).
`±` — mediananing 95 % ishonch oraligʻi. Ring medianasining ishonch oraligʻi 2-oʻlchovda ±10 % dan keng: sonlarni taxminiy deb oling;
medianalar ikki oʻlchovda 3 % ichida mos keldi.

Nega `%` sekin? Boʻluvchi oʻzgaruvchi (`len(r.buf)`), shuning uchun kompilyator haqiqiy boʻlish koʻrsatmasini
(`IDIVQ`) qoʻyadi: `go tool objdump` bilan benchmark binarida `ringmod.go:15` (Push) va `ringmod.go:27` (Pop)
qatorlarida koʻrinadi (`natija/idiv.txt`; `ring-at` sikli ichida `IDIVQ` yoʻq). `at()` esa bitta
solishtirish va ayirish: ichki chaqiruvlarda `len > 0`, `0 ≤ head < len`, `0 ≤ n ≤ len`, demak `0 ≤ i < 2·len`.
Push toʻlalikni, Pop/Back boʻshlikni tekshiradi; nol sigʻimda `at` chaqirilmaydi. Runtime ham shunday qiladi (pastda).
Slice navbat vaqt boʻyicha yaxshi, lekin `append` vaqti-vaqti bilan yangi massiv ajratib, 1024 elementni koʻchiradi:
oʻrtacha ~24 bayt/op (`allocs/op` 0.000: ajratish har op'da emas, har bir necha yuz op'da bir).

Channel: har amal ikki runtime chaqiruvi (`chansend1`, `chanrecv1`, inline qilinmaydi) va ichida runtime lock'i.
Foydalanuvchi mutex yozmaydi (GB-7.02). Bu oʻlchov lock narxini alohida ajratmaydi.

O(1) tekshiruvi (`bash natija/backlog.sh 2`, load ≈10, render ishlab turgan): `Ring` Push+Pop navbatda 16 / 1024 /
65536 element boʻlganda 3.619n ± 27% / 3.856n ± 12% / 4.118n ± 18%, benchstat `~` (p=0.393, p=0.247): statistik ishonchli farq topilmadi. O(1) dalili — koddagi chegaralangan ish.

### 4. Buffered channel ichida nima bor

```text
qcount   uint           // total data in the queue
dataqsiz uint           // size of the circular queue
buf      unsafe.Pointer // points to an array of dataqsiz elements
sendx    uint   // send index
recvx    uint   // receive index
recvq    waitq  // list of recv waiters
sendq    waitq  // list of send waiters
lock mutex
```

### 5. LeetCode 239: brute va monotonic deque

`window.go`: `maxBrute` (oracle, O(n·k)) va `maxSlidingWindow` (deque). Deque = `dq` slice'i + `head` indeksi:
`dq[head:]` ichida indekslar, qiymatlari boshidan oxiriga kamayadi. Boshidan eskirgan indeks chiqadi (`head++`,
`q[1:]` emas: massiv bitta qoladi), oxiridan `x` dan katta boʻlmaganlar chiqadi (DSA-B.06 monotonic stack).

```bash
go run . counts
```

```text
n k brute deque-cmp push pop
65536 16 982815 122932 65536 65533
65536 32 2030655 127023 65536 65532
65536 64 4124799 129028 65536 65532
65536 128 8306943 130035 65536 65531
65536 256 16646655 130545 65536 65531
65536 512 33227775 130813 65536 65530
65536 1024 65996799 130931 65536 65530
```

`brute` = (n−k+1)(k−1) qiymat solishtirishi. `deque-cmp` — oxiridan solishtirishlar: muvaffaqiyatlisi pop'ga,
muvaffaqiyatsizi har indeksga koʻpi bilan bitta, jami < 2n. `push` = n, `pop` ≤ n (boshidan va oxiridan birga).

`BenchmarkWindow` (n = 65536, k = 1024): brute 31.55 ms ± 4% / 32.77 ms ± 2%, deque 650.6 µs ± 10% / 661.7 µs ± 1%
(ikki oʻlchov), `p=0.000 n=10`. Ajratish: brute 512 KiB (`out`), deque 1024 KiB (`out` + `dq`).

Doubling (`go run . doubling brute|deque`, `k = n/4`, A.03 `bigo` harness, 10 aylanish medianasi,
`natija/doubling-summary.txt`):

```text
impl n median_ms ratio
brute 1024 0.088598 -
brute 2048 0.371227 4.19
brute 4096 1.508680 4.06
brute 8192 6.199050 4.11
brute 16384 24.820200 4.00
brute 32768 100.424000 4.05
brute 65536 403.081000 4.01
deque 1024 0.004151 -
deque 2048 0.007759 1.87
deque 4096 0.024408 3.15
deque 8192 0.067489 2.77
deque 16384 0.148176 2.20
deque 32768 0.303721 2.05
deque 65536 0.621745 2.05
```

`k = n/4` boʻlgani uchun brute ≈ (3n/4)(n/4): n×2 → ×4. Deque 16384 ga oʻtishda ×2.20, keyingi ikki oʻtishda ×2.05. n = 2048 → 8192 oraligʻidagi
×3.15 va ×2.77 sakrashida 10 namuna zich (n = 4096 da 0.0236…0.0253 ms). `nums` + `dq` + `out` mantiqiy hajmi
taxminan 22n bayt; element narxi ~4 ns dan ~9 ns ga oʻsishi, ehtimol, kesh taʼsiri. L1→L2 sababi alohida tekshirilmagan. Chiziqlilikning dalili — `counts` dagi sanoq; vaqt uni katta n'da tasdiqlaydi.

## Qanday taniladi

- Sigʻim oldindan maʼlum, FIFO, oʻsish kerak emas → ring buffer (massiv + `head` + `n`), qurish O(k), keyingi amallar O(1).
- Navbat uzoq yashaydi va pointer saqlaydi → olingan slotni nollang; `q = q[1:]` nollamaydi.
- «Oyna + eng katta/kichik» → sanoq bilan tiklab boʻlmaydi (DSA-B.04 sanoqdan farqi), ikki uchdan olish kerak →
  monotonic deque, O(n).
- n ≤ 10⁵, k ≤ n → n·k 2,5·10⁹ gacha (k = 5·10⁴ da hisoblangan, oʻlchanmagan) → O(n) kerak.
- Bir goroutine ichida `Front` yoki oxiridan olish kerak → channel API mos emas; buffered channel sinxronlash ham bajaradi.
  Channel — goroutine'lar orasidagi navbat.

## Chuqurroq

- Darsdagi deque `dq[head:]` — faqat oʻsadigan slice: xotirasi O(n) (`BenchmarkWindow`da +512 KiB). Oxiridan olish
  (`PopBack`) qoʻshilgan sigʻimi `k` boʻlgan `Ring` bilan xotira O(k) boʻlardi: deque'dagi indekslar doim oynada.
- Runtime'ning boshqa halqasi: har P ning `runq [256]guintptr` navbati ([runtime2.go L807](https://github.com/golang/go/blob/go1.27.4/src/runtime/runtime2.go#L807), [proc.go L7632](https://github.com/golang/go/blob/go1.27.4/src/runtime/proc.go#L7632)), `head`/`tail` erkin oʻsadigan `uint32`,
  indeks `% uint32(len(pp.runq))` — boʻluvchi 256 (oʻzgarmas, ikkining darajasi), shuning uchun kompilyator boʻlish
  emas, bitta arzon koʻrsatma qoʻyadi (`x % 256` uchun go1.27.4 `-gcflags=-S`: `MOVBLZX`, pastki bayt). Bizning `RingMod`da boʻluvchi `len(r.buf)` oʻzgaruvchi edi.
- `container/ring` — halqa shaklidagi **linked list**, ring buffer emas (DSA-B.08 linked list'ni ochadi).
- CLRS §10.1: `head`/`tail` bilan navbatda «boʻsh» va «toʻla» bir xil koʻrinadi; biz `n` ni saqlab buni hal qildik,
  `hchan` ham `qcount`ni saqlaydi.

## Qayerda ishlaydi: `runtime/chan.go` (go1.27.4)

- [hchan, L34–L55](https://github.com/golang/go/blob/go1.27.4/src/runtime/chan.go#L34-L55): `qcount`, `dataqsiz`,
  `buf`, `sendx`, `recvx` — halqa; `recvq`, `sendq` — kutayotgan goroutine'lar; `lock` — runtime mutex'i.
- [chanrecv buffer'dan olish, L612–L626](https://github.com/golang/go/blob/go1.27.4/src/runtime/chan.go#L612-L626):
  kutayotgan yuboruvchi uchun alohida yoʻl bor. Oddiy buffer yoʻlida `chanbuf(c, c.recvx)` → `ep != nil` boʻlsa `typedmemmove` qabul qiluvchiga, `typedmemclr` slotni nollaydi (bizning `zero`),
  `recvx++` va `recvx == dataqsiz` boʻlsa 0 — `%` yoʻq.
- [chansend, L213–L283](https://github.com/golang/go/blob/go1.27.4/src/runtime/chan.go#L213-L283): L213
  bloklanmaydigan yuborish **ochiq, toʻla** channel'ning tez yoʻlida lock olmasdan `false`; tayyor yuborish L222 dagi lock'ni oladi, yopiq channel'ga yuborish panic;
  L229 kutayotgan qabul qiluvchiga buffer'siz toʻgʻridan uzatish; L236–L250 buffer'ga yozish (`sendx` ham `%`siz);
  L273 `sendq.enqueue`, L283 `gopark` — goroutine kutishga oʻtadi. Qabulda ham shunday tez yoʻl bor (L549).
- `select { case c <- v: … default: … }` ni kompilyator bitta bloklanmaydigan yuborishga aylantiradi
  ([walk/select.go L99–L119](https://github.com/golang/go/blob/go1.27.4/src/cmd/compile/internal/walk/select.go#L99-L119)
  → [selectnbsend, chan.go L770–L786](https://github.com/golang/go/blob/go1.27.4/src/runtime/chan.go#L770-L786) =
  `chansend(c, elem, false, …)`). GB-9.08 dagi `Gate.Wrap`ning `default` shoxobchasi shu yoʻl; oddiy
  `slots <- struct{}{}` esa ochiq, toʻla buffered channel'da `sendq`da kutadi. Bir nechta aloqa case'li select
  [kanallarni lock qiladi](https://github.com/golang/go/blob/go1.27.4/src/runtime/select.go#L251-L307), `default` boʻlsa ham.

Lokal toolchain fayli GitHub'dagi `go1.27.4` tegi bilan baytma-bayt bir xil (`natija/links.txt`).

## Vazifa va tekshirish

[TASK.md](TASK.md): `minute.go`da `cheapestLastMinute`, `go test ./...` oʻtguncha. Starter ataylab yiqiladi;
qolgan kod videoning oxiridagi holati. `solution/` oʻz `go.mod`iga ega.

```bash
gofmt -l . && go vet ./...
go test .                      # starter: FAIL, TASK.md xabari
(cd solution && go test ./...) # ok
go test -run '^$' -bench . -benchtime 100x ./...
```

Checker: misollar va chekka holatlar (boʻsh, bitta, teng narx, aynan 60 soniya chegarasi, bir qadamda ikki taklif
eskirishi, manfiy vaqt/narx), mustaqil oracle bilan bitta qatʼiy seed'dan 3000 kirish, 4096 taklifda `noMore ≤ 4n` ikki
rejimda: oyna butun kirish (0…40 s) va oyna haqiqatan suriladi (har soniyada bitta taklif). Vaqt emas, sanoq.
Mutantlar: har oynani qayta koʻrish, eng arzoni eskirganda qayta koʻrish, `<` / `<=` chegarasi, teng narxda eskisini
qoldirish, eskirganni `for` emas `if` bilan chiqarish — hammasi rad etiladi (`natija/selftest.txt`). `4n` chegarasi barcha kirishlarda O(n) yoki aynan deque ishlatilganining isboti emas.

## Oʻlchovlarni takrorlash

```bash
bash olchov.sh 2          # demo, counts, xato, 10 aylanish: benchmark, doubling, qoldiq; benchstat
bash natija/repeat.sh 2   # 500ms bilan ikkinchi oʻlchov
```

`taskset -c 2` — 2-raqamli mantiqiy protsessor (P-yadro, HT juftligi 3); oʻlchovdan oldin boshqa jarayon unga bogʻlanmagani
tekshirildi (`natija/cpu-check.sh`; keyingi holat `natija/cpu-check.txt`). `GOMAXPROCS=1`. Render navbati (`yt-queue`) ishlab turgan, toʻxtatilmadi; load 2.5…3.4
(`natija/muhit.txt`). Variantlar har aylanishda navbatma-navbat, tartib almashadi. benchstat
`golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`. Testlar hech qachon vaqtga qarab yiqilmaydi.

## Havolalar va tayanchlar

- [Video va yozma dars](https://haywan.uz/lab/youtube/dsa#dsa-b-07).
- Oldingi: [DSA-B.06 Stack va monotonic stack](../dsa-b-06-stack/) · keyingi: DSA-B.08 Linked list: aylantirish,
  fast/slow va pointer quvish narxi.
- Go: GB-1.01…1.08 sintaksis va test, [GB-2.01 slice va massiv](../gb-2-01-slice/), GB-2.04 pointer, GB-2.05
  receiver, [GB-3.04 generics](../gb-3-04-generics/), GB-4.07 mutex, [GB-7.02 channel](../gb-7-02-channel/),
  [GB-9.08 backpressure](../gb-9-08-bosim/).
- DSA: [A.02 benchmark](../dsa-a-02-two-sum/), [A.03 bigo](../dsa-a-03-contains-duplicate/),
  [A.07 stress va max](../dsa-a-07-longest-consecutive/), [A.04 amortized append va Constructor](../dsa-a-04-design-hashmap/), [B.04 sliding window](../dsa-b-04-sliding-window/),
  [B.06 stack va GC](../dsa-b-06-stack/). `bigo/` va `stress/` — B.06 dagi nusxa, oʻzgartirilmagan.
- [Go spec: slice expressions](https://go.dev/ref/spec#Slice_expressions), [channel types](https://go.dev/ref/spec#Channel_types),
  [runtime.ReadMemStats](https://pkg.go.dev/runtime@go1.27.4#ReadMemStats), [Go GC guide](https://go.dev/doc/gc-guide),
  [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).
