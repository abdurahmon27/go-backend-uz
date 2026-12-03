# Vazifa · DSA-A.06: oʻz `sort.Search`ingiz va narxning birinchi/oxirgi oʻrni

Ikki qism, ikkalasi `searchrange.go` faylida. `search.go`, `oracle.go`, `main.go`, `stress/` va `tekshiruv_test.go`ni
oʻzgartirmang.

## 1. `firstTrue(n int, f func(int) bool) int`

`n` manfiy emas. Videodagi `sort.Search`ni oʻzingiz yozing: `[0, n)` oraligʻida `f(i)` rost boʻladigan **eng kichik**
`i`; hech qayerda rost boʻlmasa, `n`. `f` oraliq boshida `false`, keyin `true`: `false … false true … true`.

| `n` | `f(x)` | javob |
|---|---|---|
| `10` | `x >= 3` | `3` |
| `10` | hech qachon rost emas | `10` |
| `0` | — | `0` (`f` umuman chaqirilmaydi) |
| `math.MaxInt` | `x >= 7·10¹⁸` | `7000000000000000000` |

Talablar (test tekshiradi): `f` faqat `0 ≤ i < n` uchun chaqiriladi; `n > 0` da koʻpi bilan `⌊log₂ n⌋ + 1` marta,
`n = 0` da umuman chaqirilmaydi
(`n = 2²⁰` da 21, `n = math.MaxInt` da 63). Bu vaqt emas, sanoq: test har chaqiruvni sanaydi. Chiziqli sikl ham,
oʻrtani `(i+j)/2` bilan hisoblash ham (videodagi `toshish`) shu yerda yiqiladi.

## 2. LeetCode 34: `searchRange(nums []int, target int) []int`

Asl masala: [LeetCode 34. Find First and Last Position of Element in Sorted Array](https://leetcode.com/problems/find-first-and-last-position-of-element-in-sorted-array/) (bepul).
Quyida — bizning soʻzlarimiz va bizning misollarimiz.

Mahsulot narxlari (soʻmda) kamaymaydigan tartibda, bir xil narx bir necha marta uchraydi. Berilgan narx **birinchi** va
**oxirgi** marta qaysi indeksda? `[birinchi, oxirgi]`; narx yoʻq boʻlsa, `[-1 -1]`.

| `nums` | `target` | javob |
|---|---|---|
| `[1200 1500 1500 1500 2000 3500]` | `1500` | `[1 3]` |
| `[1200 1500 1500 1500 2000 3500]` | `3500` | `[5 5]` |
| `[7 7 7 7]` | `7` | `[0 3]` |
| `[7 7 7 7]` | `8` | `[-1 -1]` |

Asl masalada `0 ≤ len(nums) ≤ 10⁵`, qiymatlar `−10⁹ … 10⁹` va O(log n) vaqt talab qilinadi (havoladan oʻqing).
**Bizning kengaytmamiz** (asl masalada yoʻq): `[1 math.MaxInt math.MaxInt]`, `target = math.MaxInt` → `[1 2]`.

## Tekshirish (shu papkada)

```bash
go test -timeout 10s .
```

`ok` boʻlguncha ishlang. `-timeout 10s`: sikl tugamasa, test 10 soniyada `panic: test timed out after 10s` bilan
toʻxtaydi (oddiy `go test` 10 daqiqa kutadi); `running tests:` ostida qaysi test osilib qolgani yoziladi. Test tekshiradi:

1. `firstTrue`: misollar, `f` qayerda chaqirilgani va necha marta chaqirilgani;
2. `searchRange`: misollar, chekka holatlar (boʻsh, bitta element, hammasi bir xil, manfiy narx) va bizning kengaytma;
3. `stress.Check` (DSA-A.07) qatʼiy seed'li 2000 ta tasodifiy saralangan kirishda (`−3 … 3`, takrorlar koʻp)
   `searchRange`ni oracle bilan solishtiradi: `oracle.go`dagi `searchRangeLinear` hamma elementni koʻradi.

Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaFirstTrue (0.00s)
    tekshiruv_test.go:121: firstTrue(10, x >= 3) = 10, 3 kutilgan (oʻrtada)
    …
--- FAIL: TestVazifaSearchRange (0.00s)
    tekshiruv_test.go:155: searchRange([1200 1500 1500 1500 2000 3500], 1500) = [-1 -1], [1 3] kutilgan (1500 uch marta: 1, 2, 3-indekslarda)
    …
--- FAIL: TestVazifaSearchRangeStress (0.00s)
    tekshiruv_test.go:165: seed 34, 7-urinish: kirish {[-2 -2 -2 -1 -1 0 0 1 3] 1}: javob [-1 -1], oracle [7 7]
FAIL
```

## Maslahatlar

- `firstTrue`: avval invariantni izoh qilib yozing (videodagi `sort.Search` izohlari). Undan sikl sharti, ikki
  yangilanish va natija chiqadi.
- `searchRange`: birinchi indeks — «birinchi `nums[i] >= target`». Oxirgi indeks uchun qaysi shartning birinchi rost
  joyini qidirish kerakligini oʻylang; javob undan bitta chapda.
- `[1 math.MaxInt math.MaxInt]` da xato chiqsa: `target+1` toshib ketmayaptimi (GB-1.03)?

Javob: [`solution/searchrange.go`](solution/searchrange.go). Javobni tekshirish: `(cd solution && go test ./...)`
(`solution/` oʻz `go.mod`'i bilan alohida ishlaydi).
