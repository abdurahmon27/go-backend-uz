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

### Bashorat va oʻlchov (n = 10⁵, render yoʻq)

| Yechim | Amallar | × 0,35 ns (solishtirish) | Oʻlchangan | Bitta «amal» aslida |
|---|---|---|---|---|
| brute (`longestBrute`) | n³/4 ≈ 2,5·10¹⁴ (sanalgan, `natija/sanash.txt`) | ~24 soat | — (n = 2048 da 0,75 s → ×(10⁵/2048)³ ≈ 24 soat) | ~0,35 ns: aynan shu solishtirish |
| sort (`longestSort`) | n log₂ n ≈ 1,7·10⁶ | ~0,6 ms | 8,0 ms | ~5 ns: saralashning bir qadami (solishtirish + koʻchirish + shoxlanish) |
| set (`longestConsecutive`) | ~3n = 3·10⁵ map amali | ~0,1 ms | 6,3 ms | ~20 ns: map amali (hash + aralash xotira) |

Bitta solishtirish narxi bilan hisoblangan bashorat brute uchun toʻgʻri chiqadi, sort va set uchun 10–60 barobar kam:
ularning «amali» murakkabroq. Shuning uchun quyidagi jadval oʻrtacha 10⁸ amal/s oladi.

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
| DSA-B.02 | [LeetCode 15](https://leetcode.com/problems/3sum/) 3Sum | n ≤ 3000, \|x\| ≤ 10⁵ | «k ta son yigʻindisi = target», tartib kerak emas → saralasa boʻladi | saralash + har i uchun ikki uchdan 2 indeks (O(n²)); takrorni teng qoʻshnilarni oʻtkazib tashlash | n = 3000, javobsiz kirish: uchta for 8,8 s, saralash + 2 indeks 12,7 ms; n×2 → brute ×7,6–8,2, 2 indeks ×3,8–4,7 |
| DSA-B.02 | [167](https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/) Two Sum II | n ≤ 3·10⁴, **saralangan**, O(1) qoʻshimcha xotira | saralangan + juft yigʻindisi | ikki uchdan 2 indeks: kichik → chapni, katta → oʻngni tashlash | n = 3·10⁴, juft oxirida: 2 indeks 19,1 µs / 16 B, map (DSA-A.02) 482 µs / 1,18 MB (25×) |
| DSA-B.02 | [125](https://leetcode.com/problems/valid-palindrome/) Valid Palindrome, [26](https://leetcode.com/problems/remove-duplicates-from-sorted-array/) | ≤ 2·10⁵ belgi; 26: saralangan, joyida | «ikki tomondan bir xil» / «joyida, saralangan» | ikki uchdan 2 indeks / bir yoʻnalishda oʻqish + yozish indeksi | — (vaqt oʻlchanmadi; 26: 0 ajratish testda sanaladi) |
| DSA-A.06 | [LeetCode 704](https://leetcode.com/problems/binary-search/) Binary Search, [35](https://leetcode.com/problems/search-insert-position/) Search Insert Position (vazifa: [34](https://leetcode.com/problems/find-first-and-last-position-of-element-in-sorted-array/)) | n ≤ 10⁴ (34: 10⁵), **saralangan**, O(log n) talab | saralangan + «birinchi ≥ target qayerda?» / koʻp soʻrov / monoton shart (false … false true … true) | binary search, invariant `nums[i-1] < target ≤ nums[j]`, yarim ochiq `[i, j)`; tayyori: `slices.BinarySearch`, `sort.Search` | n = 2²⁰, tasodifiy target: chiziqli 167 µs, binary 253 ns (~660×; ikkinchi oʻlchovda ~720×); n×2 → binary +8 ns (n ≤ 2¹⁶), L2 dan keyin +21…138 ns |
| DSA-B.03 | [LeetCode 875](https://leetcode.com/problems/koko-eating-bananas/) Koko Eating Bananas, [1011](https://leetcode.com/problems/capacity-to-ship-packages-within-d-days/) Capacity To Ship Packages (vazifa: [2187](https://leetcode.com/problems/minimum-time-to-complete-trips/)) | n ≤ 10⁴ (1011: 5·10⁴), **javob** 10⁹ gacha (2187: 10¹⁴) | «eng kichik X, shunday ki … ulguradi/yetadi» + X yetsa, X+1 ham yetadi (monoton) | javob boʻyicha binary search: shart «X yetadimi?» O(n), `firstTrue(n, f)`, n'da f haqiqatan rost, imkonsiz X (0, eng ogʻiridan kichik) → false; O(n log javob) | n = 1000, eng katta partiya 2¹⁶: birma-bir 54 ms, binary 42 µs (~1300×); m×2 → birma-bir ×1,9–2,1, binary +2,5–2,9 µs (bitta shart) |
| DSA-B.03 | [981](https://leetcode.com/problems/time-based-key-value-store/) Time Based Key-Value Store | t qatʼiy oʻsadi, ≤ 2·10⁵ chaqiruv | «t paytdagi qiymat», «oxirgi ≤ t» | `append` (saralangan boʻlib qoladi) + `firstTrue(len, vaqt > t)`, javob `i-1` (invariant); stdlib: `go/token.searchInts` | — (vaqt oʻlchanmadi: qidiruv DSA-A.06 dagi binary search bilan bir xil, u yerda oʻlchangan) |
| DSA-B.04 | [3](https://leetcode.com/problems/longest-substring-without-repeating-characters/), [76](https://leetcode.com/problems/minimum-window-substring/); bozor xatolari | uzunlik ≤10⁵; uzilmagan qism; tartib saqlanadi | chetdan qoʻshish/chiqarish sanoqni yangilaydi; vaqtlar kamaymaydi | `[left,right)` uchun yuruvchi sanoq; ikki indeks faqat oldinga; LC3 O(n), LC76 O(n+m); rolling minute `(now−60,now]` | LC76 n=16384, t=AB: qayta boshlash 288.84ms, oyna 36.14µs; 6 doubling: ×3.86…4.00 / ×1.96…2.06; callback vazifasi oʻqishlari ≤3n (sanalgan) |
| DSA-B.05 | [303](https://leetcode.com/problems/range-sum-query-immutable/) Range Sum Query | n,q ≤ 10⁴, snapshot oʻzgarmas | koʻp oraliq yigʻindisi | p[i]=dastlabki i son; [l,r] → p[r+1]−p[l]; O(n+q) | natija/counts.txt: n=q×2 → scan ×4, prefix ×2; vaqt: README va benchstat |
| DSA-B.05 | [560](https://leetcode.com/problems/subarray-sum-equals-k/) Subarray Sum Equals K | n ≤ 2·10⁴, manfiylar ham bor | kerakli yigʻindili oraliqlar soni | freq[sum−k]; avval qidirish, keyin yozish; oʻrtacha O(n) | n=64…4096: oracle n(n+1)/2, 3n map murojaati; hash narxi bu sanashga kirmaydi |
| DSA-B.05 | [238](https://leetcode.com/problems/product-of-array-except-self/) Product Except Self; bozor batch kvota | boʻlishsiz; kvotada faqat yakuniy holat | chap/oʻng qism; koʻp range update | prefix×suffix; difference array + prefix | 238: n(n−1) vs 3n koʻpaytirish; kvota: n·q vs 2q+n amallar (natija/counts.txt) |
| DSA-A.04 | [LeetCode 706](https://leetcode.com/problems/design-hashmap/) Design HashMap (vazifa: `Remove` + kichrayish) | kalit 0 … 10⁶, ≤ 10⁴ chaqiruv; bozor: `int64` ID, soni nomaʼlum | koʻp Put/Get/Remove, kalit oraligʻi keng, soni oldindan nomaʼlum; kalitni tashqi soʻrov tanlaydi | zich oraliq → massiv (8 MB); aks holda hash jadval: separate chaining, `n > len` → savatlar ×2 (amortized O(1)), kichrayish `n < len/4` da ×½, indeks `maphash` seed bilan (expected O(1)) | n ta Put: oʻsmaydigan / +8 → amallar ×4 har n×2, ×2 → ×2; `Moved < 2n + log₂n`; Put — expected amortized O(1); 2²⁰ Put: oʻrtacha 180 ns, eng sekin bittasi ~38 ms (Go map ~56 µs); hujum kalitlari n = 8192: `key % len` 12,3 ms, seed 0,77 ms; tebranish (½ da kichrayish): 4000 amalda 2 mln koʻchirish |
| DSA-B.06 | [739](https://leetcode.com/problems/daily-temperatures/) Daily Temperatures; 20 qavslar; 155 minimum; priceSpan | n≤10⁵; kunlar tartibi kerak | keyingi qatʼiy katta / oxirgi ochiq | monotonic indekslar stackʼi; minimum har qatlamda | n128…8192: brute8128…33550336 compare, stack127…8191; kirish-chiqish≤2n, natija/doubling-summary.txt; heap64MiB→0MiB slot clear bilan |
| DSA-B.07 | [622](https://leetcode.com/problems/design-circular-queue/) Design Circular Queue; [239](https://leetcode.com/problems/sliding-window-maximum/) Sliding Window Maximum; bozor: oxirgi daqiqadagi eng arzon taklif | 622: k ≤ 1000, ≤ 3000 chaqiruv; 239: n ≤ 10⁵, k ≤ n | sigʻim oldindan maʼlum, FIFO / oyna + eng katta (kichik), ikki uchdan olish | ring buffer: `head` + `n`, indeks `%` emas, bitta solishtirish/ayirish; monotonic deque: oxiridan kichiklar, boshidan eskirganlar, O(n) | queue op: ring-at ≈2.3 ns, slice `q[1:]` ≈3.5 ns + 24 B/op, chan ≈31 ns, `%` li ring ≈7.5 ns; boʻshagan slice navbat 64 MiB ushlab qoldi (ring/chan ≈0); 239 n=65536,k=1024: brute ≈32 ms, deque ≈0.66 ms; k×64 → brute ×67, deque solishtirish < 2n |
| DSA-B.08 | [206](https://leetcode.com/problems/reverse-linked-list/) Reverse Linked List; [141](https://leetcode.com/problems/linked-list-cycle/), [142](https://leetcode.com/problems/linked-list-cycle-ii/) Linked List Cycle I/II (vazifa: [234](https://leetcode.com/problems/palindrome-linked-list/)) | 206: ≤ 5000 tugun (O(1) xotira — bizning shart, CLRS 10.2-7); 141/142: ≤ 10⁴, qoʻshimcha savol O(1) xotira; 142: roʻyxatni oʻzgartirmaslik; 234: ≤ 10⁵, qoʻshimcha savol O(1) xotira | pointer zanjiri + «joyida» / «takror tashrif» + O(1) xotira / «oʻrta», «ikki yarim» | joyida qayta ulash (`prev/cur/next`, avval next'ni saqlash); fast/slow: uchrashuv = halqa, keyin boshdan va uchrashuvdan +1 qadamdan → halqa boshi (t = kλ); oʻrta = fast oxirida slow | 142: map oracle 72,5 KiB / 578 KiB / 4,5 MiB (n = 10³/10⁴/10⁵), n = 10⁴ da ~560–580 µs; fast/slow ~18 µs, 0 B; pointer siljishi ≤ 5n (n×2 → ×2); bitta yurish: slice 0,25–0,50 ns/el, tartibli roʻyxat 1,2–1,7 (×3,4–5,4), aralash 1,2 (L1) → ~93 ns (128 MiB, slice'dan ~200×), container/list 1,5–3,9 |
