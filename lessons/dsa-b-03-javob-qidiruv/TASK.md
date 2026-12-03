# Vazifa · DSA-B.03: kuryerlar uchun eng kam vaqt (LeetCode 2187)

`vazifa.go` faylidagi `minimumTime`ni yozing. Boshqa fayllarni (`firsttrue.go`, `koko.go`, `ship.go`, `timemap.go`,
`oracle.go`, `main.go`, `stress/`, `tekshiruv_test.go`) oʻzgartirmang.

Asl masala: [LeetCode 2187. Minimum Time to Complete Trips](https://leetcode.com/problems/minimum-time-to-complete-trips/) (bepul).
Quyida — bizning soʻzlarimiz va bizning misollarimiz.

## Masala

bozorning kuryerlari: `t` daqiqagacha `i`-kuryer `⌊t / time[i]⌋` ta buyurtma yetkazadi (butun qismi), hamma
kuryerlarniki qoʻshiladi. Jami **kamida** `totalTrips` boʻlishi uchun eng kichik `t` qancha?

```go
func minimumTime(time []int, totalTrips int) int64
```

| `time` | `totalTrips` | javob | nega |
|---|---|---|---|
| `[3 5 8]` | `10` | `16` | 16-daqiqada: 5 + 3 + 2 = 10 ta; 15-daqiqada 5 + 3 + 1 = 9 ta |
| `[3 5 8]` | `1` | `3` | eng tez kuryer 3-daqiqada birinchisini yetkazadi |
| `[7]` | `3` | `21` | bitta kuryer: 3 × 7 |
| `[2 2 2]` | `7` | `6` | 5-daqiqada 6 ta, 6-daqiqada 9 ta |

Asl masalada `1 ≤ len(time) ≤ 10⁵`, `1 ≤ time[i], totalTrips ≤ 10⁷` (havoladan oʻqing). Javob `10¹⁴` gacha boradi:
`time = [10000000]`, `totalTrips = 10000000` → `100000000000000`.

## Talab

Videodagi qolip bilan: **javob boʻyicha binary search**, `minimumTime` ichida `firstTrue(n, f)` chaqirilsin
(`firsttrue.go`dagi, DSA-A.06 vazifasining javobi; `sort.Search` ham boʻladi).

## Tekshirish (shu papkada)

```bash
go test -timeout 10s .
```

`ok` boʻlguncha ishlang. Test tekshiradi:

1. `TestVazifaMinimumTime` — yuqoridagi misollar va `[1 10000000]`, `10000000` → `10000000`;
2. `TestVazifaBinarySearch` — `firstTrue` oʻz `f` chaqiruvlarini sanaydi (`firsttrue.go`, `firstTrueCalls`):
   `[1000]`, `1000` (javob 10⁶) da 10 … 64 ta chaqiruv kutiladi — javob boʻyicha binary search ~20 ta qiladi,
   daqiqalarni birma-bir sinash esa `firstTrue`ni umuman chaqirmaydi. Keyin javobi `10¹⁴` boʻlgan kirish (~46 ta
   chaqiruv; birma-bir sinash 10 soniyada tugamaydi), 10⁵ ta sekin kuryer (javob 10⁹: `n`ni hamma vaqtlar
   yigʻindisi × `totalTrips` qilsangiz, 10¹⁹ `int`ga sigʻmaydi, GB-1.03) va 10⁵ ta tez kuryer;
3. `TestVazifaStress` — `stress.Check` (DSA-A.07) qatʼiy seed'li 2000 ta kichik kirishda javobingizni `oracle.go`dagi
   `minimumTimeLinear` bilan solishtiradi (u daqiqama-daqiqa yuradi va `t / d` formulasini ishlatmaydi: har daqiqada
   `t % d == 0` boʻlgan kuryerlarni sanaydi).

Hozir shunday yiqiladi:

```
--- FAIL: TestVazifaMinimumTime (0.00s)
    tekshiruv_test.go:221: minimumTime([3 5 8], 10) = 0, 16 kutilgan (16-daqiqada: 5 + 3 + 2 = 10)
    …
--- FAIL: TestVazifaBinarySearch (0.00s)
    tekshiruv_test.go:232: minimumTime([1000], 1000) = 0, 1000000 kutilgan
--- FAIL: TestVazifaStress (0.00s)
    tekshiruv_test.go:269: seed 2187, 1-urinish: kirish {[4 4 2 2 2] 9}: javob 0, oracle 6
FAIL
```

`-timeout 10s`: agar sikl tugamasa, test 10 soniyada `panic: test timed out after 10s` bilan toʻxtaydi (oddiy
`go test` 10 daqiqa kutadi); `running tests:` ostida qaysi test osilib qolgani yoziladi.

## Maslahatlar

- Avval shartni yozing: «`t` daqiqada kamida `totalTrips` ta buyurtma yetkaziladimi?». `t` oshsa, yetkazilganlar
  kamaymaydi: shart `false … false true … true`.
- `n`ni shunday tanlang: `f(n)` **haqiqatan** rost boʻlsin (videodagi `slices.Max(piles)` va `total` kabi). Qaysi
  kuryer yolgʻiz oʻzi ham `totalTrips` ta buyurtmani albatta yetkazadi va qancha vaqtda? (`slices.Min` — eng kichigi,
  `slices.Max` kabi.) `n` `int`ga sigʻsin: 10⁷ × 10⁷ = 10¹⁴ sigʻadi.
- Natija turi `int64`: `int64(firstTrue(…))` (GB-1.03).
- `t = 0` ham `[0, n)` ichida: shart u yerda ham maʼnoli boʻlsin (videodagi `k > 0`).

Javob: [`solution/vazifa.go`](solution/vazifa.go). Javobni tekshirish: `(cd solution && go test ./...)`
(`solution/` oʻz `go.mod`'i bilan alohida ishlaydi).
