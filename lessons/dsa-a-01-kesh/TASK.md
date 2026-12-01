# Vazifa · DSA-A.01: transpose istalgan m×n jadval uchun

Asl masala: [LeetCode 867. Transpose Matrix](https://leetcode.com/problems/transpose-matrix/) (bepul). Quyida — bizning
soʻzlarimiz bilan.

**Masala.** Savdo jadvalida har qator bitta mahsulot, har ustun bitta kun, qiymat — shu kuni sotilgan dona. Jadvalda
`m` ta qator va `n` ta ustun bor (`m, n ≥ 1`; boʻsh jadval berilmaydi, LeetCode'dagidek). Hisobot uchun uni aylantirish kerak: natijada `n` ta qator (kunlar) va `m`
ta ustun (mahsulotlar), `m`ning `i`-qator `j`-ustunidagi son natijaning `j`-qator `i`-ustuniga tushadi:

```
savdo (2 mahsulot × 3 kun)      transpose(savdo) (3 kun × 2 mahsulot)
[[5 0 2]                        [[5 1]
 [1 4 0]]                        [0 4]
                                 [2 0]]
```

Asl masalada `m` va `n` 1 dan 1000 gacha, elementlar soni (`m·n`) koʻpi bilan 10⁵, qiymatlar −10⁹ … 10⁹ (LeetCode'dagi
cheklovlar, havola yuqorida).

Videoda `qatorlab` va `ustunlab` faqat **kvadrat** (n×n) jadval bilan ishladi va natija jadvali (`t`) tayyor berildi:
oʻlchov uchun shu yetarli edi. Asl masalada jadval kvadrat boʻlishi shart emas va natijani funksiyaning oʻzi yaratadi.

**Nima qilish kerak** (`transpose.go`, `VAZIFA` deb belgilangan joylar)

1. 🟢 **`transpose(matrix [][]int) [][]int`.**
   - Yangi jadval yarating: `n` ta qator, har biri `make([]int, m)`. Kiruvchi jadvalni oʻzgartirmang va uning
     qatorlarini natijada qayta ishlatmang (tekshiruv buni ham koʻradi).
   - Har `i`, `j` uchun natijaning `[j][i]` elementiga `matrix[i][j]` ni yozing.
   - Funksiya nomi va turi LeetCode'dagidek: yechimni u yerga ham qoʻyib koʻrishingiz mumkin.
2. 🟡 **Ixtiyoriy: `transposeBlok(matrix [][]int, b int) [][]int`.** Natija xuddi `transpose`niki, lekin jadvalni `b×b`
   oʻlchamli bloklarga boʻlib yuring: tashqi ikki sikl blokning chap-yuqori burchagini (`i0`, `j0`) `b` qadam bilan
   suradi, ichki ikki sikl shu blok ichidagi `i`, `j` ni yuradi. Chetdagi bloklar kichikroq: `m` yoki `n` `b`ga
   boʻlinmasligi mumkin. Yozmasangiz (`nil` qaytarsa), bu tekshiruv `SKIP`; panic esa xato.

`qatorlab`, `ustunlab`, `nusxa`, `bench_test.go` va `tekshiruv_test.go`ni oʻzgartirmang.

**Tekshirish** (shu papkada):

```bash
go test .
```

`ok` boʻlguncha ishlang. Tekshiruv vaqtni oʻlchamaydi, faqat toʻgʻrilikni: oltita misol (2×3, 3×3, 1×4, 4×1, 1×1, katta
va manfiy qiymatlar) va qayd etilgan seed bilan 500 ta tasodifiy jadval (1…40 qator, 1…40 ustun). Har natija uchun:
`n×m` oʻlcham, har `i`, `j` da `t[j][i] == matrix[i][j]`, kiruvchi jadval oʻzgarmagan, natijaning har katagini
oʻzgartirganda ham kiruvchi jadval oʻzgarmaydi (natija uning qatorlari xotirasini ishlatmaydi). 🟡 `transposeBlok` xuddi shunday, `b` = 1, 2, 3, 8, 64 bilan. Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaTranspose (0.00s)
    tekshiruv_test.go:135: 2 mahsulot × 3 kun: [[5 0 2] [1 4 0]] uchun nil qaytdi, [[5 1] [0 4] [2 0]] kutilgan. Funksiya hali yozilmagan (TASK.md)
FAIL
```

Natija jadvalini `m×n` qilib yaratsangiz (videodagi kvadrat holatdagidek), toʻrtburchak jadvalda shunday boʻladi:

```
--- FAIL: TestVazifaTranspose (0.00s)
    tekshiruv_test.go:135: 2 mahsulot × 3 kun: [[5 0 2] [1 4 0]] uchun panic: runtime error: index out of range [2] with length 2.
        	Indeks chegaradan chiqdimi? Natija jadvali n×m: m×n emas (TASK.md, 1-maslahat)
```

**Maslahatlar**

1. Natijada qatorlar soni = kiruvchining **ustunlar** soni: `m, n := len(matrix), len(matrix[0])`, keyin `make([][]int, n)`
   va har qatorga `make([]int, m)`.
2. Siklni videodagidek yozing: tashqi `i` (qatorlar, `m` ta), ichki `j` (ustunlar, `n` ta). Ichki siklning chegarasi
   `n` — `m` emas: kvadrat boʻlmagan jadvalda ular farq qiladi.
3. 🟡 Blok chegarasi: `for i := i0; i < min(i0+b, m); i++`. `min` — Go'ning ichki funksiyasi (Go 1.21 dan), ikki sonning
   kichigini qaytaradi.

Javob: [`solution/transpose.go`](solution/transpose.go). Javobni tekshirish: `go test ./solution/`. Blok usulining
tezligi `go test` bilan tekshirilmaydi (vaqt shovqinli): oʻlchovi README'da.
