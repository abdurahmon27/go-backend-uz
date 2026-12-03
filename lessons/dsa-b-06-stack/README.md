# Stack va monotonic stack — DSA-B.06

Darsdan keyin oxirgi ochiq elementni saqlaydigan `Stack[T]`, qavs tekshiruvi, minimumli qatlamlar va keyingi issiqroq kunni topadigan indekslar stackʼini yozasiz.
`Push` caller sarlavhasini yangilashi kerak; `Pop` eski slotni tozalashi katta obyektlarning tirik qolishiga taʼsir qiladi.

## Uch masala, oʻz soʻzlarimiz bilan

- **20:** faqat ASCII qavslardan iborat satrda har yopuvchi aynan oxirgi ochiq qavsning turiga mos kelsin; hamma ochuvchi yopilsin. `{[()()]}` toʻgʻri, `{[(])}` notoʻgʻri. Asl masalada uzunlik 1…10⁴; biz boʻsh stringni ham toʻgʻri deb olamiz. Begona belgi rad etiladi.
- **155:** `Constructor`, `Push`, `Pop`, `Top`, `GetMin`. Har qatlam `value` va shu joygacha `minimum`ni saqlaydi. 7,2,2 qoʻshib, bittasini olsak minimum 2, yana olsak 7. Asl masala Pop/Top/GetMinʼni faqat boʻsh boʻlmagan stackda chaqiradi; jami chaqiruv ≤30 000. `Constructor` shu chegaraga joyni oldindan ajratadi: keyingi amallarda oʻsish yoʻq. Chegaradan tashqari ham toʻgʻri ishlaydi, ammo Push umumiy holda amortized doimiy narxli. Constructor oldindan xotira ajratish xarajatini koʻtaradi; uni O(1) initialization deb daʼvo qilmaymiz.
- **739:** har kun uchun undan keyingi birinchi **qatʼiy** issiqroq kun masofasi; yoʻq boʻlsa 0. `[58 61 59 64] → [1 2 1 0]`; `[58 58] → [0 0]`. Asl chegaralar n≤10⁵ va 30≤harorat≤100. Kirish oʻzgarmaydi.

Asl masala: https://leetcode.com/problems/valid-parentheses/

Asl masala: https://leetcode.com/problems/min-stack/

Asl masala: https://leetcode.com/problems/daily-temperatures/

## Go versiyasi va ishga tushirish

Mustaqil modul `dsa`, `go 1.27` — kursning Module 2+ snapshot formati. Hamma buyruq haqiqatan go1.27.4 bilan ishlatildi; `go mod init`ning hozirgi patch versiyasini yozishi haqida A.04 eslatmasi saqlanadi.

Quyidagi buyruqlardan oldin `export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0` qiling. Terminaldagi `go run` fayllarni yigʻib ishga tushiradi; `.` joriy paket; `_video/heap` tajriba papkasi.

```bash
go run . receiver
```

```text
nil Push len: 0
spare Push len: 0
yashirin slot: 9
pointer Push len: 1

```

Value receiver faqat slice **sarlavhasini** nusxalaydi. Zaxira cap boʻlsa backing arraydagi yashirin slot yoziladi, callerʼning len maydoni esa oʻzgarmaydi. Bu «hech qanday xotira yozilmadi» degani emas. Pointer receiver asl sarlavhani saqlaydi. Stackʼni nusxalab mustaqil stack sifatida ishlatmang: backing array umumiy.

```bash
go run . demo
```

```text
qavs: true false
min: 2
min: 7
kun: [1 2 1 0]

```

## Pop va GC: real heap tajribasi

`Pop`: avval qiymatni `x` ga oling, keyin `var zero T`ni eski slotga yozing, soʻng qisqartiring, oxirida x qaytsin. `T` pointer boʻlsa zero=nil; har T uchun bevosita nil yozib boʻlmaydi.

```bash
go run ./_video/heap leak
go run ./_video/heap clear
```

```text
HeapAlloc delta MiB: full=64.00 after=64.00 len=0 cap=64 clear=false
HeapAlloc delta MiB: full=64.00 after=0.00 len=0 cap=64 clear=true
```

64 ta alohida 1 MiB massiv: `*[1<<20]byte`; bitta katta massivdan 64 ta subslice emas. Har obyektga yozildi, boshlangʻich/fill/pop bosqichlari orasida `runtime.GC()` tugashi kutiladi. `runtime.ReadMemStats` → `HeapAlloc` (bayt), boshlangʻichdan delta hisoblanadi; `runtime.KeepAlive(s)` oxirgi oʻlchovdan keyin sʼni tirik tutadi. Popʼning qaytargan pointerini caller saqlamagan holat oʻlchanadi: qaytgan pointer tirik boʻlsa, obyekt ham tirik qoladi. `len=0` obyektlarga yoʻlni uzmaydi, backing array hali cap bilan tirik. Oʻnta mustaqil jarayon har variantda bir xil yaxlitlangan 64.00/0.00 MiB natija berdi (`natija/heap.txt`). Bu RSS yoki OSʼga qaytgan sahifalar miqdori emas.

## Qanday taniladi

- Ichma-ich qavs / oxirgi ochilgan ish birinchi yopiladi → stack.
- Oldingi holatni bekor qilganda minimum qaytsin → har qatlamda qiymat + shu joygacha minimum.
- «Keyingi qatʼiy kattaroq» va kunlar tartibi kerak → saralamasdan, javobsiz indekslar monotonic stackʼi.
- Teng haroratlarda n=100 000 boʻlsa brute n(n−1)/2 = 4 999 950 000 solishtirish (hisoblangan ekstrapolyatsiya, shu kattalikda vaqtni oʻlchamadik). Haroratning 71 xil qiymati boʻlishi bu **aynan sekin kodni** qutqarmaydi. Cheklangan domen uchun boshqa yechimlar ham bor; stack ixtiyoriy taqqoslanadigan qiymatlarda ishlaydi.

`pending` ichidagi indekslar vaqt boʻyicha ortadi; ularning haroratlari pastdan yuqoriga **oʻsmaydi**, tenglar turadi. Issiqroq yangi kun kelganda oxirgi indekslar chiqadi, javobi `i-j`. Har indeks bir marta push va koʻpi bilan bir marta pop boʻladi. Muvaffaqiyatli solishtirish popʼga, muvaffaqiyatsizi bir kunning toʻxtashiga bogʻlanadi: n≥1 uchun harorat solishtirishlari <2n, sikl shartlari kirmaydi. Stack oxiri qayta oʻqilishi mumkin. Bu hisob chiziqli narxning sababi, chekli oʻlchov esa uning dalili bilan mosligini tekshiradi.

`dailyBrute` oracle sifatida qoldirilgan; 2000 qatʼiy seedʼli kirish solishtiriladi. Alohida counter nusxalari ham 1000 kirishda production natijalari bilan tekshiriladi.

## Oʻlchovlarni takrorlash

```bash
bash olchov.sh 0
bash natija/repeat.sh
bash natija/doubling-repeat.sh
go run . counts
go run . costs
```

`taskset -c 0` **nol mantiqiy CPU**ni tanlaydi, nol/ikki yadro sonini emas. i5-12450H, CPU0 P-core, HT sibling CPU1; boshlashda `ps`/`taskset` orqali boshqa tor-affinity benchmark yoʻqligi tekshirildi. Barcha tajriba `GOMAXPROCS=1`, `CGO_ENABLED=0`, `GOTOOLCHAIN=go1.27.4`. Render navbati active, toʻxtatilmadi. CPUning umumiy bandligi boshqa jarayonlar sabab oʻzgaradi: rezervatsiya OS izolyatsiyasi emas.

`b.Loop`, setup tashqarida, natija sinkʼga yoziladi, `-benchmem`; har n/variantga 10 namuna: `-count=1` oʻnta interleaved aylanishda, variant tartibi almashadi. Birinchi yurish 100ms, shovqin tufayli takror 300ms. Hech qachon vaqtga qarab test yiqitilmaydi. `benchstat` versiya va barcha loadlar `natija/muhit.txt`da.


## Qayerda ishlaydi

[Go go1.27.4 slices.Delete, L231–235](https://github.com/golang/go/blob/go1.27.4/src/slices/slices.go#L231-L235): `oldlen` saqlanadi, `append` bilan slice qisqartiriladi, `clear(s[len(s):oldlen])` eski pointerlarni GC uchun oʻchiradi. Bu Popʼdagi slotni zero qilishning ayni xotira qoidasidir; stdlib shu joyda monotonic stack ishlatadi demaymiz. `clear` slice elementlarini nol qiymatga yozadi; `...` sliceʼni append argumentlariga yoyadi (GB-2.01). Asl kod versiyasi lokal toolchain va remote permalink bilan tekshirildi.

Bozorʼning kodini oʻzgartirmadik. TASKʼdagi batch narx-span analitikasi `int64` tiyin bilan shu invariantni chapga qarab qoʻllaydi; narxlar tengligi ham kiritiladi. Narx qayta yuqorilagan kuni qaysi oldingi kunlar toʻsiq boʻla olmasligini toping.

## Vazifa va tekshirish

[TASK.md](TASK.md) talabini `span.go`da bajaring, `go test ./...` oʻtguncha. Starter shu vazifada ataylab yiqiladi. Kodning qolgan qismi videoning tugallangan yechimidir. `solution/` oʻz go.modʼiga ega:

```bash
go vet ./...
go test .
(cd solution && go test ./...)
go test -run '^$' -bench . -benchtime 100x ./...
```

Checker: chekka holatlar, takror, manfiy/katta int64 narxlar, mustaqil oracle, 2000 seedʼli kirish, n=2048 teng/oʻsuvchi/kamayuvchi/takroriy naqshlar. Narx faqat `atMost(old,current)` orqali ochiladi; callback murojaatlari ≤4n boʻlishi shart. Kvadratik va off-by-one mutantlar rad etilishi `natija/checker-probes.txt`da qayd qilinadi.

## Havolalar va tayanchlar

- [Video — dsa playlist](https://haywan.uz/lab/youtube/dsa#dsa-b-06) · [yozma dars](https://haywan.uz/lab/youtube/dsa#dsa-b-06).
- [Oldingi: DSA-A.04 amortized append](../dsa-a-04-design-hashmap/) · keyingi: [DSA-B.07 Queue, deque va ring buffer: channel har doim queue emas](https://haywan.uz/lab/youtube/dsa#dsa-b-07).
- [GB-2.01 slice](../gb-2-01-slice/) · [GB-2.05 receiver](../gb-2-05-metodlar/) · [GB-3.04 generics](../gb-3-04-generics/). Qolgan asosiy Go spellings GB-1.01…1.08, struct/pointer GB-2.03/2.04, ASCII GB-2.10, slices GB-3.05.
- [DSA-A.02 benchmark](../dsa-a-02-two-sum/), [A.03 bigo.Doubling](../dsa-a-03-contains-duplicate/), [A.01 kesh](../dsa-a-01-kesh/), [A.07 stress.Check](../dsa-a-07-longest-consecutive/). bigoʼning nomi va APIʼsi saqlandi; faqat chop etish aniqligi 3→6 kasr: mikrosekunddan kichik qiymatni 0.000 ms qilib yoʻqotmaslik uchun. `stress/` oʻzgarmagan snapshot.
- [Go spec: method declarations / receiver type parameters](https://go.dev/ref/spec#Method_declarations), [slice types](https://go.dev/ref/spec#Slice_types), [clear](https://go.dev/ref/spec#Clear).
- [runtime.ReadMemStats, GC, KeepAlive](https://pkg.go.dev/runtime@go1.27.4), [Go GC guide](https://go.dev/doc/gc-guide), [Delete va GC](https://go.dev/blog/generic-slice-functions).

## Shu mashinadagi natijalar

```text
impl n median_ms ratio
brute 128 0.003596 -
brute 256 0.012419 3.45
brute 512 0.045440 3.66
brute 1024 0.169368 3.73
brute 2048 0.663061 3.91
brute 4096 2.637983 3.98
brute 8192 10.418593 3.95
stack 128 0.000326 -
stack 256 0.000626 1.92
stack 512 0.001251 2.00
stack 1024 0.002440 1.95
stack 2048 0.004242 1.74
stack 4096 0.007804 1.84
stack 8192 0.014753 1.89
```

Takroriy 8192-kun benchmark mediana: brute9.372ms ±46%, stack14.19µs ±13%; ± mediananing 95% ishonch oraligʻi. Namuna oraligʻi9.046…17.022ms va13.659…17.129µs. Birinchi yurish8.637ms ±22% va14.50µs ±11%. Tezlashishning aniq soni daʼvo qilinmaydi; `benchstat-repeat.txt` p=0.000 n=10. Render active; load va benchstat versiyasi `natija/muhit.txt`.


Tajribadan stdlib chaqiruvini ham tekshirish: `go run ./_video/delete` natijasi `len: 1 eski slot nil: true` (`natija/delete.txt`). Bu `slices.Delete`ning oxirgi eski pointer slotini aynan shu toolchainʼda tozalashini tasdiqlaydi.

`benchstat` oʻrnatish (DSA-A.02): `go install golang.org/x/perf/cmd/benchstat@v0.0.0-20261117185222-4febdb082b2c`. Skriptlar default `$(go env GOPATH)/bin/benchstat`ni oladi; `BENCHSTAT=/boshqa/yoʻl/benchstat` bilan oʻzgartirasiz.

Aniq doubling rerun har aylanishda **brute → stack** tartibida, oʻnta almashinuvchi juftlik; asosiy va 300ms benchmark sweepʼlari esa har aylanishda boshlangʻich variantni ham almashtiradi. Bu farq yashirilmaydi. Timing tarqalishi va chekli kirishlar sabab asymptotik xulosa yakka nisbatdan emas, manba invariantidan va aniq sanoqdan chiqariladi.
