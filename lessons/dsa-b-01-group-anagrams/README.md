# DSA-B.01 · Hash va Go map ichida: Group Anagrams, Swiss table va `[26]int` kalit

Kurs: **DSA + LeetCode (Go'da)** · dars 5 · video: YouTube'dagi "Golang DSA #5" (kanaldagi "DSA + LeetCode" playlist'i) ·
yozma dars: [haywan.uz/lab/youtube/dsa#dsa-b-01](https://haywan.uz/lab/youtube/dsa#dsa-b-01)

> **Go versiyasi.** Go 1.27 (`go.mod`: `go 1.27`; oʻlchovlar `GOTOOLCHAIN=go1.27.4`). Swiss table asosidagi map
> Go 1.24'da, `maps`/`slices` paketlari Go 1.21'da, `maps.Values` va `slices.Collect` Go 1.23'da qoʻshilgan.

Oldingi DSA darsi: [`dsa-a-07-longest-consecutive`](../dsa-a-07-longest-consecutive) (cheklovdan yondashuvgacha, oracle,
`stress` paketi) · keyingi: `dsa-b-02` (two pointers: Valid Palindrome, Two Sum II, 3Sum).
Kerakli Go darslari: [`gb-2-02-map-qidirish`](../gb-2-02-map-qidirish) (map, `count[name]++`, tasodifiy tartib,
`slices.Sort`), [`gb-2-10-utf8-rune`](../gb-2-10-utf8-rune) (rune, `[]rune(s)`, `ʻ` = 699),
[`gb-3-04-generics`](../gb-3-04-generics) (`comparable`), [`gb-3-05-iterator`](../gb-3-05-iterator) (`maps.Keys`,
`slices.Collect`). Oʻlchash: [`dsa-a-02-two-sum`](../dsa-a-02-two-sum) (benchmark, `benchstat`),
[`dsa-a-03-contains-duplicate`](../dsa-a-03-contains-duplicate) (doubling, `bigo`).

**Bu darsdan keyin:** teng narsalarni bitta **kanonik kalit** bilan map'da guruhlaysiz va kalit turini oʻlchab
tanlaysiz: map kaliti `comparable` boʻlishi shart (`map[rune]int` — yoʻq, `string` va massiv — ha); kichik va zich
oraliqdagi kalitlar uchun massiv (`[26]int`) map'dan oʻn barobardan ham tez; Go map'i ichida Swiss table bor.

## Masalalar (oʻz soʻzlarimiz bilan)

**Asl masalalar** (bepul): [LeetCode 242. Valid Anagram](https://leetcode.com/problems/valid-anagram/) ·
[LeetCode 49. Group Anagrams](https://leetcode.com/problems/group-anagrams/). Imzolar asl masaladagidek:
`func isAnagram(s string, t string) bool`, `func groupAnagrams(strs []string) [][]string`.

- **242.** `t` soʻzi `s`ning harflaridan tuzilganmi, har harf aynan shuncha marta? `("sut", "tus")` → `true`,
  `("non", "nok")` → `false` (`n` ikki marta kerak).
- **49.** Soʻzlar roʻyxatini shunday (anagram) guruhlarga ajrating; guruhlar va ichidagi tartib istalgan.
  `["sut" "nok" "mol" "kon" "tus" "non" "lom"]` → `[[sut tus] [nok kon] [mol lom] [non]]`.

Asl masalalarda faqat kichik lotin harflari; 49 da soʻzlar 10⁴ tagacha, har biri 100 harfgacha; 242 da uzunlik
5·10⁴ gacha (shartlarni havoladan oʻqing). **Bizning kengaytmamiz:** oʻzbekcha soʻzlar (`gʻoz` ↔ `zogʻ`). 242 ning
asl sahifasidagi qoʻshimcha savol ham Unicode haqida.

### Qanday taniladi

- Savol: **teng narsalarni yigʻish** (bir xil harfli soʻzlar, bir xil mahsulot, bir xil foydalanuvchi) → har
  elementdan **kalit** hisoblang: teng elementlarda u bir xil chiqsin. Map bir xil kalitni bitta joyga olib boradi:
  bitta oʻtish.
- n ≤ 10⁴: har soʻzni har guruh bilan solishtirish eng yomon holatda n(n−1)/2 ≈ 5·10⁷ juft. Bu mashinada n = 10⁴ da
  **14 s**, kalit bilan **6 ms** (oʻlchov quyida).
- Kalit **comparable** boʻlishi shart (`==`): `string`, son, massiv, struct — ha; slice, map, funksiya — yoʻq.
- Kalitlar kichik va zich oraliqda (`a … z` → 0 … 25) → map oʻrniga massiv: hash yoʻq, ajratish yoʻq.

| cheklov | yondashuv | bu darsda oʻlchangan |
|---|---|---|
| «teng narsalarni guruhlash», n ≤ 10⁴ … 10⁶ | kanonik kalit + map (nazariya: O(n·L log L) saralangan rune'lar, O(n·L) `[26]int`; L = 8 da oʻlchangan, n boʻyicha nisbat 2,1–2,4) | n = 10⁴: brute 14,1 s, kalit 6,0 ms |
| kalitlar kichik zich oraliqda (26 harf) | sanoq massivi `[26]int` | 242, 10⁴ harf: map 275 µs, massiv 21,9 µs (12,5×) |
| matnda istalgan Unicode belgi | `map[rune]int` yoki saralangan rune kaliti | `[26]int` oʻzbekcha `ʻ` da panic |

Shu qatorlar [`JADVAL.md`](JADVAL.md)'da: DSA-A.07 dan boshlangan umumiy jadvalning nusxasi + DSA-B.01 qatorlari.

## Papka

| Fayl | Nima |
|---|---|
| `anagram.go` | oracle: `letters` + `isAnagram` (`map[rune]int`, `maps.Equal`), `findGroup` + `groupBrute` (O(n²)); kalit bilan: `groupAnagrams` (saralangan rune'lar), `groupAnagrams26` (`[26]int`), `isAnagram26` |
| `kirish.go` | oʻlchov kirishlari: `distinctWords` (anagramsiz — eng yomon holat), `anagramWords` (n/4 guruh) |
| `main.go` | `go run . brute\|string\|arr26 <n0>` — doubling jadvali (`bigo.Doubling`) |
| `bigo/` | DSA-A.03 dagi harness (nusxa) |
| `stress/` | DSA-A.07 dagi `stress.Check` (nusxa) |
| `ransom.go` | **vazifa** (LeetCode 383): hozir har doim `false` |
| `tekshiruv_test.go` | yechimlar + vazifani tekshiradi (`go test .`); oʻzgartirmang |
| `bench_test.go` | `BenchmarkIsAnagram`, `BenchmarkGroup`, `BenchmarkChegara`; tekshiruvga kirmaydi |
| `olchov.sh` | hamma oʻlchov, 10 aylanish navbat bilan; `natija/` ga yozadi |
| `natija/` | xom natijalar (`bench.txt`, `doubling.txt`, `chegara.txt`, `benchstat-*.txt`, `muhit.txt`, `ekran/`) va `median.sh` |
| `_video/mapkalit/` | videodagi xato: `map[rune]int` kalit — kompilyatsiya xatosi |
| `_video/panic/` | videodagi xato: `[26]int` kalit oʻzbekcha harfda — panic |
| `_video/guruh/` | videodagi ishga tushirish: `groupAnagrams` misollarda (guruhlar tartibi har safar boshqacha) |
| `_video/pg/` | Postgres'da `GROUP BY` rejasi (HashAggregate) |
| `solution/` | javob: `ransom.go` (+ qolgan fayllar, oʻz `go.mod`'i bilan), alohida ishlaydi: `cd solution && go test ./...` |

`_` bilan boshlangan papkalarni `go test ./...` va `go vet ./...` chetlab oʻtadi; ularni nomi bilan ishga tushiring.

## Videodagi buyruqlar va natijalari

Mashina: Intel i5-12450H, go1.27.4 linux/amd64, `CGO_ENABLED=0`, `taskset -c 2` (bitta P-yadro). Oʻlchov paytida
video render navbati ishlab turgan edi (loadavg 15 → 18–20); shuning uchun har oʻlchov 10 marta, variantlar
navbatma-navbat, jadval va grafiklar — mediana. Sizda sonlar boshqa boʻladi; **nisbatlar** yaqin chiqishi kerak.

```
$ taskset -c 2 go run . brute 64
       n         ms  nisbat
      64      0.513       -
     128      1.957    3.82
     256      8.474    4.33
     512     34.146    4.03
    1024    137.910    4.04
    2048    536.815    3.89
    4096   2166.494    4.04
```

```
$ go run ./_video/mapkalit
# dsa/_video/mapkalit
_video/mapkalit/main.go:8:16: invalid map key type map[rune]int
```

```
$ go run ./_video/panic
panic: runtime error: index out of range [602] with length 26

goroutine 1 [running]:
…
exit status 2
```

`ʻ` (U+02BB) = 699; 699 − `'a'` (97) = 602; massivda 26 katak. Katta harf yoki probel esa manfiy indeks beradi
(`'A'` − `'a'` = −32): `[26]int` faqat `a … z` uchun.

```
$ go run ./_video/guruh        # ikki ishga tushirish (natija/ekran/guruh.txt)
[[mol lom] [non] [sut tus] [nok kon]]
[[oʻrik] [gʻoz zogʻ]]
$ go run ./_video/guruh
[[sut tus] [nok kon] [mol lom] [non]]
[[gʻoz zogʻ] [oʻrik]]
```

Guruhlar map'dan keladi: tartib har safar boshqacha boʻlishi mumkin (GB-2.02). Shuning uchun `tekshiruv_test.go`
guruhlarni saralab (`normalize`) solishtiradi — tartibga tayangan test bir kuni yiqiladi.

```
$ benchstat -col /impl natija/anagram.txt
          │     map      │                 arr                 │
          │    sec/op    │   sec/op     vs base                │
IsAnagram   274.97µ ± 6%   21.92µ ± 9%  -92.03% (p=0.000 n=10)
…
          │    map     │                arr                 │
          │ allocs/op  │ allocs/op  vs base                 │
IsAnagram   10.00 ± 0%   0.00 ± 0%  -100.00% (p=0.000 n=10)
```

```
$ benchstat -col /impl natija/group.txt
      │   string    │                arr26                │
      │   sec/op    │   sec/op     vs base                │
Group   4.037m ± 5%   2.496m ± 7%  -38.18% (p=0.000 n=10)
…
      │   string    │                arr26                │
      │  allocs/op  │  allocs/op   vs base                │
Group   17.54k ± 0%   10.04k ± 0%  -42.75% (p=0.000 n=10)
```

## Oʻlchovlar

Hammasi `bash olchov.sh 2` (10 aylanish; har aylanishda doubling × 3, `IsAnagram|Group`, `Chegara` bir martadan),
2026-12-01, `natija/muhit.txt`: loadavg oldin 14,8, aylanishlarda 14,9–20,1, keyin 18,4; render navbati `active`.

| daʼvo | fayl | natija (10 oʻlchov medianasi ± benchstat tarqalishi) |
|---|---|---|
| `groupBrute` anagramsiz kirishda O(n²): n×2 → vaqt ×4 | `doubling.txt` (`bash natija/median.sh`) | nisbatlar 3,90 … 4,02 (n = 128 … 4096) |
| `groupAnagrams` (saralangan rune kaliti): n×2 → ikkidan sal koʻp | `doubling.txt` | nisbatlar 2,07 … 2,39 (n = 2048 … 65 536); 65 536 soʻz — 59,6 ms |
| `groupAnagrams26`: n×2 → ikkidan sal koʻp | `doubling.txt` | nisbatlar 2,15 … 2,58 |
| n = 10⁴ (asl chegara), anagramsiz: brute vs kalit | `benchstat-chegara.txt` | 14,08 s ± 3 % vs 5,97 ms ± 6 % (≈ 2360×) |
| 242, 10⁴ harf: `[26]int` vs `map[rune]int` | `benchstat-242.txt` | 21,92 µs ± 9 % vs 274,97 µs ± 6 %, −92 % (p = 0,000); juft nisbat 11,4 … 13,3×; allocs 0 vs 10 |
| 49, 10⁴ soʻz, 2500 guruh: `[26]int` vs string kalit | `benchstat-49.txt` | 2,496 ms ± 7 % vs 4,037 ms ± 5 %, −38 %; juft nisbat 1,50 … 1,92×; allocs 10 043 vs 17 543 |
| Chuqurroq: `[26]uint8` vs `[26]int` kalit | `benchstat-kalit.txt` | 1,839 ms ± 4 % vs 2,496 ms ± 7 %, −26 %; allocs 7 543 vs 10 043 (−2500 = guruhlar soni) |

Juft nisbatlar (har aylanishda A ÷ B): `bash natija/juft.sh IsAnagram/impl=map IsAnagram/impl=arr` va hokazo.

Ajratishlar sanogʻi (deterministik): string kalit — 10 000 (har soʻzga yangi kalit string; 8 rune'lik `[]rune(s)`
stack'da qoladi) + 7 500 (2500 guruh slice'i 1 → 2 → 4 oʻsadi) + 43 (map oʻsishi va `slices.Collect` natijasi);
`[26]int` — 2 500 (har yangi kalit alohida xotirada, chunki 208 B > 128 B) + 7 500 + 43; `[26]uint8` — 7 500 + 43.

## Qayerda yashaydi

- **Go map — Swiss table** (Go 1.24 dan): [`src/internal/runtime/maps/map.go` L22–L29 (go1.27.4)](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/map.go#L22-L29):
  slot = bitta kalit/qiymat joyi; group = 8 slot + control word; control word — 8 bayt, har slotga bitta bayt
  (boʻsh / oʻchirilgan / band, band boʻlsa hash'ning pastki 7 biti H2); H1 — yuqori 57 bit. Qidiruv:
  [L37–L72](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/map.go#L37-L72) (H1 boshlangʻich
  guruhni tanlaydi, 8 ta H2 bitta amalda solishtiriladi, mos slotda kalit `==` bilan tekshiriladi, kvadratik probing);
  kodning oʻzi: [`table.go` L165–L215 `getWithKey`](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/table.go#L165-L215),
  [`group.go` L153 `matchH2`](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/group.go#L153-L176).
  Katta map bir nechta jadvalga boʻlinadi (directory, L30–L35, L104–L111): hash'ning yuqori bitlari avval jadvalni
  tanlaydi — videoda bitta jadval ichidagi qidiruv koʻrsatilgan.
  Har map'ning tasodifiy seed'i: [L220–L221](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/map.go#L220-L221),
  [L696–L699](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/map.go#L696-L699).
  Hikoya: Go blog [Faster Go maps with Swiss Tables](https://go.dev/blog/swisstable) (2025).
- **128 baytdan katta kalit** slotda emas, alohida xotirada: [`src/internal/abi/map.go` L20–L22](https://github.com/golang/go/blob/go1.27.4/src/internal/abi/map.go#L20-L22)
  (`MapMaxKeyBytes = 128`, «instead of mallocing per element»); kiritishda yangi kalit uchun xotira:
  [`table.go` L338–L342](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/table.go#L338-L342)
  (`newobject(typ.Key)`); qidiruvda kalit pointer orqali oʻqiladi: [L204–L206](https://github.com/golang/go/blob/go1.27.4/src/internal/runtime/maps/table.go#L204-L206).
- **Postgres `GROUP BY`** ham kanonik kalit + hash jadval bilan bajarilishi mumkin («hashed aggregation»,
  [`enable_hashagg`](https://www.postgresql.org/docs/18/runtime-config-query.html#GUC-ENABLE-HASHAGG)): `_video/pg/`
  (bozor jadvallari, GB-5), `natija/pg.txt`: `HashAggregate`, `Group Key: product_id` (PostgreSQL 18.7). Reja tuzuvchi
  boshqa holatda saralab guruhlashni (GroupAggregate) tanlashi mumkin. `EXPLAIN` — GB-11.06.

## Vazifa

[`TASK.md`](TASK.md): LeetCode 383 (Ransom Note) — peshtaxta yozuvini harf plitalaridan yigʻish, oʻzbekcha harflar
bilan. `go test .` oʻtguncha. Javob: [`solution/ransom.go`](solution/ransom.go).

## Manbalar

- Go spec: [Map types](https://go.dev/ref/spec#Map_types) (kalit turi uchun `==` va `!=` toʻliq aniqlangan boʻlishi
  shart), [Comparison operators](https://go.dev/ref/spec#Comparison_operators) (massivlar: hamma elementlari teng
  boʻlsa teng), [Array types](https://go.dev/ref/spec#Array_types) (uzunlik — turning qismi).
- [`maps.Equal`](https://pkg.go.dev/maps#Equal), [`maps.Values`](https://pkg.go.dev/maps#Values),
  [`slices.Collect`](https://pkg.go.dev/slices#Collect), [`slices.Sort`](https://pkg.go.dev/slices#Sort).
- [Go 1.24 release notes](https://go.dev/doc/go1.24) (map — Swiss Tables asosida).
- [PostgreSQL 18: enable_hashagg](https://www.postgresql.org/docs/18/runtime-config-query.html#GUC-ENABLE-HASHAGG).
- benchstat: `golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c`.
