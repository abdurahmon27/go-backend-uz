# Vazifa · DSA-A.05: chegirma kodlarini O(log n) da sanash

Asl masala: [LeetCode 1922. Count Good Numbers](https://leetcode.com/problems/count-good-numbers/) (bepul).
Quyida — oʻz soʻzlarimiz bilan, oʻz misollarimiz bilan.

**Masala.** Bozor'ning chegirma kodi — `n` ta raqamdan iborat qator (boshida `0` ham boʻlishi mumkin). Oʻrinlar
noldan sanaladi. Kod **yaxshi**, agar har **juft** oʻrinda (0, 2, 4, …) **juft raqam** (0, 2, 4, 6, 8 — 5 xil) va
har **toq** oʻrinda (1, 3, 5, …) **tub raqam** (2, 3, 5, 7 — 4 xil) tursa. `n` xonali yaxshi kodlar nechta? Javob
juda katta boʻladi, shuning uchun uni `Mod = 1 000 000 007` ga boʻlingandagi qoldiqni qaytaring.

0-oʻrin (birinchi xona) juft, 1-oʻrin toq. Bizning misollar: `n = 2` → `20` (birinchi
xona 5 xil, ikkinchisi 4 xil: `"25"`, `"07"`, …); `n = 3` → `100`; `n = 5` → `2000`. Asl masalada `1 ≤ n ≤ 10¹⁵`. Imzo LeetCode'dagidek: `func countGoodNumbers(n int64) int`.

**Hozir** `vazifa.go`dagi `countGoodNumbers` toʻgʻri, lekin har xona uchun bitta koʻpaytirish qiladi: O(n).
`n = 10¹⁵` da bu bitta chaqiruv uchun soatlar (videoda: `2³¹−1` ta koʻpaytirish shu noutbukda `powLoop` bilan ~4,3 s, hisoblagichsiz ~2,3 s).

**Nima qilish kerak** (`vazifa.go`, faqat `countGoodNumbers` va kerak boʻlsa yangi yordamchi funksiya)

1. Javobni **O(log n) koʻpaytirish** bilan hisoblang: videodagi `myPow` kabi daraja har qadamda **yarmiga** boʻlinsin.
2. **Har koʻpaytirishni `mulMod(a, b)` orqali** qiling (`a * b % Mod` ni oʻzingiz yozmang): test aynan shu
   chaqiruvlarni sanaydi. `mulMod` `a · b` ni hisoblab, uning `Mod` ga boʻlingandagi qoldigʻini qaytaradi. Har
   qadamda qoldiq olish toʻgʻri: koʻpaytmaning qoldigʻi qoldiqlar koʻpaytmasining qoldigʻiga teng, sonlar esa
   `int64`ga sigʻib turadi.
3. `mulMod`, `Mod`, `mulMods`, `mulModLimit` va boshqa fayllarni (`fib.go`, `pow.go`, `stack.go`, `main.go`,
   `bigo/`, `stress/`, `tekshiruv_test.go`) oʻzgartirmang.

**Tekshirish** (shu papkada):

```bash
go test .
```

`ok` boʻlguncha ishlang. Test vaqt oʻlchamaydi; u sanaydi va solishtiradi:

- bizning misollar (`n` = 2, 3, 5, 6, 10) va 300 ta tasodifiy `n` (1 … 3000, qatʼiy seed) oddiy sikl-oracle bilan
  (`stress.Check`, DSA-A.07);
- `n` = 10⁶, 10¹⁵ − 1 va 10¹⁵ da javob `math/big` bilan hisoblangan oracle'ga teng boʻlsin va `mulMod`
  **`4 · (n'ning bitlari soni + 1)` martadan koʻp chaqirilmasin** (10¹⁵ uchun 204). Sekin yechim shu chegarada
  toʻxtatiladi (`mulMod` panic qiladi, test uni ushlab xabar chiqaradi);
- `mulMod` **`n'ning bitlari soni − 2`** martadan kam chaqirilsa ham test yiqiladi (10⁶ uchun 18): bu koʻpaytirishlar
  `mulMod`dan tashqarida qilinganini bildiradi.

Koʻpaytirishlarni `mulMod`dan chetlab oʻtgan sekin sikl birinchi tekshiruvda (`n = 10⁶`) yiqiladi. Baribir test
qotib qolsa, vaqt chegarasi bilan ishlating: `go test -timeout 60s .`

Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaLogN (0.00s)
    tekshiruv_test.go:145: n = 1000000: mulMod 84 martadan koʻp chaqirildi — yechim O(n). Daraja har qadamda yarmiga boʻlinsin: O(log n) koʻpaytirish (TASK.md)
FAIL
FAIL	dsa	0.016s
FAIL
```

**Maslahatlar** (yechim emas)

1. Juft oʻrinlar soni `(n + 1) / 2`, toq oʻrinlar soni `n / 2`. Javob — ikki darajaning koʻpaytmasi.
2. `myPow` dagi `half` ni eslang: yarim darajani **bir marta** hisoblab, oʻzi bilan koʻpaytiring. Uni ikki marta
   chaqirsangiz (videodagi oraliq savol), koʻpaytirishlar yana ~n ta boʻladi va test yiqiladi.
3. Rekursiya chuqurligi ham `log₂ n` (10¹⁵ uchun ~50 qavat): stack uchun xavf yoʻq. Sikl bilan yozsangiz ham boʻladi.
