# DSA-B.02 · Two pointers: Valid Palindrome (`oʻ` bilan), Two Sum II va 3Sum

Kurs: **DSA + LeetCode (Go'da)** · dars 6 · video: YouTube'dagi "Golang DSA #6" (kanaldagi "DSA + LeetCode" playlist'i) ·
yozma dars: [haywan.uz/lab/youtube/dsa#dsa-b-02](https://haywan.uz/lab/youtube/dsa#dsa-b-02)

> **Go versiyasi.** Go 1.27 (`go.mod`: `go 1.27`; oʻlchovlar `GOTOOLCHAIN=go1.27.4`). `slices` paketi Go 1.21'da
> qoʻshilgan; `for b.Loop()` Go 1.24'da.

Oldingi DSA darsi: [`dsa-b-01-group-anagrams`](../dsa-b-01-group-anagrams) (kanonik kalit, `[26]int`, Swiss table) ·
keyingi: `dsa-a-06` (invariant va binary search).
Kerakli Go darslari: [`gb-2-10-utf8-rune`](../gb-2-10-utf8-rune) (rune, `range` matn ustida, `ʻ` = 699),
[`gb-3-05-iterator`](../gb-3-05-iterator) (`slices` paketi), [`gb-5-04-join-group-null`](../gb-5-04-join-group-null)
(JOIN). Oʻlchash va tekshirish: [`dsa-a-02-two-sum`](../dsa-a-02-two-sum) (benchmark, `benchstat`, Two Sum map bilan),
[`dsa-a-03-contains-duplicate`](../dsa-a-03-contains-duplicate) (doubling, `bigo`),
[`dsa-a-07-longest-consecutive`](../dsa-a-07-longest-consecutive) (oracle, `stress`).

**Bu darsdan keyin:** saralangan slice'da ikki indeks bilan juft va uchliklarni topasiz va har qadamda bitta elementni
nega tashlash mumkinligini isbotlay olasiz. «Two pointers» — patternning nomi: ikki **int indeks**, GB-2.04 dagi
pointer (`*T`) emas.

**Bitta gʻoya:** saralangan slice'da ikki uchdagi qiymatlarni solishtirish qaysi uch javobda **boʻla olmasligini**
aytadi: yigʻindi kichik boʻlsa, chapdagi son eng katta qolgan son bilan ham yetmaydi; katta boʻlsa, oʻngdagi son eng
kichik qolgan son bilan ham oshadi. Teng boʻlmasa, bitta elementni tashlaydi; tenglikda javob qaytadi — koʻpi bilan n − 1 qadam.

## Masalalar (oʻz soʻzlarimiz bilan)

**Asl masalalar** (bepul): [LeetCode 125. Valid Palindrome](https://leetcode.com/problems/valid-palindrome/) ·
[LeetCode 167. Two Sum II - Input Array Is Sorted](https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/) ·
[LeetCode 15. 3Sum](https://leetcode.com/problems/3sum/). Imzolar asl masaladagidek.

- **125** `func isPalindrome(s string) bool`. Matndan harf va raqamlarni olib, katta-kichik harfni farqlamasak, u ikki
  tomondan bir xil oʻqiladimi? `"Qiziq, qiziq!"` → `true`, `"olma"` → `false`. Asl masalada matn faqat ASCII belgilardan,
  uzunligi 2·10⁵ gacha.
- **167** `func twoSum(numbers []int, target int) []int`. Narxlar (ming soʻmda) oʻsish tartibida, sovgʻa kartasi
  `target`; yigʻindisi aynan kartaga teng ikki narxning indekslari, **1 dan** sanab. `[2 3 5 7 9 12]`, `16` → `[4 5]`
  (7 + 9). Asl masalada javob aynan bitta, n ≤ 3·10⁴, qiymatlar −1000 … 1000, qoʻshimcha xotira oʻzgarmas (O(1)).
- **15** `func threeSum(nums []int) [][]int`. Ombordagi qoldiq oʻzgarishlari (kirim musbat, chiqim manfiy): yigʻindisi
  nol boʻlgan hamma uchliklar, indekslar har xil, bir xil uchlik bir marta, tartib istalgan.
  `[3 -1 -2 0 -1 1 2]` → `[[-2 -1 3] [-2 0 2] [-1 -1 2] [-1 0 1]]`. Asl masalada 3 ≤ n ≤ 3000, |x| ≤ 10⁵.

**Bizning kengaytmamiz (125):** oʻzbekcha matn **harflar** boʻyicha. `oʻ` va `gʻ` — bitta harf, lekin ikki rune
(`o` + `ʻ`, U+02BB, GB-2.10). `unicode.IsLetter('ʻ')` — `true` (U+02BB Unicode'da «modifier letter», toifa Lm), shuning
uchun rune darajasidagi `isPalindrome("koʻk")` — `false`: oynada `o` `ʻ` bilan solishtiriladi. `isPalindromeUz` avval
`cleanLetters` bilan `oʻ` → `ў`, `gʻ` → `ғ` (oʻzbek kirill yozuvidagi bittadan rune'li harflar, U+045E va U+0493)
qiladi; ikki indeksli `mirror` oʻzgarmaydi. Yigʻish faqat U+02BB bilan, tozalangan oxirgi element ustida ishlaydi:
probel yoki tinish belgisi olib tashlansa, avval ajratilgan belgilar ham tutashishi mumkin. **Chegara:** `sh`, `ch`, `ng` ham alifboda bitta harf, bu kengaytma ularni
hal qilmaydi: harflar sifatida `sh·o·sh` palindrom boʻlardi, kod esa `false` beradi. `oʻ` ni `o'` (ASCII apostrof) yoki
`o‘` (U+2018) bilan yozilsa, `cleanRunes` bu belgini **tashlab yuboradi** (u harf ham, raqam ham emas): `"o'o"` → `oo` →
`true`, `"oʻo"` → `false` — bir soʻz apostrofga qarab ikki xil javob oladi (testda shu xatti-harakat yozib qoʻyilgan).
`oʼ` (U+02BC, tutuq belgisi) esa harf sifatida qoladi. Haqiqiy tizimda kirishni avval bitta shaklga keltiring
(`'`, `‘`, `ʼ` → `ʻ`), keyin tekshiring.

### Qanday taniladi

- **Saralangan** (yoki saralasa boʻladigan) sonlar + **juft yoki uchlik yigʻindisi** berilgan → ikki uchdan ikki
  indeks. Saralanmagan boʻlsa va indekslar kerak boʻlsa (LeetCode 1) — map (DSA-A.02); saralash indekslarni buzadi.
- **n ≤ 3000** va uchliklar: uchta ichma-ich sikl n³/6 ≈ 4,5·10⁹ uchlik — bu mashinada **8,8 s**; saralash + ikki
  indeks n² — **12,7 ms** (oʻlchov quyida).
- **«Ikki tomondan bir xil»** (palindrom, teskari aylantirish) → ikki uchdan ichkariga.
- **«Joyida», saralangan, takror** → bir yoʻnalishda oʻqish va yozish indeksi (vazifa, `slices.Compact`).
- **O(1) qoʻshimcha xotira** talabi → map emas, indekslar.

| cheklov | yondashuv | bu darsda oʻlchangan |
|---|---|---|
| 3Sum, n ≤ 3000 | saralash + har `i` uchun ikki indeks (n²) | n = 3000, javobsiz kirish: 8,8 s → 12,7 ms (≈ 700×); n×2 → brute ×7,6–8,2, 2 indeks ×3,8–4,7 |
| Two Sum II, saralangan, n ≤ 3·10⁴, O(1) xotira | ikki uchdan ikki indeks | n = 3·10⁴, juft oxirida: 19,1 µs / 16 B vs map 482 µs / 1,18 MB (25×) |
| palindrom, ≤ 2·10⁵ belgi | ikki uchdan ichkariga | — (vaqt oʻlchanmadi) |

Shu qatorlar [`JADVAL.md`](JADVAL.md)'da: DSA-A.07 dan boshlangan umumiy jadvalning nusxasi + DSA-B.02 qatorlari.

## Papka

| Fayl | Nima |
|---|---|
| `palindrome.go` | 125: `cleanRunes` (`unicode.IsLetter/IsDigit/ToLower`), `mirror` (ikki indeks), `isPalindrome`; kengaytma: `joined`, `cleanLetters`, `isPalindromeUz`; oracle'lar `isPalindromeRev`, `isPalindromeUzRev` (teskari nusxa) |
| `twosum.go` | 167: `twoSum` (ikki indeks, javob 1 dan); `twoSumMap` (DSA-A.02 dagi map versiyasi, oʻlchov uchun) |
| `threesum.go` | 15: `threeSumBrute` (oracle, uchta `for`, `[3]int` kalitli map), `threeSum` (saralash + ikki indeks, takrorsiz) |
| `kirish.go` | oʻlchov kirishlari: `oddNums` (toq sonlar — javobsiz, natija yozish xarajatisiz), `pairAtEnd` (juft eng oxirida) |
| `main.go` | `go run . brute\|pointers <n0>` — 3Sum doubling jadvali (`bigo.Doubling`) |
| `bigo/`, `stress/` | DSA-A.03 dagi harness va DSA-A.07 dagi `stress.Check` (nusxa) |
| `dedup.go` | **vazifa** (LeetCode 26): hozir `len(nums)` qaytaradi |
| `water.go` | 🟡 ixtiyoriy (LeetCode 11): hozir `−1` |
| `tekshiruv_test.go` | yechimlar + vazifani tekshiradi (`go test .`); oʻzgartirmang |
| `bench_test.go` | `BenchmarkTwoSum`, `BenchmarkChegara` (faqat `-chegara` bilan); tekshiruvga kirmaydi |
| `olchov.sh` | hamma oʻlchov, 10 aylanish navbat bilan; `natija/` ga yozadi |
| `natija/` | xom natijalar (`twosum.txt`, `chegara.txt`, `doubling.txt`, `benchstat-*.txt`, `muhit.txt`, `pg.txt`, `ekran/`), `median.sh`, `juft.sh` |
| `_video/kok/`, `_video/harf/` | videodagi ishga tushirish: rune darajasidagi va harf darajasidagi palindrom |
| `_video/takror/`, `_video/uchlik/` | videodagi xato (takrorni tashlamaydigan `threeSum`) va tuzatilgani |
| `_video/pg/` | Postgres'da Merge Join rejasi (Chuqurroq) |
| `solution/` | javob: `dedup.go`, `water.go` (+ qolgan fayllar, oʻz `go.mod`'i bilan), alohida ishlaydi |

`_` bilan boshlangan papkalarni `go test ./...` va `go vet ./...` chetlab oʻtadi; ularni nomi bilan ishga tushiring.
`_video/*/main.go` dagi funksiyalar papka ildizidagilarning nusxasi (`_video/takror` — ataylab ikki blok olib tashlangan).

## Videodagi buyruqlar va natijalari

Mashina: Intel i5-12450H, go1.27.4 linux/amd64, `CGO_ENABLED=0`, `taskset -c 6` (bitta P-yadro). Oʻlchov paytida
video render navbati ishlab turgan edi (loadavg 4–5); shuning uchun har oʻlchov 10 marta, variantlar navbatma-navbat,
jadval va grafik — mediana. Sizda sonlar boshqa boʻladi; **nisbatlar** yaqin chiqishi kerak.

```
$ go run ./_video/kok
true false
$ go run ./_video/harf
true true
$ go test -run Palindrome .
ok  	dsa	0.003s
```

`"koʻk"` rune'lari: `k` (107), `o` (111), `ʻ` (699), `k` (107). Rune darajasida ikkinchi juft `o` ≠ `ʻ` → `false`;
harf darajasida `k · ў · k` → `true`.

```
$ benchstat -col /impl natija/twosum.txt
       │     map      │              pointers               │
       │    sec/op    │   sec/op     vs base                │
TwoSum   481.83µ ± 7%   19.14µ ± 6%  -96.03% (p=0.000 n=10)
…
$ grep -m 2 TwoSum natija/twosum.txt
BenchmarkTwoSum/impl=map         	    2403	    473043 ns/op	 1182224 B/op	     130 allocs/op
BenchmarkTwoSum/impl=pointers    	   65322	     18255 ns/op	      16 B/op	       1 allocs/op
```

```
$ go run ./_video/takror        # takrorni tashlamaydigan versiya
[-2 -1 3]
[-2 -1 3]
[-2 0 2]
[-1 -1 2]
[-1 0 1]
[-1 0 1]
$ go run ./_video/uchlik
[-2 -1 3]
[-2 0 2]
[-1 -1 2]
[-1 0 1]
$ go test -run ThreeSum .
ok  	dsa	0.010s
```

```
$ taskset -c 6 go run . brute 32           # bitta ishga tushirish (oʻzingiz sinash uchun)
$ taskset -c 6 go run . pointers 256
```

Videodagi grafik va jadval esa `olchov.sh` dan: u shu `main.go`ni bir marta `go build` qilib, binary'ni 10 aylanishda
`taskset -c 6` bilan ishga tushiradi (`-count 1` × 10, navbat bilan — bir martada `-count 10` emas, chunki fon yuklamasi
hamma variantga teng tushsin); grafikdagi har nuqta — 10 ta oʻlchov medianasi (`bash natija/median.sh`).
n = 4096 … 16 384 asl 3Sum chegarasidan tashqarida, faqat oʻlchov uchun. Javobsiz kirish eng koʻp ishni
isbotlamaydi: takrorlarni oʻtkazish ishni kamaytirishi mumkin.

Postgres (Chuqurroq; `cd _video/pg && docker compose up -d --wait && docker compose exec -T db psql -q -f /lab/bozor.sql`):

```
$ docker compose exec db psql -f /lab/merge.sql
SET
SET
                    QUERY PLAN
---------------------------------------------------
 Merge Join
   Merge Cond: (orders.id = order_items.order_id)
   ->  Index Only Scan using orders_pkey on orders
   ->  Sort
         Sort Key: order_items.order_id
         ->  Seq Scan on order_items
(6 rows)
```

`merge.sql` shu sessiyada Hash Join'ni oʻchiradi, Nested Loop tanlashni cheklaydi (`SET enable_hashjoin = off`,
`SET enable_nestloop = off`) — faqat uchinchi usulni koʻrish uchun; ishda bunday qilinmaydi. Oddiy holatda shu soʻrovga reja tuzuvchi Hash
Join tanlaydi (DSA-A.02). Merge Join ikki tomonni kalit boʻyicha saralangan tartibda oladi (`orders` — birlamchi kalit
indeksidan, `order_items` — `Sort`) va ikkalasini parallel yurib, barcha mos juftlarni chiqaradi, takror kalitlarda ham.
Oddiy `EXPLAIN` JOINʼni bajarmay, rejasini koʻrsatadi. `EXPLAIN` va indekslar —
GB-11.06. Toʻxtatish: `docker compose down -v`.

## Oʻlchovlar

Hammasi `bash olchov.sh 6` (10 aylanish; har aylanishda doubling × 2, `TwoSum`, `Chegara` bir martadan),
2026-12-01 14:49–14:56, `natija/muhit.txt`: loadavg oldin 5,4, aylanishlarda 4,1–5,0, keyin 4,9; render navbati `active`.

| daʼvo | fayl | natija (10 oʻlchov medianasi ± 95% ishonch oraligʻi) |
|---|---|---|
| 3Sum, n = 3000, javobsiz: uchta for vs saralash + 2 indeks | `benchstat-chegara.txt` | 8832,8 ms ± 4 % vs 12,71 ms ± 7 % (p = 0,000); juft nisbat 678 … 729× |
| brute: n×2 → ×8 (n³) | `doubling.txt` (`bash natija/median.sh`) | nisbatlar 7,57 (n = 64) … 8,22; n = 128 … 2048 da 8,00 … 8,22 |
| saralash + 2 indeks: n×2 → ×4 (n²) | `doubling.txt` | nisbatlar 4,67 (n = 512), 4,25 (1024), 3,77 … 4,07 (2048 … 16 384) |
| 167, n = 3·10⁴, juft oxirida: 2 indeks vs map | `benchstat-167.txt` | 19,14 µs ± 6 % vs 481,83 µs ± 7 %, −96 % (p = 0,000); juft nisbat 23,8 … 26,6×; 16 B / 1 ajratish vs 1 182 224 B / 130 ajratish |

Juft nisbatlar (har aylanishda A ÷ B): `bash natija/juft.sh TwoSum/impl=map TwoSum/impl=pointers`,
`bash natija/juft.sh Chegara/impl=brute Chegara/impl=pointers chegara.txt`.

Ish olib tashlanmaganini tekshirish: `go tool objdump -s 'BenchmarkTwoSum.func2$'` — `twoSum` inline qilingan, lekin
sikli (`twosum.go:8–14`) `b.Loop` ichida bajariladi; `BenchmarkChegara.func1` `dsa.threeSumBrute`ni `CALL` qiladi.
Kirishlar benchmark ichida tasodifiy yasaladi (konstanta emas).

## Qayerda yashaydi

- **Ikki uchdan:** [`slices.Reverse`, `src/slices/slices.go` L483–L487 (go1.27.4)](https://github.com/golang/go/blob/go1.27.4/src/slices/slices.go#L483-L487):
  `for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { s[i], s[j] = s[j], s[i] }` — `mirror` dagi `for` bilan aynan bir xil.
- **Bir yoʻnalishda, oʻqish va yozish:** [`slices.Compact`, L371–L390](https://github.com/golang/go/blob/go1.27.4/src/slices/slices.go#L371-L390):
  birinchi takrorgacha hech narsa yozmaydi, keyin `k2` oʻqiydi, `k` yozadi; oxirida `clear(s[k:])` eskirgan elementlarni
  nollaydi (GC uchun) va `s[:k]` qaytaradi. Vazifadagi pattern.
- **Postgres Merge Join:** [PostgreSQL 18: Planner/Optimizer](https://www.postgresql.org/docs/18/planner-optimizer.html)
  («each relation is sorted on the join attributes … the two relations are scanned in parallel»), `_video/pg/`,
  `natija/pg.txt` (PostgreSQL 18.7).

## Vazifa

[`TASK.md`](TASK.md): LeetCode 26 (Remove Duplicates from Sorted Array) — saralangan buyurtma ID'laridagi takrorlarni
joyida olib tashlash; 🟡 LeetCode 11 (Container With Most Water). `go test .` oʻtguncha. Javob: [`solution/`](solution/).

## Manbalar

- [pkg.go.dev: unicode](https://pkg.go.dev/unicode#IsLetter) (`IsLetter`, `IsDigit`, `ToLower`);
  Unicode: [U+02B0–U+02FF Spacing Modifier Letters](https://www.unicode.org/charts/PDF/U02B0.pdf) (U+02BB MODIFIER LETTER
  TURNED COMMA, toifa Lm), [U+0400–U+04FF Cyrillic](https://www.unicode.org/charts/PDF/U0400.pdf) (U+045E ў, U+0493 ғ).
- [`slices.Reverse`, `slices.Compact`, `slices.Clone`, `slices.Sort`](https://pkg.go.dev/slices) (go1.27.4 manbasi).
- Go spec: [Assignment statements](https://go.dev/ref/spec#Assignment_statements) (`i, j = i+1, j-1`: oʻng tomon avval
  toʻliq hisoblanadi, keyin yoziladi), [Switch statements](https://go.dev/ref/spec#Switch_statements).
- [PostgreSQL 18: Planner/Optimizer](https://www.postgresql.org/docs/18/planner-optimizer.html),
  [enable_hashjoin, enable_nestloop](https://www.postgresql.org/docs/18/runtime-config-query.html).
- benchstat: `golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`.
