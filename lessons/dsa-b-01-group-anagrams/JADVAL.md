# Cheklov → yondashuv jadvali

DSA-A.07 da boshlangan. Har keyingi DSA darsi bu faylni oʻz papkasiga koʻchiradi va pastdagi «Darslar» jadvaliga oʻz
qatorini qoʻshadi (har papka mustaqil: snapshot, diff emas).

## 1. Amal narxi shu noutbukda

i5-12450H, go1.27.4, `taskset -c 4` (P-yadro), render navbati ishlab turgan mashina (README «Mashina»):

| Amal | Narxi | Qayerdan |
|---|---|---|
| bitta solishtirish (`slices.Contains` ichida, ketma-ket xotira) | 0,35 ns ± 8 % (tinch) … 0,58 ns ± 50 % (render paytida) | `BenchmarkAmal`, natija/amal-*.txt |
| bitta kun set yechimida (bir necha map amali, aralash xotira) | ~63 ns (tinch) … ~118 ns (render paytida) | `BenchmarkLongest/impl=set` ÷ 100 000, natija/longest-*.txt |
| bitta kun saralash yechimida (`slices.Sort` + bitta oʻtish) | ~80 ns (tinch) … ~104 ns (render paytida) | `BenchmarkLongest/impl=sort` ÷ 100 000 |

Amal turi narxni yuz barobargacha oʻzgartiradi (DSA-A.01: ketma-ket va aralash oʻqish). Shuning uchun jadval
**xavfsiz qoida** bilan hisoblaydi: bir soniyada ~10⁸ «oʻrtacha» amal (Laaksonen, *Competitive Programmer's Handbook*,
§2.3: «some hundreds of millions of operations in a second»). Eng arzon amal bilan bu mashina undan 17–29 barobar koʻp
qiladi; set yechimidagi bitta map amali esa ~20–40 ns (bir kunga ~3 amal), yaʼni 10⁸ dan 2–4 barobar kam.

## 2. n → sigʻadigan murakkablik (taxminan 1 soniya)

| n gacha | Murakkablik | n max'da amallar | 10⁸ amal/s bilan | Odatdagi yondashuv |
|---|---|---|---|---|
| 10 | O(n!) | 3,6·10⁶ | ~0,04 s | hamma tartiblarni sinash |
| 20 | O(2ⁿ) | 10⁶ | ~0,01 s | hamma qism-toʻplamlar |
| 500 | O(n³) | 1,25·10⁸ | ~1 s | uch ichma-ich sikl |
| 5 000 | O(n²) | 2,5·10⁷ | ~0,25 s | ikki ichma-ich sikl, brute force |
| 10⁵ … 10⁶ | O(n log n) | 2·10⁷ | ~0,2 s | saralash, saralangan massivda qidirish |
| 10⁶ … 10⁸ | O(n) | 10⁸ | ~1 s | bitta oʻtish: map/set, ikki koʻrsatkich |
| kattaroq | O(log n), O(1) | — | — | formula, saralanganda ikkiga boʻlib qidirish |

Bu qonun emas, taxmin: oʻzgarmas koʻpaytuvchi (amal narxi) 100 barobar farq qiladi, shuning uchun chegaradagi
holatda **oʻlchang** (`bigo/`, `go test -bench`, `benchstat`).

## 3. Darslar

| Dars | Masala | Cheklov | Signal | Yondashuv | Oʻlchangan (shu noutbukda) |
|---|---|---|---|---|---|
| DSA-A.07 | [LeetCode 128](https://leetcode.com/problems/longest-consecutive-sequence/) Longest Consecutive Sequence | n ≤ 10⁵ | «ketma-ket», «zanjir», tartibsiz kirish | saralash O(n log n) yoki set O(n), faqat zanjir boshidan yurish | brute ≈ n³/4 solishtirish (10⁵ da ~20–40 soat, hisob); sort 8,0 ms (tinch) / 10,4 ms (render); set 6,3 ms / 11,8 ms — gʻolib mashina yuklamasiga bogʻliq |
| DSA-B.01 | [LeetCode 49](https://leetcode.com/problems/group-anagrams/) Group Anagrams (+ [242](https://leetcode.com/problems/valid-anagram/)) | n ≤ 10⁴ soʻz, har biri ≤ 100 harf, a … z | «teng narsalarni yigʻish» (anagram, bir xil kalit) | kanonik kalit + map: saralangan rune'lar (har qanday matn) yoki `[26]int` sanoq (faqat a … z); kalit `comparable` boʻlsin | n = 10⁴, anagramsiz: har soʻz × har guruh 14,1 s; kalit 6,0 ms; n×2 → brute ×4, kalit ×2,1–2,4 |
| DSA-B.01 | 242 Valid Anagram | ≤ 5·10⁴ harf, a … z | kalitlar kichik zich oraliqda (26 harf) | map oʻrniga sanoq massivi `[26]int` | 10⁴ harf: massiv 21,9 µs, `map[rune]int` 275 µs (12,5×), 0 vs 10 ajratish |
