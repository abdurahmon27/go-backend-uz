# Vazifa: bozor soʻrovlarining oxirgi daqiqadagi xatolari

Videoda faqat xatolar vaqti (`recentErrorCounts`) bor edi. Endi logda muvaffaqiyatli soʻrovlar ham bor.
`errors.go` ichidagi `countErrors(n int, at func(int) Event) []int` funksiyasini qayta yozing.

- `n ≥ 0`, `at(i)` faqat `0 ≤ i < n` uchun hodisani beradi. Bir indeksga bir xil qiymat qaytadi.
- `Event.At` — kuzatuv boshidan butun soniya, manfiy emas, kamaymaydi; teng vaqtlar mumkin.
- `Event.Failed` — soʻrov xato bilan tugaganmi. `false` ham vaqtni oldinga suradi.
- Javobning `i` elementi faqat `0…i` dagi hodisalardan, `At > at(i).At−60` va `Failed=true` boʻlganlarini sanaydi.
  Aynan oltmish soniya oldingi hodisa **kirmaydi**. Hali kelmagan, lekin vaqti teng hodisa oldingi javobga kirmaydi.
- Butun chaqiruv davomida `at` eng koʻpi bilan **3*n** marta chaqirilsin. Natijani qayta skanerlash bilan topish oʻtmaydi.
  Avval bir marta nusxa olib, nusxani qayta skanerlash ham vazifaning shartiga zid: ikki indeks va yuruvchi sanoq yozing.

Misol: `[{0,true}, {59,true}, {60,false}, {119,true}, {120,true}]` → `[1,2,1,1,2]`.
Ikkinchi misol: `[{4,true}, {4,false}, {4,true}, {64,false}]` → `[1,1,2,0]`.
Boʻsh kirish → uzunligi nol boʻlgan javob; `nil` ham qabul qilinadi.

```sh
GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test .
```

Tayyor boʻlish mezoni: misollar, 2000 qatʼiy seed'li oracle tekshiruvi va hodisa oʻqish byudjeti oʻtadi.
Starter javobi toʻgʻri, lekin `TASK.md: qayta skanerlash` xabari bilan yiqiladi.
Checker vaqtni oʻlchamaydi. `solution/` mustaqil tayyor javob; avval oʻzingiz yozing.

Uchta ishora:
1. Chap va oʻng indeks faqat oldinga yuradi; oraliqdagi xatolar uchun alohida sanoq saqlang.
2. Muvaffaqiyatli hodisa sanoqni oshirmaydi, lekin eski xatolarni oynadan chiqarishi mumkin.
3. Joriy hodisani qoʻshing, eskilarini chiqaring, keyin shu indeksning javobini yozing.

Bu bizning masalamiz, LeetCode matni emas. Videodagi tayanchlar:
Asl masala: https://leetcode.com/problems/longest-substring-without-repeating-characters/
Asl masala: https://leetcode.com/problems/minimum-window-substring/

Tekshiruvchi `errors.go` nusxasidagi har bir sikl boshiga hisoblagich qoʻyib, uni vaqtinchalik papkada ishga tushiradi.
Bir chaqiruvda eng koʻpi **4*n sikl iteratsiyasi**; bu vaqt emas, bajarilgan ish sanogʻi. Natijani vaqt/keshga
qarab skanerlash ham shu chegaradan oshadi. Asl faylingiz oʻzgarmaydi. Oʻquv vazifasida natija uchun bittadan
ortiq heap ajratish kerak emas (`AllocsPerRun`, DSA-B.02); kirishni qoʻshimcha slice'ga yigʻmang.
Yechim va yordamchi funksiyalarni `errors.go` ichida saqlang, checker ularning barcha sikllarini ham sanaydi.
