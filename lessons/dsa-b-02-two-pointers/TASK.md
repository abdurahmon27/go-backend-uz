# Vazifa · DSA-B.02: `removeDuplicates` — saralangan ID'lardagi takrorlarni joyida olib tashlash

Asl masala: [LeetCode 26. Remove Duplicates from Sorted Array](https://leetcode.com/problems/remove-duplicates-from-sorted-array/) (bepul).
Quyida — bizning soʻzlarimiz va bizning misollarimiz.

**Masala.** Kun davomida kelgan buyurtma ID'lari saralangan (kamaymaydigan tartibda), lekin baʼzi soʻrovlar ikki marta
kelgan: takrorlar bor. Takrorlarni **joyida** — yangi slice ochmasdan — olib tashlang: `nums`ning birinchi `k` ta
elementi har ID bir martadan, oʻsha tartibda boʻlsin; `k`ni qaytaring. `k`dan keyingi elementlar ahamiyatsiz.

| `nums` | `k` | birinchi `k` element |
|---|---|---|
| `[101 101 102 105 105 105 107]` | `4` | `[101 102 105 107]` |
| `[7 7 7 7]` | `1` | `[7]` |
| `[-3 -3 0 2 2]` | `3` | `[-3 0 2]` |
| `[1 2 3]` | `3` | `[1 2 3]` (takror yoʻq) |
| `[]` | `0` | `[]` |

Asl masalada `1 ≤ len(nums) ≤ 3·10⁴`, qiymatlar `−100 … 100`, saralangan (shartni havoladan oʻqing). Biz boʻsh
slice'ni ham tekshiramiz (`k = 0`).

**Nima qilish kerak** (`dedup.go`)

`removeDuplicates(nums []int) int`ni yozing. Hozir u hech narsa qilmaydi: `len(nums)` qaytaradi. Videodagi
`slices.Compact` gʻoyasi: ikki indeks **bir yoʻnalishda** — biri oʻqiydi, biri yozadi. Maqsad — bitta oʻtish va
qoʻshimcha xotirasiz: O(n) vaqt, O(1) xotira.

`palindrome.go`, `twosum.go`, `threesum.go`, `kirish.go`, `main.go`, `bigo/`, `stress/` va `tekshiruv_test.go`ni
oʻzgartirmang.

**Tekshirish** (shu papkada):

```bash
go test .
```

`ok` boʻlguncha ishlang. Test uch narsani tekshiradi:

1. yuqoridagi misollar va chekka holatlar (boʻsh, bitta element, hammasi bir xil, manfiy ID);
2. `stress.Check` (DSA-A.07) qatʼiy seed'li 2000 ta tasodifiy saralangan kirishda (`−3 … 3`, takrorlar koʻp) sizning
   javobingizni oracle bilan solishtiradi (oracle har yangi qiymatni yangi slice'ga qoʻshadi: toʻgʻriligi koʻrinib
   turadi, lekin joyida emas);
3. **joyida**: `testing.AllocsPerRun` 1000 elementli slice'da `removeDuplicates` bir chaqiruvga oʻrtacha nechta xotira ajratganini sanaydi,
   `0` boʻlishi kerak. Bu vaqt emas, sanoq: natija har safar bir xil.

Vaqt oʻlchanmaydi. Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaRemoveDuplicates (0.00s)
    tekshiruv_test.go:234: removeDuplicates([101 101 102 105 105 105 107]): k = 7, birinchi k element [101 101 102 105 105 105 107]; k = 4 va [101 102 105 107] kutilgan (takrorlar: 101 ikki, 105 uch marta)
    …
--- FAIL: TestVazifaRemoveDuplicatesStress (0.00s)
    tekshiruv_test.go:246: seed 26, 1-urinish: kirish [-1 -1 3]: javob [-1 -1 3], oracle [-1 3]
FAIL
```

**Maslahatlar**

- Ikki indeks: `r` har elementni oʻqiydi, `w` — keyingi yangi qiymat yoziladigan joy. `nums[0]` har doim qoladi.
- Saralangan slice'da takror faqat **oxirgi yozilgan** qiymat bilan bir xil boʻlishi mumkin: `nums[r]`ni `nums[w-1]` bilan
  solishtiring. `nums[r-1]` bilan solishtirish ham toʻgʻri (`slices.Compact` shunday qiladi): `w < r` boʻlgani uchun
  `nums[r-1]` hali ustidan yozilmagan.
- `[1 2 3]` da `k = 2` chiqsa: sikl chegarasini tekshiring (`r < len(nums)`). Boʻsh slice'da `k = 1` chiqsa yoki panic
  boʻlsa: `len(nums) == 0` holatini alohida, `0` bilan qaytaring (`w := 1` boʻsh slice uchun notoʻgʻri).
- `slices.Compact` aynan shuni qiladi (videoda manbasi bor): `return len(slices.Compact(nums))` ham testdan oʻtadi.
  Vazifaning maqsadi — ikki indeksni oʻzingiz yozish; keyin standart kutubxonadagisi bilan solishtiring.

## 🟡 Ixtiyoriy: `maxArea` (LeetCode 11)

Asl masala: [LeetCode 11. Container With Most Water](https://leetcode.com/problems/container-with-most-water/) (bepul).
`height[i]` — `i`-ustun balandligi. Ikki ustun va ular orasidagi masofa toʻrtburchak hosil qiladi: yuzasi
`min(height[i], height[j]) × (j − i)`. Eng katta yuzani qaytaring. Misol: `[3 9 4 8 2 6]` → `24` (9 va 6: 6 × 4).

`water.go`dagi `maxArea` hozir `−1` qaytaradi va `TestQoshimchaMaxArea` oʻtkazib yuboriladi (`SKIP`). Yozganingizdan
keyin test misolni va 2000 ta tasodifiy kirishni sekin `maxAreaBrute` (hamma juftlar) bilan solishtiradi. Maqsad: ikki
uchdan ikki indeks, O(n). Maslahat: qaysi ustunni ichkariga surish kerak — balandmi yoki pastmi? Pastini surmasangiz,
u bilan qolgan har qanday juft torroq va undan baland boʻlmaydi.

Javob: [`solution/dedup.go`](solution/dedup.go), [`solution/water.go`](solution/water.go). Javobni tekshirish:
`(cd solution && go test ./...)` (`solution/` oʻz `go.mod`'i bilan alohida ishlaydi).
