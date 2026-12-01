# Vazifa · DSA-B.01: `canConstruct` — peshtaxta yozuvini plitalardan yigʻish

Asl masala: [LeetCode 383. Ransom Note](https://leetcode.com/problems/ransom-note/) (bepul).
Quyida — bizning soʻzlarimiz va bizning misollarimiz.

**Masala.** Doʻkon peshtaxtasi uchun yozuv yigʻamiz. Qutida harf plitalari bor (`magazine`): har plitada bitta
harf (rune) va har plita **faqat bir marta** ishlatiladi. Yozuvni (`ransomNote`) shu plitalardan yigʻish mumkin
boʻlsa `true`, aks holda `false`. Ortiqcha plita qolishi mumkin.

| `ransomNote` | `magazine` | javob | nega |
|---|---|---|---|
| `"non"` | `"nnoo"` | `true` | ikkita `n`, bitta `o` kerak — bor |
| `"non"` | `"nok"` | `false` | `n` ikkita kerak, qutida bitta |
| `"sut"` | `"tus"` | `true` | plitalar tartibi ahamiyatsiz |
| `""` | `"abc"` | `true` | boʻsh yozuv har doim yigʻiladi |
| `"oʻrik"` | `"kiroʻ"` | `true` | `ʻ` ham alohida plita: `oʻ` = `o` + `ʻ` (GB-2.10) |
| `"oʻrik"` | `"orik"` | `false` | `ʻ` plitasi yoʻq |
| `"ʻ"` | `"ʊ»"` | `false` | baytlari oʻxshash (`ca bb` / `ca 8a c2 bb`), lekin boshqa harflar |

Asl masalada ikkala satr 10⁵ belgigacha va faqat kichik lotin harflari (shartni havoladan oʻqing). **Bizning
kengaytmamiz:** yozuvda oʻzbekcha harflar ham bor (`oʻ`, `gʻ` dagi `ʻ`, U+02BB), shuning uchun videodagi `[26]int`
kalit bu yerda panic beradi.

**Nima qilish kerak** (`ransom.go`)

`canConstruct(ransomNote string, magazine string) bool`ni yozing. Hozir u har doim `false` qaytaradi. Videodagi
`letters` bilan bir xil gʻoya: plitalarni rune boʻyicha sanang, keyin yozuvning har harfi bitta plitani olsin.
Maqsad — har ikki satr ustidan bitta oʻtish: O(len(magazine) + len(ransomNote)). Test faqat toʻgʻrilikni
tekshiradi (vaqt oʻlchanmaydi); tezlikni xohlasangiz `bench_test.go`dagidek benchmark yozib oʻlchang.

`anagram.go`, `kirish.go`, `main.go`, `bigo/`, `stress/` va `tekshiruv_test.go`ni oʻzgartirmang.

**Tekshirish** (shu papkada):

```bash
go test .
```

`ok` boʻlguncha ishlang. Test ikki narsani tekshiradi: yuqoridagi misollar va chekka holatlar (boʻsh yozuv, boʻsh
quti, oʻzbekcha harflar); keyin `stress.Check` (DSA-A.07) qatʼiy seed'li 2000 ta tasodifiy kirishda (`a`, `o`, `n`,
`ʻ`, `ʊ`, `»` — oxirgi uchtasining baytlari ustma-ust tushadi) sizning javobingizni sekin, lekin toʻgʻri `canConstructBrute` (har harf uchun qutidan hali
ishlatilmagan bir xil plitani qidiradi) bilan solishtiradi. Vaqt oʻlchanmaydi. Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaCanConstruct (0.00s)
    tekshiruv_test.go:166: canConstruct("non", "nnoo") = false, true kutilgan: n ikkita, o bitta kerak: ikkalasi bor
    …
--- FAIL: TestVazifaCanConstructOracle (0.00s)
    tekshiruv_test.go:176: seed 383, 12-urinish: kirish [oa ao]: javob false, oracle true
FAIL
```

**Maslahatlar**

- `stock := map[rune]int{}`: kalit — harf, qiymat — nechta plita. `string` ustidagi `range` rune beradi (GB-2.10).
- `"non"`, `"nok"` `true` chiqsa: siz harf **bor**ligini tekshiryapsiz, **nechta** ekanini emas. Har ishlatilgan
  plitani sanoqdan ayiring.
- `"oʻrik"` da panic: `[26]int` va `c - 'a'` faqat `a … z` uchun. Kalit rune boʻlsin.
- `"ʻ"`, `"ʊ»"` `true` chiqsa: siz baytlarni (`s[i]`) sanayapsiz. `range` bilan rune'larni sanang (GB-2.10).
- Eslatma (test tekshirmaydi): foydalanuvchi `oʻ` ni `o'` (oddiy apostrof) yoki `oʼ` bilan ham yozadi — bular boshqa
  rune'lar (GB-2.10, apostrof sahnasi). Haqiqiy tizimda kirishni avval bitta shaklga keltiring.

Javob: [`solution/ransom.go`](solution/ransom.go). Javobni tekshirish: `(cd solution && go test ./...)` (`solution/` oʻz `go.mod`'i bilan alohida ishlaydi).
