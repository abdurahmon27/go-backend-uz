# Vazifa · DSA-A.07: `maxOperations` — sovgʻa toʻplamlari

Asl masala: [LeetCode 1679. Max Number of K-Sum Pairs](https://leetcode.com/problems/max-number-of-k-sum-pairs/) (bepul).
Quyida — bizning soʻzlarimiz va bizning misollarimiz.

**Masala.** `nums` — mahsulot narxlari (tiyin), `k` — sovgʻa toʻplamining narxi (tiyin). Bitta toʻplam — narxlari
yigʻindisi **aynan `k`** boʻlgan ikki mahsulot. Har mahsulot koʻpi bilan bitta toʻplamga kiradi (mahsulot oʻzi
bilan juft boʻlmaydi). Eng koʻpi bilan nechta toʻplam yigʻish mumkin?

| `nums` | `k` | javob | nega |
|---|---|---|---|
| `[3000 7000 5000 5000 2000]` | 10 000 | 2 | 3000+7000 va 5000+5000 |
| `[1500 8500 4000 6000 4000]` | 10 000 | 2 | 1500+8500 va 4000+6000; ikkinchi 4000 juftsiz |
| `[5000 5000 5000]` | 10 000 | 1 | uchinchi 5000 juftsiz qoladi |
| `[2000 3000 2000 8000]` | 5000 | 1 | 2000+3000; ikkinchi 2000 ga 3000 qolmadi |
| `[4000]` | 8000 | 0 | bitta mahsulot oʻzi bilan juft emas |

Asl masalada `n` ≤ 10⁵, narx va `k` 1 … 10⁹ (shartni havoladan oʻqing). [JADVAL.md](JADVAL.md) boʻyicha:
n² ≈ 10¹⁰ amal sigʻmaydi, maqsad O(n log n) yoki O(n).

**Nima qilish kerak** (`pairs.go`)

`maxOperations(nums []int, k int) int`ni tez yozing. Hozir u har doim `0` qaytaradi. Sekin, lekin toʻgʻri yechim
(oracle) `tekshiruv_test.go`da tayyor: `maxOperationsBrute` — har ishlatilmagan mahsulot uchun juftini butun
slice'dan qidiradi, O(n²). Sizning yechimingizda **sikl ichida sikl boʻlmasin** (ikki yoʻldan biri, ikkalasi ham oʻtadi):

1. **map**, O(n) oʻrtacha: narxlarni bir marta aylanib, har narx `x` uchun `k − x` narxli mahsulot jufti kutib
   turibdimi deb qarang.
2. **saralash + ikki uch**, O(n log n): `slices.Clone` + `slices.Sort` (DSA-A.03), keyin bitta indeks boshidan,
   bittasi oxiridan yuradi; yigʻindi kichik boʻlsa chapdagisi, katta boʻlsa oʻngdagisi siljiydi.

`longest.go`, `main.go`, `bigo/`, `stress/`, `longest_test.go` va `tekshiruv_test.go`ni oʻzgartirmang.

**Tekshirish** (shu papkada):

```bash
go test .
```

`ok` boʻlguncha ishlang. Test toʻrt narsani tekshiradi (vaqt oʻlchanmaydi):

- misollar va chekka holatlar (yuqoridagi jadval, toʻrtta 2000, eng katta qiymatlar);
- **stress test** (`stress.Check`, videodagi paket): qatʼiy seed bilan 2000 ta kichik oraliqli tasodifiy kirish
  (narx 1 … 10, `k` 1 … 20 — takror narxlar va `k/2` tez-tez chiqadi) va 500 ta kattaroq kirishda javobingizni
  `maxOperationsBrute` bilan solishtiradi;
- **fuzz'ning boshlangʻich kirishlari** (`FuzzMaxOperations`'dagi `f.Add`): oddiy `go test` ularni ham ishga tushiradi;
- **kod shakli**: `maxOperations` ichida sikl ichida sikl, `goto`, rekursiya, sikl ichida `slices`/`sort`/`strings`
  chaqiruvi yoki sikl ichida sikli bor oʻz yordamchi funksiyangiz yoʻq (ularning hammasi yashirin ichki sikl).

Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaMisollar (0.00s)
    tekshiruv_test.go:60: maxOperations([3000 7000 5000 5000 2000], k=10000) = 0, 2 kutilgan: 3000+7000 va 5000+5000
    …
--- FAIL: TestVazifaStress (0.00s)
    tekshiruv_test.go:78: seed 1, 1-urinish: kirish {[2 9 10 3 10 9 2 6 3 4 10 4 5 1] 18}: javob 0, oracle 1
--- FAIL: FuzzMaxOperations (0.00s)
    …
FAIL
```

Testlar oʻtgach, fuzzer'ni oʻzingiz ham ishga tushiring (ixtiyoriy, tekshiruvga kirmaydi):

```bash
go test -run FuzzMaxOperations -fuzz FuzzMaxOperations -fuzztime 30s .
```

Fuzzer xato topsa, kirishni `testdata/fuzz/FuzzMaxOperations/` ga yozadi: uni oʻchirmang, tuzating — keyingi
`go test .` uni har safar tekshiradi.

**Maslahatlar**

- `[5000 5000 5000]`, `k = 10000` da 2 chiqsa: bitta mahsulotni ikki toʻplamga qoʻshyapsiz. Map'da «kutayotgan»
  mahsulot juftlangach, uni sanog'idan ayiring.
- Ikki uch bilan `[4000]`, `k = 8000` da 1 chiqsa: shart `i < j` boʻlsin, `i <= j` emas (mahsulot oʻzi bilan juft emas).
- Stress test yiqilsa, xabardagi kirishni oling va `vazifaMisollar`ga oʻxshash kichik misol qilib, qoʻlda yurib chiqing:
  seed qatʼiy, kirish har safar bir xil.

Javob: [`solution/pairs.go`](solution/pairs.go). Javobni tekshirish: `(cd solution && go test ./...)` (`solution/` oʻz `go.mod`'i bilan alohida ishlaydi).
