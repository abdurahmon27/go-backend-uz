# Linked list: aylantirish, fast/slow va pointer quvish narxi — DSA-B.08

Darsdan keyin bogʻlangan roʻyxatni joyida aylantirasiz (LeetCode 206), fast/slow pointerlar bilan halqani va uning
boshini O(1) qoʻshimcha xotirada topasiz (141, 142) va nega ular aynan halqa boshida uchrashishini isbotlay olasiz.
go1.27.4 `container/list` manbasini oʻqiysiz va roʻyxat boʻylab yurish slice'dan necha barobar sekinligini
L1 keshdan operativ xotiragacha oʻlchaysiz.

## Uch masala, oʻz soʻzlarimiz bilan

`ListNode` — LeetCode bergan tur (`list.go`): `Val int` va `Next *ListNode`, keyingi tugunning manzili; `Next == nil`
roʻyxat oxiri (halqasizda). Bu linux/amd64 mashinada tugun 16 bayt; noldan sanalgan i indeksga boshdan i qadam.

- **206 Reverse Linked List:** roʻyxatni teskari qiling va yangi boshini qaytaring. `100 → 200 → 300` →
  `300 → 200 → 100`. Asl masalada tugunlar 0…5000, qiymatlar −5000…5000, xotira sharti yoʻq. O(1) qoʻshimcha
  xotira — bizning shart (CLRS 3-nashr, 10.2-7 mashq: «Θ(n) vaqt, rekursiyasiz, oʻzgarmas qoʻshimcha xotira»).
- **141 Linked List Cycle:** `Next` zanjirida biror tugun ikkinchi marta uchrasa, halqa bor: `bool` qaytaring.
  Bizning misol: `10 → 20 → 30 → 40 → 50`, `50.Next = 30`. Asl masalada tugunlar 0…10⁴; qoʻshimcha savol: O(1) xotira.
- **142 Linked List Cycle II:** halqa boshlanadigan tugunni qaytaring (bizning misolda `30`), halqa boʻlmasa `nil`.
  Roʻyxatni oʻzgartirish mumkin emas. Cheklovlar 141 bilan bir xil.

Asl masala: https://leetcode.com/problems/reverse-linked-list/

Asl masala: https://leetcode.com/problems/linked-list-cycle/

Asl masala: https://leetcode.com/problems/linked-list-cycle-ii/

LeetCode imzolari saqlangan (`reverseList`, `hasCycle`, `detectCycle`), kodni u yerga qoʻyish mumkin. 206 ning
rekursiv varianti DSA-A.05 (rekursiya) dan keyin; bu darsda faqat sikl.

## Go versiyasi va ishga tushirish

Mustaqil modul `dsa`, `go 1.27`. Hamma buyruq `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` bilan ishlatildi (C kompilyatorisiz).
`go run .` joriy paketni yigʻib ishga tushiradi; birinchi soʻz rejim (`demo`, `xato`, `qadam`, `stdlib`, `doubling`).
Fayllar: `list.go` (tur, 206), `cycle.go` (141, 142, map oracle), `walk.go` (oʻlchov uchun yurishlar), `build.go`
(testlar uchun roʻyxat yasash), `counts.go` (qadam sanash), `palindrome.go` (vazifa), `tekshiruv_test.go`, `bench_test.go`.

### 1. Joyida aylantirish (206)

```go
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	cur := head
	for cur != nil {
		next := cur.Next // keyingisini saqlaymiz
		cur.Next = prev  // strelkani orqaga buramiz
		prev, cur = cur, next
	}
	return prev
}
```

Uch pointer: `prev` — teskari boʻlgan qismning boshi, `cur` — joriy tugun, `next` — keyingisi. Yangi tugun yoʻq:
O(1) qoʻshimcha xotira (checker `testing.AllocsPerRun` bilan 0 ni tekshiradi), har tugunga bitta qadam: O(n).

Keng tarqalgan xato — `next`ni saqlamaslik (`badReverse`):

```text
$ go run . xato
[100 200 300] → [100]
```

`prev, cur = cur, cur.Next` qatorida oʻng tomon avval hisoblanadi, lekin `cur.Next` bir qator oldin `prev`ga, yaʼni
`nil`ga burilgan. Qaytgan boshdan `200` va `300`ga yetib boʻlmaydi. Boshqa tirik ishora qolmasa, GC ularni yigʻishi mumkin; qachon yigʻilishi kafolatlanmaydi.

### 2. Halqa va uning boshi (141, 142)

Oracle (`detectCycleMap`): koʻrilgan tugunlar `map[*ListNode]bool`. Kalit — pointer: ikki pointer bitta tugunni
koʻrsatsa teng (Go spec, Comparison operators); qiymati bir xil ikki tugun — boshqa-boshqa kalit. Birinchi qayta
koʻrilgan tugun — halqa boshi. Xotira O(n).

Fast/slow (`meet`): `slow` bir, `fast` ikki qadam. Halqasizda `fast == nil` yoki `fast.Next == nil` bilan toʻxtaydi
(toq uzunlikda oxirgi tugunda). Ikkalasi halqaga kirgach, nisbiy masofa λ boʻyicha har qadamda bittaga oʻzgarib, nolga keladi.
Shart `fast != nil && fast.Next != nil`: ikkinchi qism boʻlmasa, toq uzunlikdagi halqasiz roʻyxatda `fast.Next.Next`
`nil`ning `Next`ini oʻqiydi (`natija/oraliq-savol.txt`: 2 tugunda `false`, 3 tugunda
`panic: runtime error: invalid memory address or nil pointer dereference`).

**Nega ikkinchi bosqich halqa boshida toʻxtaydi (isbot).** μ — boshdan halqa boshigacha qadamlar, λ — halqa
uzunligi. Uchrashganda `slow` t, `fast` 2t qadam yurgan va ikkalasi bitta tugunda. Ikkalasi ham halqada boʻlgani uchun
ortiqcha t qadam butun aylanalar: t = k·λ (k ≥ 1). `slow` turgan joy — boshdan t qadam. Undan yana μ qadam: jami
μ + k·λ qadam, bu boshdan μ qadamdagi tugun (halqa boshi) va yana k ta toʻliq aylana — yaʼni halqa boshi. Boshdan
chiqqan pointer ham aynan μ qadamda halqa boshiga keladi; undan oldin ular uchrashmaydi, chunki boshdan chiqqan pointer
halqadan tashqarida. Shuning uchun `detectCycle`dagi ikkala pointer μ qadamdan keyin halqa boshida teng boʻladi.

```text
$ go run . demo
[100 200 300] → [300 200 100]
[10 20 30 40 50 → 30] halqa: true uchrashuv: 40 boshi: 30
```

Bizning misolda μ = 2, λ = 3, t = 3 = 1·λ: uchrashuv `40`da, ikkinchi bosqich 2 qadamda `30`ga keladi.

Checker (`go test -run 'Reverse|Cycle' .`): 206 — 2000 tasodifiy roʻyxat `slices.Reverse` oracle bilan; 142 —
5000 tasodifiy roʻyxat (0…40 tugun, qiymatlar 0…4, halqa ⅔ hollarda) `detectCycleMap` oracle bilan, `hasCycle`
bilan muvofiqlik, roʻyxat oʻzgarmagani (har `Next` joyida) va 1000 tugunda 0 ajratish.

**O(n) — sanab:** `go run . qadam` — har n uchun 1000 ta tasodifiy halqali roʻyxat (μ, λ tasodifiy), eng koʻp
pointer siljishi (`3·t + 2·μ`):

```text
n eng-kop-siljish siljish/n
1250 6240 4.99
2500 12491 5.00
5000 24990 5.00
10000 49965 5.00
```

Bu sonlar chegarani tasvirlaydi; `5.00` yaxlitlangan. Isbot: n=μ+λ, birinchi uchrashuvgacha t≤μ+λ,
shuning uchun jami `3t+2μ≤3(μ+λ)+2μ≤5n` — O(n). Bu hisob shartdagi qoʻshimcha maydon oʻqishlarini sanamaydi. Vaqt bilan ham (`go run . doubling floyd|reverse`,
`natija/doubling-summary.txt`): n = 1024 … 65536 da har ikki barobarda ×1,96 … ×2,11.

**Saqlangan xotira va vaqt oʻlchovi (halqa oʻrtadan, `BenchmarkCycle`, `-benchmem`, 10 namuna, `natija/benchstat-cycle-n.txt`;
n = 10⁴ yana ikki oʻlchovda `natija/benchstat-cycle*.txt`):**

| n | map oracle: vaqt | map: xotira | fast/slow: vaqt | fast/slow: xotira |
|---|---|---|---|---|
| 10³ | 58,6 µs ± 12 % | 72,5 KiB, 20 ajratish | 1,8 µs ± 3 % | 0 |
| 10⁴ | 563,5 µs ± 45 % (boshqa ikki oʻlchov: 582,6 ± 18 %, 571,8 ± 7 %) | 577,6 KiB, 79 ajratish | 18,1 µs ± 6 % | 0 |
| 10⁵ | 8,43 ms ± 24 % | 4,51 MiB, 530 ajratish | 183 µs ± 6 % | 0 |

10⁵ — asl 142 chegarasidan katta masshtab tajribasi. Map xotirasi n bilan oʻsadi (O(n)); fast/slow 0 B/op,
0 allocs/op berdi, lekin lokal pointerlar O(1) qoʻshimcha xotira egallaydi. benchstat: −96,8 … −97,8 % (p = 0,000, n = 10).

### 3. `container/list` ichida (go1.27.4)

`src/container/list/list.go` — ikki tomonlama roʻyxat. Lokal toolchain fayli GitHub'dagi `go1.27.4` tegidagi bilan
bayt-bayt bir xil (`natija/links.txt`).

- **`Element`** (L15–L28): `next, prev *Element`, `list *List` (element qaysi roʻyxatniki), `Value any`.
  Bu linux/amd64 da 40 bayt; oʻlchangan `PushBack(i)` kontekstida Element uchun 48 baytlik sinf,
  katta (≥ 256) `int` uchun yana 8 bayt: 2 ajratish. Har qanday `any` qiymati uchun bu sonlar bir xil emas.
- **Sentinel `root`** (L48–L51, `Init` L54–L59): `List` ichida qiymatsiz `root Element`. `Init` uning `next` va
  `prev`ini oʻziga ulaydi: boʻsh roʻyxat — halqa. Oxirgi elementning `next`i va birinchisining `prev`i `&l.root`.
  Shuning uchun ichki `insert`da (L92–L100) toʻrtta qoʻshnilik pointeri yoziladi, bitta ham `if` yoʻq.
  Yana `e.list = l` egalik pointeri yoziladi va len oshadi. Bu Init/lazyInit dan keyingi ichki ulashga tegishli;
  lazyInit va Next nil tekshiradi.
- **`lazyInit`** (L85–L89): `root.next == nil` boʻlsa `Init`. Nol qiymatli `List`da hamma pointer `nil`, shuning
  uchun `var l list.List` darhol ishlaydi (`PushBack` L150–L153 avval `lazyInit`ni chaqiradi). `Front`/`Back`
  (L69–L82) avval `len`ni tekshiradi, shuning uchun nol qiymatda ham `nil` qaytaradi.
- **Nega `Element.list`:** (1) `Next()` (L31–L36) `p != &e.list.root` bilan sentinel'ga yetganini biladi va `nil`
  qaytaradi — foydalanuvchi `root`ni koʻrmaydi; (2) `Remove` (L134–L141), `MoveToFront`, `InsertBefore` va boshqalar
  `e.list == l` ni tekshiradi: begona element roʻyxatni oʻzgartirmaydi. `Remove` baribir `e.Value`ni qaytaradi;
  (3) `remove` (L108–L115) `e.next`, `e.prev`ni `nil` qiladi (izohda «avoid memory leaks») va `e.list = nil`: ikkinchi
  `Remove` xavfsiz, oʻchirilgan elementning `Next()`i `nil`. Bu DSA-B.07 dagi qoidaning teskari tomoni: u yerda
  konteyner (massiv) olingan obyektni ushlab qolardi; bu yerda roʻyxat `e`ni allaqachon tashlagan, lekin siz ushlab
  turgan `e` qoʻshnilariga (va ular orqali butun roʻyxatga) pointer saqlasa, ular tirik qolardi. `Value` tozalanmaydi:
  e tirik boʻlsa, uning qiymati ham ushlanishi mumkin; uni almashtirish yoki e ni tashlash kerak.

```text
$ go run . stdlib
nol qiymat: 2 100
begona Remove: 2 0
Remove'dan keyin: 1 <nil>
```

Halollik uchun: `container/list` generik emas (`Value any`, olishda type assertion), har element alohida ajratiladi
(bu linux/amd64 oʻlchovida `Element` 40 bayt, 48 baytlik sinf; katta `int` uchun yana 8 bayt — `PushBack`
2 ajratish, 56 B, `natija/pushback.txt`) va yurish slice'dan sekin (pastdagi oʻlchov). Hujjat (L47): «The zero value
for List is an empty list ready to use». U oʻrtadan O(1) olib tashlash yoki koʻchirish kerak boʻlganda, element
pointeri boshqa joyda (masalan map'da) saqlanganda oʻrinli — `BenchmarkMiddle` (oʻrtadagi elementni olib, yana
joyiga qoʻyish, 10 namuna, `natija/benchstat-middle.txt`):

| n | container/list | slice (`slices.Delete` + `slices.Insert`) |
|---|---|---|
| 1 024 | 37 ns ± 12 % | 183 ns ± 14 % |
| 8 192 | 46 ns ± 20 % | 1,23 µs ± 26 % |
| 65 536 | 69 ns ± 21 % | 11,9 µs ± 27 % |

Bu saqlangan vaqtlar faqat Remove emas: qayta kiritish va list uchun 48 bayt ajratish ham kiradi.
Slice n bilan chiziqli oʻsadi (n × 64 → vaqt × 65); roʻyxatda oʻsish kichik (kesh: 64K elementli roʻyxat ~3,5 MiB).

## Qayerda ishlaydi: `net/http` Transport (go1.27.4)

`src/net/http/transport.go` L3451–L3488, `connLRU`: boʻsh HTTP ulanishlar (`persistConn`) roʻyxati va
`map[*persistConn]*list.Element`. Boʻsh ulanishlarning asosiy joyi `t.idleConn map[key][]*persistConn` (host
boʻyicha slice, L1215); `idleLRU` (connLRU) — hamma hostlar boʻyicha umumiy LRU tartibi, chiqarib tashlash uchun.
Qaytgan ulanish `PushFront` bilan boshiga qoʻyiladi (`add`), `MaxIdleConns != 0` va chegara oshsa (L1217–L1219; nol umumiy cheklovsiz) `removeOldest`
`Back()`dagi eng eskisini oladi (`ele.Value.(*persistConn)` — bitta qiymatli type assertion: tur boshqa boʻlsa panic),
`Remove` va `delete` qiladi. Ulanish qayta olinsa yoki yopilsa (L1300, L1342), `remove` (L3478–L3483) uni map orqali
oʻrtacha O(1) da topib, roʻyxat oʻrtasidan O(1) da olib tashlaydi — roʻyxat aynan shu uchun. Bu LRU shakli — keyingi DSA darsi
(DSA-G.01). Runtime'da ham bor: `runtime/chan.go` L57–L60 `waitq{first, last *sudog}` — channel'ni kutayotgan
goroutine'lar ikki tomonlama roʻyxati (`sudog.next`, `sudog.prev`, runtime2.go), DSA-B.07 dagi `recvq`/`sendq`.

## Pointer quvish narxi: slice va roʻyxat

`BenchmarkWalk` (DSA-A.01 dagi `olcha` harness): bitta O(n) yurish — yigʻindi — toʻrt xil xotirada, n = 2¹⁰ … 2²³:

- `slice` — `[]int`, elementlar bitta massivda (8 bayt);
- `tartibli` — `ListNode`lar ketma-ket yaratilgan va shu tartibda ulangan (Go allocator ularni odatda yonma-yon
  qoʻyadi, DSA-A.01 `YonmaYon`);
- `aralash` — alohida yaratilgan tugunlar tasodifiy tartibda ulangan (uzluksiz blok kafolatlanmaydi): xotira tartibi va
  roʻyxat tartibi mos emas. Uzoq ishlagan dasturdagi roʻyxat bunga oʻxshash boʻladi (qoʻshish/oʻchirishdan keyin; GC
  tugunlarni koʻchirmaydi), lekin u yerda tugunlar boshqa obyektlar orasida sochilgan boʻladi;
- `stdlib` — `container/list`, `PushBack` bilan.

Ish: `taskset -c 4` (P-yadro, HT juftligi cpu5; asosiy oʻlchov oldidan cpu4 38 %, cpu5 18 % band edi — render
navbati; takror oldidan 1 % va 4 %, shuning uchun L1/L2 xulosalari takrorga ham tayanadi), `GOMAXPROCS=1`, har raundda har variant alohida jarayonda
`-test.count 1`, 10 raund, tartib har raundda teskari; `ns/el` medianasi. Ikki oʻlchov: asosiy (benchtime 200 ms,
yuk 3,2–7,1) va takror (500 ms, yuk 2,6–3,1). Render navbati (`yt-queue`) ikkalasida ham ishlab turdi.

Saqlangan ns/element medianalari (asosiy · takror); bu mashina va yukdagi tarixiy natijalar:

| n | baytlar (tugun) | slice | tartibli | aralash | stdlib |
|---|---|---|---|---|---|
| 1 024 | 16 KiB | 0,27 · 0,25 | 1,20 · 1,23 | 1,20 · 1,22 | 1,49 · 1,54 |
| 4 096 | 64 KiB | 0,26 · 0,24 | 1,21 · 1,32 | 2,24 · 2,43 | 1,65 · 1,60 |
| 65 536 | 1 MiB | 0,27 · 0,24 | 1,21 · 1,21 | 6,44 · 6,89 | 1,70 · 1,61 |
| 262 144 | 4 MiB | 0,28 · 0,25 | 1,23 · 1,22 | 21,9 · 17,9 | 3,38 · 3,13 |
| 1 048 576 | 16 MiB | 0,34 · 0,37 | 1,50 · 1,52 | 65,3 · 66,1 | 3,80 · 3,86 |
| 8 388 608 | 128 MiB | 0,50 · 0,46 | 1,71 · 1,59 | 94,2 · 92,3 | 3,70 · 3,64 |

Toʻliq: `natija/walk-median.txt`, `natija/walk-median-repeat.txt`, benchstat `natija/benchstat-walk*.txt`.

- **Tartibli roʻyxat slice'dan 3,4–5,4 barobar sekin** (barcha n, ikki oʻlchov; n = 2²⁰ da 4,1–4,4). Tugunlar
  ketma-ket, prefetcher keyingi qatorlarni oldindan olib keladi, lekin har qadam oldingi oʻqish natijasini kutadi:
  ~1,2 ns — butun yurishning element boshiga narxi, sof L1 kechikishi emas. Slice'da keyingi manzil oldindan maʼlum, protsessor bir necha oʻqishni birga kutadi.
- **Oʻsha L1 tajribasida ishonchli farq topilmadi:** n = 1024 va 2048 da benchstat `~` (p = 0,99 / 0,62 va 0,72 / 0,48 —
  `natija/benchstat-tartibli-aralash*.txt`): bu tenglik isboti emas.
- **L1'dan chiqqach aralash koʻtariladi:** 64 KiB da ~2,2–2,4 ns, L2 oraligʻida 2–7 ns, L3 oraligʻida (2–8 MiB)
  12–40 ns (bu oraliqda tarqoqlik katta: ±28 … ±85 %; L3 boshqa yadrolar bilan umumiy, render ishlab turgan edi),
  operativ xotirada ~92–94 ns — slice'dan ~190–200 barobar.
- **container/list** tartibli yaratilsa ham 1,5 → 3,9 ns: Element 40 bayt, oʻlchovda 48 bayt ajratish + qiymat alohida, bir kesh qatoriga kamroq
  element sigʻadi va yurishda koʻproq qator olib kelinadi.
- **TLB:** katta n'da manzil tarjimasi keshi (TLB) xatolari ham qoʻshiladi (DSA-A.01, Drepper §3.3.2) — L2
  oraligʻidagi 6–7 ns sof L2 kechikishidan katta; biz TLB'ni alohida oʻlchamadik.
- **DSA-A.01 bilan solishtirish:** A.01 xuddi shu tuzilishni (`RoyxatSochilgan`) 2²⁰ tugunda ~97 ns/el oʻlchagan;
  bu yerda 65–66 ns. 16 MiB — L3 (12 MiB) dan sal katta chegara oʻlcham va yukka sezgir: expert critic ikkalasini
  ketma-ket cpu6 da yurgizganda A.01 58–80, B.08 56–87 ns chiqdi. Chegaradagi bitta raqamga emas, egri chiziqqa qarang.
- **Oʻlchamlar:** slice elementi 8 B, tugun 16 B: 128 MiB tugun = 64 MiB slice (ikkalasi ham L3 dan ancha katta).
  Grafikdagi L1/L2/L3 chiziqlari tugunlar uchun (3K / 80K / 768K tugun); slice har qavatni ikki barobar katta n'da
  kesib oʻtadi. «~200×» — bitta element vaqti nisbati, ikkalasi ham operativ xotiradan.

Ishda: koʻp yuriladigan maʼlumot — slice'da; roʻyxat faqat oʻrtadan O(1) olib tashlash/koʻchirish kerak boʻlsa va
element pointeri boshqa joyda saqlansa (LRU).

## Qanday taniladi

- «Joyida», «O(1) qoʻshimcha xotira», «roʻyxatni teskari/qayta ulang» → `prev/cur/next`, avval `next`ni saqlash.
- «Halqa bormi», «qayta tashrif», O(1) xotira talabi → fast/slow; «halqa qayerdan boshlanadi» → uchrashuvdan keyin
  boshdan va uchrashuvdan bir qadamdan.
- «Oʻrtasi», «ikki yarim», «oxiridan k-chi» → fast/slow — vazifa 234 dagi shart mid'ni birinchi yarim oxiriga, toq n da markazga olib keladi.
- O(1) xotira talab qilinmasa: map oracle (O(n) xotira) ham toʻgʻri va oddiy; uni stress test uchun saqlang.

Jadvaldagi qator: `JADVAL.md`, DSA-B.08.

## Vazifa va tekshirish

`TASK.md`: LeetCode 234 (borish-qaytish marshruti), O(1) qoʻshimcha xotira va roʻyxatni tiklash bilan.

```bash
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
```

Starter hozir yiqiladi (`TASK.md: isPalindrome 1000 tugunli roʻyxatda har chaqiruvda 9 marta xotira ajratdi …`).
Starter xotirasi n bilan oʻsadi: 24,6 KiB / 349 KiB / 3,9 MiB (n = 10³ / 10⁴ / 10⁵), yechimda 0 B
(`natija/benchstat-palindrome.txt`). Checker: misollar, chekka holatlar, 3000 ta tasodifiy roʻyxat mustaqil oracle
bilan, `Next` va `Val` tiklangani, 1000 va 100 000 tugunda `testing.AllocsPerRun` = 0. `natija/selftest.txt`:
tiklamaydigan, erta `return` qiladigan, `Val`ni buzadigan, oʻrtani notoʻgʻri topadigan, `[100000]int`, `[8192]int`
(stack) va `make([]int, 0, 1024)` variantlari rad etiladi (`natija/mutant/`). Checker vaqtni tekshirmaydi: O(n²)
yechim oʻtadi; rekursiv yechim (stack'da O(n)) ham ajratishsiz oʻtadi — rekursiya DSA-A.05 da. Yechim: `solution/`.

## Chuqurroq: `List` qiymatini nusxalamang

`List` ichida `root` qiymat sifatida turadi, shuning uchun `b := a` sentinel'ni ham nusxalaydi, elementlar esa hali `a`ning
`root`iga ishora qiladi (`natija/kopiya.txt`, `go vet` jim):

```go
var a list.List
a.PushBack(1)
b := a
b.PushBack(2)
// a.Len: 1 b.Len: 2;  a boʻylab yurish: 1 2 <nil>  — sentinel koʻrinib qoldi
```

`*list.List` (`list.New()`) bilan ishlang yoki `List`ni oʻz ichiga olgan struct'ni pointer bilan uzating. CLRS ham
sentinel'ning narxini aytadi: har roʻyxatga bitta qoʻshimcha element (bu yerda 40 bayt).

## Oʻlchovlarni takrorlash

```bash
bash olchov.sh 4                              # asosiy: natija/*.txt (bir necha daqiqa)
TAG=-repeat BENCHTIME=500ms bash olchov.sh 4  # takror: natija/*-repeat.txt
bash natija/extra.sh 4                        # BenchmarkCycle n=10³…10⁵, BenchmarkMiddle, BenchmarkPalindrome (~1 daqiqa)
bash natija/cpu-check.sh                      # CPU bandligi va tor affinity'li jarayonlar
bash natija/selftest.sh > natija/selftest.txt # papka self-testi va natija/mutant/ variantlari
```

`natija/muhit*.txt`: go versiyasi, CPU, kesh oʻlchamlari (sysfs: L1d 48K, L2 1280K, L3 12288K), benchstat versiyasi
(`golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`), har raund boshidagi yuk va navbat holati.
`natija/ekran.txt` — videodagi buyruqlarning qayta ishga tushirilgan chiqishi.

Cycle filtri tuzatildi: `BenchmarkCycle/n=.*/impl=$impl` (oxirida `$`), chunki nomlarda n qavati bor.
Avvalgi `BenchmarkCycle/impl=...` hech narsa tanlamagan; videoning cycle qiymatlari alohida extra.sh
yurishlari bilan tekshirilgan. `TAG=-precision` yurishi tuzatilgan skriptni tekshiradi; video raqamlari saqlangan.

## Havolalar va tayanchlar

- Video: «Golang DSA #14» (kanaldagi DSA playlist'ida); yozma dars: https://haywan.uz/lab/youtube/dsa#dsa-b-08
- Oldingi DSA papkasi: `../dsa-b-07-ring-buffer`; keyingi DSA darsi: DSA-G.01 (LRU cache).
- Kerakli Go darslari: GB-1.05 (`&&`), GB-1.06 (`for`), GB-2.01 (slice), GB-2.02 (map), GB-2.03 (struct), GB-2.04
  (pointer, `nil`, nil pointer panic), GB-2.05 (pointer receiver), GB-2.07 (`any`, type assertion), GB-5.05 (pool).
- DSA: A.01 (kesh, zanjir, `olcha`), A.02 (benchmark, benchstat), A.03 (doubling, `bigo`), A.07 (oracle, `stress`),
  B.02 (juft tayinlash, `AllocsPerRun`), A.04 (hash savatlari), B.07 (slotni tozalash).
- Manbalar: https://github.com/golang/go/blob/go1.27.4/src/container/list/list.go ;
  https://github.com/golang/go/blob/go1.27.4/src/net/http/transport.go#L3451-L3488 ;
  Go spec «Comparison operators» (pointer tengligi) https://go.dev/ref/spec#Comparison_operators ,
  «Assignment statements» (juft tayinlash: avval oʻng tomon) https://go.dev/ref/spec#Assignment_statements ;
  Floyd sikl topish — Knuth, TAOCP Vol. 2, §3.1, mashq 6; CLRS 3-nashr, 10.2-boʻlim (bogʻlangan roʻyxat, sentinel) va
  10.2-7 mashq (O(1) xotirada teskari qilish).
