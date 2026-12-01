# Vazifa: DSA-A.02 — bir xil mahsulotli buyurtma juftlari (LeetCode 1512)

**Asl masala:** [LeetCode 1512. Number of Good Pairs](https://leetcode.com/problems/number-of-good-pairs/)
(bu yerda oʻz soʻzlarimiz bilan; funksiya imzosi asl masaladagidek, yechimni u yerda ham tekshirsa boʻladi).

## Masala

bozor kunlik buyurtmalar roʻyxatini oladi: `nums[i]` — `i`-buyurtmadagi mahsulot ID'si. Bir xil mahsulotga
tegishli ikki buyurtma (biri roʻyxatda oldinroq, biri keyinroq) bitta juft hisoblanadi. Shunday juftlar nechta?

Misol: `[7 3 7 7 3 5]` → `4`. Mahsulot `7` uch buyurtmada (0, 2, 3): juftlar (0,2), (0,3), (2,3) — uchta;
mahsulot `3` ikkita buyurtmada (1, 4) — bitta; `5` — juftsiz. Jami toʻrt.

## Nima qilasiz

1. `goodpairs.go`'dagi `numIdenticalPairs` hozir ichma-ich sikl bilan har juftni solishtiradi (n ta buyurtmada
   n·(n−1)/2 juft). Uni **bitta oʻtishga** qayta yozing: roʻyxatdan bir marta oʻting, sikl ichida sikl boʻlmasin.
2. 🟡 Ixtiyoriy: `bench_test.go`'ga `BenchmarkGoodPairs` qoʻshing (`for b.Loop() { … }`), ikki variantni
   `-count 10` bilan oʻlchab, `benchstat` bilan solishtiring. Test faqat benchmark borligi va `b.Loop` siklini tekshiradi.

## Tekshirish

```bash
go test .
```

Hozir `FAIL`: `TestGoodPairsBirOtish` funksiyada sikl ichida sikl borligini va map ishlatilmaganini aytadi
(bu test kod shaklini tekshiradi — sikl ichida sikl, `goto`, sikl ichida `slices`/`sort`/`strings` chaqiruvi yoʻq,
map bor; vaqtni emas). Toʻgʻrilik testlari
(misollar va 2000 ta tasodifiy roʻyxatda sekin yechim bilan solishtirish) hozir ham oʻtadi va qayta yozgandan
keyin ham oʻtishi kerak. Hammasi oʻtsa: `ok  dsa`.

## Maslahatlar

- Darsdagi `twoSum` kabi: har element uchun «oldin nima koʻrdim?» savoliga map javob beradi.
- `j` indeksidagi buyurtma oʻzidan oldingi har bir xil ID bilan bitta juft hosil qiladi. Demak `seen[id]`
  (shu ID oldin necha marta uchragan) — shu qadamda qoʻshiladigan juftlar soni.
- Tartibga qarang: avval qoʻshing, keyin sanagichni oshiring. Aksincha boʻlsa, har buyurtma oʻzi bilan juft
  boʻlib qoladi va misol `4` emas, `10` beradi.

`tekshiruv_test.go` ichida hali oʻtilmagan paketlar bor (`math/rand/v2` — DSA-A.03, `go/ast` — kodni tekshirish
uchun): uni oʻqish shart emas, faqat xabarlarini oʻqing.

Javob: `solution/goodpairs.go` (avval oʻzingiz urinib koʻring).
