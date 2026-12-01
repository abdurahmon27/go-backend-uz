# Vazifa · DSA-A.03: `containsNearbyDuplicate` — yaqin takror

Asl masala: [LeetCode 219. Contains Duplicate II](https://leetcode.com/problems/contains-duplicate-ii/) (bepul).
Quyida — bizning soʻzlarimiz va bizning misollarimiz.

**Masala.** `nums` — buyurtmalardagi mahsulot ID'lari, kelgan tartibida. Bir xil ID ikki marta uchragan va ikki
uchrash orasidagi masofa **koʻpi bilan `k`** boʻlgan joy bormi? Ikki xil indeksdagi bir xil ID'lar orasida
`k` qadamdan uzoq boʻlmagan juftlik topilsa `true`, aks holda `false`.

| `nums` | `k` | javob | nega |
|---|---|---|---|
| `[7 3 9 7]` | 3 | `true` | 7 lar 0- va 3-indeksda, masofa 3, `k` = 3 ham kiradi |
| `[7 3 9 7]` | 2 | `false` | masofa 3 > 2 |
| `[4 1 4 4]` | 1 | `true` | 2- va 3-indeksdagi 4 lar yonma-yon |
| `[5 5]` | 0 | `false` | ikki xil indeks orasidagi masofa kamida 1 |
| `[9 1 2 3 4 5 6 7 8 10 11 12 9]` | 12 | `true` | masofa 12 = `k`: katta `k`'ni ham qisqartirmang |

Asl masalada `n` ≤ 10⁵ va `k` ≤ 10⁵ (shartni havoladan oʻqing): har juftlikni solishtirish yana
n²/2 ≈ 5·10⁹ solishtirish boʻladi.

**Nima qilish kerak** (`nearby.go`, `VAZIFA` deb belgilangan funksiya)

`containsNearbyDuplicate(nums []int, k int) bool`ni yozing. Hozir u har doim `false` qaytaradi. Videodagi
`containsDuplicate` (map yechimi) bilan bir xil gʻoya, bitta farq bilan: map'da ID'ning **koʻrilganini** emas,
**oxirgi marta qaysi indeksda** koʻringanini saqlang. Har element bitta qidiruv va bitta yozuv: oʻrtacha O(n),
`k` qanchalik katta boʻlmasin.

`dup.go`, `main.go`, `bigo/` va `tekshiruv_test.go`ni oʻzgartirmang.

**Tekshirish** (shu papkada):

```bash
go test .
```

`ok` boʻlguncha ishlang. Test ikki narsani tekshiradi: yuqoridagi misollar va chekka holatlar (bitta element,
`k` = 0, manfiy ID); keyin qatʼiy seed'li 2000 ta tasodifiy kirishda (uzunligi 200 gacha, `k` 80 gacha) sizning javobingizni sekin, lekin toʻgʻri
`nearbyBrute` (har `i` uchun keyingi `k` ta elementni solishtiradi) bilan solishtiradi. Vaqt oʻlchanmaydi.
Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaNearbyMisollar (0.00s)
    tekshiruv_test.go:103: containsNearbyDuplicate([7 3 9 7], k=3) = false, true kutilgan: 7 lar 0- va 3-indeksda, masofa 3 = k: «koʻpi bilan k» — 3 ham kiradi
    …
--- FAIL: TestVazifaNearbyOracle (0.00s)
    …
FAIL
```

**Maslahatlar**

- `last := make(map[int]int)`: kalit — ID, qiymat — indeks. Comma ok (`j, ok := last[id]`) «hali koʻrilmagan» va
  «0-indeksda koʻrilgan»ni ajratadi (GB-2.02).
- `[4 1 4 4]`, `k = 1` yiqilsa: indeksni faqat birinchi marta yozyapsiz. Har safar yangilang: eski indeks
  yangisidan uzoqroq, u hech qachon yaxshiroq javob bermaydi.
- `[7 3 9 7]`, `k = 3` yiqilsa: `<` oʻrniga `<=` kerak («koʻpi bilan k»).

Javob: [`solution/nearby.go`](solution/nearby.go). Javobni tekshirish: `(cd solution && go test ./...)` (`solution/` oʻz `go.mod`'i bilan alohida ishlaydi).
