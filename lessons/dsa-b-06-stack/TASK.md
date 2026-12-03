# Vazifa: bozor narxlarining price span hisobi

`span.go` ichida `priceSpan(n int, atMost func(old, current int) bool) []int` yozing.
Bu bizning batch masalamiz; LeetCode matni yoki yangi LeetCode kontrakti emas.

Har kun uchun shu kunda tugaydigan, narxi shu kundagi narxdan **katta boʻlmagan** ketma-ket kunlar sonini qaytaring.
Shu kunning oʻzi ham kiradi. Kunlar tartibi oʻzgarmaydi. Teng narxlar ham kiradi.
Narxlar `int64` tiyin; checker manfiy sonlarni ham mexanik chegara sifatida tekshiradi.

`n` — kunlar soni; `atMost(old, current)` oldingi indeks narxi hozirgi indeks narxidan kichik yoki tengligini bildiradi.
Narxlarning oʻzi berilmaydi: solishtirish faqat callback orqali. Indekslar `[0,n)` ichida boʻlsin.
`n=0` uchun boʻsh natija (nil yoki boʻsh slice) qaytaring. Funksiya har chaqiruvda mustaqil ishlasin.

```text
narx: [900 600 800 800 1000]
span: [  1   1   2   3    5]
```

Uchinchi kun (indeks 2) 600 va 800 ni qamraydi, 900 da toʻxtaydi.
Toʻrtinchi kun teng 800 ni ham qoʻshadi. Oxirgi kun hamma oldingi kunni qamraydi.

**Monotonic stack talab qilinadi.** Har chaqiruvda jami callback chaqiruvlari `4*n` dan oshmasin.
Checker vaqtga qarab hukm chiqarmaydi: bir xil, oʻsuvchi, kamayuvchi va takroriy narxlarda solishtirishlarni sanaydi.
Ichma-ich toʻliq skan toʻgʻri javob qaytarsa ham rad etiladi. Testlarni oʻzgartirmang.

Tekshirish (Go 1.27.4, C kompilyatorisiz):

```bash
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
```

Starter hozir nollar beradi: `TASK.md: narxlar [700] uchun span [1] kutilgan, [0] qaytdi`.
Tugallangan yechim `solution/` ichida, u alohida modul sifatida ham tekshiriladi.

Maslahatlar:

1. Hozirgi kunga yetganda qaysi oldingi kunlar boshqa hech qachon toʻsiq boʻla olmasligini aniqlang.
2. Stackʼda qiymatlar oʻrniga indekslar saqlang; `atMost` ikki indeksni solishtiradi.
3. Stack boʻsh qolsa nechta kun, boʻsh qolmasa uning oxirgi indeksi bilan masofa qancha?

Darsdagi asl masalalar (vazifa ularning kodini koʻchirish emas):

Asl masala: https://leetcode.com/problems/valid-parentheses/

Asl masala: https://leetcode.com/problems/min-stack/

Asl masala: https://leetcode.com/problems/daily-temperatures/
