# Vazifa · DSA-A.04: `Remove` jadvalni kichraytirsin

Asl masala: [LeetCode 706. Design HashMap](https://leetcode.com/problems/design-hashmap/) (bepul).
Masala videoda yechildi (`hashmap.go`). Vazifa — uning `Remove`ini ishdagidek qilish: **bizning kengaytmamiz**,
asl masala buni talab qilmaydi.

**Muammo.** Hozirgi `MyHashMap` faqat oʻsadi. Bozor'da aksiya paytida 16 384 ta buyurtma kaliti yozildi, aksiya
tugab hammasi oʻchirildi — savatlar soni esa 16 384 da qoldi. Go'ning oʻz map'i ham shunday qiladi (README,
`_video/kichraymaydi`: 1 mln kalit oʻchirilgach ham 36 MiB qoladi). Uzoq ishlaydigan serverda bu xotira qaytmaydi.

**Nima qilish kerak** (`hashmap.go`, faqat `Remove` va kerak boʻlsa yangi yordamchi metod)

1. `Remove` yozuvni oʻchirgandan keyin yozuvlar soni **savatlar sonining toʻrtdan biridan kam** qolsa
   (`m.n < len(m.buckets)/4`), savatlarni **ikki barobar kamaytiring**. Savatlar 8 dan kam boʻlmaydi: 8 ta boʻlsa,
   kichraytirmang (shart: `len(m.buckets) > 8`).
2. Kichrayishda har yozuvni yangi indeksiga **qayta joylang** (savatlar soni oʻzgaradi — videodagi `copy` xatosini
   eslang) va har koʻchirishni **`Moved`ga qoʻshing**.
3. `Put`, `Get`, oʻsish qoidasi (`n > len(buckets)` → ×2) va `index` oʻzgarmasin.

Nega yarmida emas, toʻrtdan birida? Videodagi oraliq savol: oʻsishdan keyin yozuvlar savatlarning yarmidan
bittaga koʻp. Yarmida kichraytirsangiz, shu chegarada `Remove, Remove, Put, Put` har toʻrt amalda butun jadvalni
ikki marta koʻchiradi — amortized O(1) buziladi. Toʻrtdan birida kichrayishdan keyin jadval yarim toʻla qoladi:
keyingi oʻsish ham, keyingi kichrayish ham koʻp amaldan keyin keladi.

`oracle.go`, `variants.go`, `main.go`, `bigo/`, `stress/` va `tekshiruv_test.go`ni oʻzgartirmang.

**Tekshirish** (shu papkada):

```bash
go test .
```

`ok` boʻlguncha ishlang. Test vaqt oʻlchamaydi; u sanaydi va solishtiradi:

- 16 384 kalit yozilib, birma-bir oʻchirilganda **har `Remove`dan keyin** savatlar soni aynan qoidadagidek
  (`n < len/4` → ÷2, 8 dan kam emas; 10 kalit qolganda 32), qolgan 10 kalit topiladi, oʻchirilganlar `-1`,
  kichrayishlarda `Moved` kamida 4000 ga oshadi; hammasi oʻchirilsa savatlar aynan 8;
- endi oʻsgan chegarada (1025 kalit, 2048 savat) `Remove, Remove, Put, Put` × 1000: jami ≤ 4000 koʻchirish;
- 2 × 1000 tasodifiy amallar ketma-ketligi (har biri 600 tagacha amal, qatʼiy seed) sekin `pairMap` oracle bilan
  (`stress.Check`, DSA-A.07);
- videodagi qoidalar: oʻsish ×2, `Moved = Σ(8·2ᵏ+1)`, hujum kalitlarida qisqa savatlar, indeks har jadvalning seed'iga bogʻliq.

Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaKichrayish (0.00s)
    tekshiruv_test.go:172: 16384 kalitdan 4095 tasi qolganda savatlar 16384 ta, 8192 kutilgan: Remove'dan keyin yozuvlar savatlarning toʻrtdan biridan kam boʻlsa (va savatlar 8 dan koʻp), savatlar ikki barobar kamayadi (TASK.md)
FAIL
```

**Maslahatlar**

- `grow`ni `resize(size int)` ga aylantiring: yangi `size` ta savat ochadi va hamma yozuvni `m.index` bilan qayta
  joylaydi (`Moved++`). Keyin `grow` — `resize(2 * len(m.buckets))`, kichrayish — `resize(len(m.buckets) / 2)`.
- `Get` kichrayishdan keyin `-1` qaytarsa: savatlarni kesgansiz yoki `copy` qilgansiz, yozuvlarni qayta joylamagansiz.
- `TestVazifaTebranish` yiqilsa: chegara yarmida (`len/2`), toʻrtdan birida emas.
- `n--` (`m.n--`) — `n++` ning juftligi: bittaga kamaytiradi (DSA-B.01 dagi `count[c-'a']--`).

Javob: [`solution/hashmap.go`](solution/hashmap.go). Javobni tekshirish: `(cd solution && go test ./...)`
(`solution/` oʻz `go.mod`'i bilan alohida ishlaydi).
