# Vazifa: oxirgi daqiqadagi eng arzon taklif

`minute.go` ichida `cheapestLastMinute(times []int64, noMore func(a, b int) bool) []int` yozing.
Bu bizning bozor masalamiz; LeetCode matni ham, yangi LeetCode kontrakti ham emas.

Bozorga yetkazib beruvchilardan narx takliflari keladi. `times[i]` — `i`-taklif kelgan soniya, **kamaymaydi**.
Vaqtlar amaliy soniyalar: `times[i] − 60` ayirmasi `int64`ga sigʻadi.
Har taklif kelganda oxirgi bir daqiqadagi eng arzon taklifning **indeksini** qaytaring:
`j ≤ i` va `times[j] > times[i] − 60` boʻlgan takliflar orasidan. Yaʼni oyna `(now−60, now]`:
roppa-rosa 60 soniya oldingi taklif endi oynada emas (DSA-B.04 dagi chegara).
Teng narxlarda **eng yangisini** (kattaroq indeks) qaytaring.

Narxlarning oʻzi berilmaydi. `noMore(a, b)` — `a`-taklif narxi `b`-taklif narxidan katta emasmi (`≤`).
Indekslar `[0, n)` ichida boʻlsin. `n = 0` uchun boʻsh natija (nil yoki boʻsh slice). Kirishni oʻzgartirmang.

```text
vaqt:  [  0  10  30  65  70 100]
narx:  [900 600 800 700 950 990]
javob: [  0   1   1   1   3   3]
```

65-soniyada oyna (5, 65]: 600 hali ichida. 70-soniyada oyna (10, 70]: 10-soniyadagi 600 chiqdi, eng arzoni 700 (3-indeks).

**O(n) yechim talab qilinadi (darsdagi monotonic deque).** Har chaqiruvda `noMore` chaqiruvlari jami `4*n` dan oshmasin.
Checker vaqtga qarab hukm chiqarmaydi: 4096 ta taklifda ikki rejimda — hammasi 0…40 soniyada (oyna = butun kirish)
va har soniyada bitta taklif (oyna 60 taklif boʻylab suriladi) — teng, oʻsuvchi, kamayuvchi va arra shaklidagi
narxlarda chaqiruvlarni sanaydi. Har oynani qayta koʻradigan yechim
toʻgʻri javob bersa ham rad etiladi. Testlarni oʻzgartirmang.

Tekshirish (Go 1.27.4, C kompilyatorisiz):

```bash
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test ./...
```

Starter hozir nollar qaytaradi:
`TASK.md: vaqt [0 10 30 65 70 100], narx [900 600 800 700 950 990] uchun [0 1 1 1 3 3] kutilgan, [0 0 0 0 0 0] qaytdi`.
Tugallangan yechim `solution/` ichida; u alohida modul sifatida ham tekshiriladi.

Maslahatlar:

1. `maxSlidingWindow`dagi `dq` va `head`ni oling, faqat «eng katta» oʻrniga «eng arzon» kerak.
2. Oynadan chiqish endi indeks boʻyicha emas, vaqt boʻyicha: boshidagi taklif `times[...] <= now-60` boʻlsa, u eski.
   239 da oyna har qadamda roppa-rosa bitta indeksga suriladi; vaqt oynasida bir qadamda nechta taklif eskirishi mumkin?
3. Yangi taklif oxirgisidan arzonroq **yoki teng** boʻlsa, oxirgisi hech qachon javob boʻlmaydi: nega?

Darsdagi asl masalalar (vazifa ularning kodini koʻchirish emas):

Asl masala: https://leetcode.com/problems/design-circular-queue/

Asl masala: https://leetcode.com/problems/sliding-window-maximum/
