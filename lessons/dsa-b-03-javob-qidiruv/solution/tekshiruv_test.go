package main

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"dsa/stress"
)

// Bu fayl videodagi yechimlarni va TASK.md vazifasini tekshiradi. Uni oʻzgartirmang.
// Hamma tekshiruv deterministik: misollar, chekka holatlar va qatʼiy seed'li tasodifiy kirishlarda
// sekin oracle bilan solishtirish. Vaqt hech qayerda oʻlchanmaydi.

// ---- LeetCode 875: videodagi kod ----

func TestKoko(t *testing.T) {
	cases := []struct {
		piles       []int
		hours, want int
	}{
		{[]int{12, 7, 25, 3}, 6, 12},
		{[]int{12, 7, 25, 3}, 4, 25}, // hours = len(piles): eng katta partiya
		{[]int{12, 7, 25, 3}, 8, 7},
		{[]int{3, 2}, 10, 1}, // javob 1: firstTrue f(0) ni ham soʻraydi
		{[]int{1}, 1, 1},
		{[]int{1_000_000_000}, 2, 500_000_000},
		{[]int{1_000_000_000, 1_000_000_000}, 1_000_000_000, 2},
	}
	for _, c := range cases {
		if got := minEatingSpeed(c.piles, c.hours); got != c.want {
			t.Errorf("minEatingSpeed(%v, %d) = %d, %d kutilgan", c.piles, c.hours, got, c.want)
		}
	}
}

// hoursSlow — canMove'ning oracle'i: har partiyadan soatma-soat k tadan ayiradi (boʻlish yoʻq).
func hoursSlow(piles []int, k int) int {
	hours := 0
	for _, p := range piles {
		for rem := p; rem > 0; rem -= k {
			hours++
		}
	}
	return hours
}

// kokoSlow — minEatingSpeed'ning kod boʻlishmaydigan oracle'i: k = 1, 2, … hoursSlow bilan.
func kokoSlow(piles []int, hours int) int {
	k := 1
	for hoursSlow(piles, k) > hours {
		k++
	}
	return k
}

type kokoIn struct {
	piles []int
	hours int
}

type canMoveIn struct {
	piles    []int
	hours, k int
}

// kokoGen: 1 … 6 partiya, har birida 1 … 12 quti; hours len(piles) … len(piles)+20.
func kokoGen(r *rand.Rand) kokoIn {
	piles := stress.Ints(r, 1+r.IntN(6), 1, 12)
	return kokoIn{piles, len(piles) + r.IntN(21)}
}

func TestKokoStress(t *testing.T) {
	// 1) shartning oʻzi: canMove boʻlishsiz hisoblangan soatlar bilan (hours 1 … 30: true ham, false ham chiqadi)
	stress.Check(t, 875, 2000, func(r *rand.Rand) canMoveIn {
		return canMoveIn{stress.Ints(r, 1+r.IntN(6), 1, 12), 1 + r.IntN(30), 1 + r.IntN(12)}
	},
		func(in canMoveIn) bool { return canMove(in.piles, in.hours, in.k) },
		func(in canMoveIn) bool { return hoursSlow(in.piles, in.k) <= in.hours })
	// 2) javob: kod boʻlishmaydigan oracle bilan
	stress.Check(t, 8750, 2000, kokoGen,
		func(in kokoIn) int { return minEatingSpeed(in.piles, in.hours) },
		func(in kokoIn) int { return kokoSlow(in.piles, in.hours) })
	// 3) qidiruvning oʻzi (n, k = 0): videodagi birma-bir sinash bilan
	stress.Check(t, 8751, 2000, kokoGen,
		func(in kokoIn) int { return minEatingSpeed(in.piles, in.hours) },
		func(in kokoIn) int { return minEatingSpeedLinear(in.piles, in.hours) })
}

// ---- LeetCode 1011: videodagi kod ----

func TestShip(t *testing.T) {
	cases := []struct {
		weights    []int
		days, want int
	}{
		{[]int{4, 8, 2, 7, 5, 3}, 3, 12},
		{[]int{4, 8, 2, 7, 5, 3}, 1, 29}, // bir kunda: yigʻindi
		{[]int{4, 8, 2, 7, 5, 3}, 6, 8},  // har kuni bittadan: eng ogʻiri
		{[]int{4, 8, 2, 7, 5, 3}, 2, 15},
		{[]int{500}, 1, 500},
		{[]int{1, 1, 1, 1}, 2, 2},
	}
	for _, c := range cases {
		if got := shipWithinDays(c.weights, c.days); got != c.want {
			t.Errorf("shipWithinDays(%v, %d) = %d, %d kutilgan", c.weights, c.days, got, c.want)
		}
	}
}

// shipBrute — 1011 ning toʻliq oracle'i (ochkoʻz yuklashsiz): navbatni days tadan koʻp boʻlmagan
// ketma-ket boʻlaklarga boʻlishning hamma usulini sinaydi (2^(n-1) ta), eng ogʻir kunning eng kichigini oladi.
func shipBrute(weights []int, days int) int {
	n, best := len(weights), -1
	for mask := 0; mask < 1<<(n-1); mask++ { // mask'ning k-biti: k va k+1 orasida kun almashadi
		groups, load, worst := 1, 0, 0
		for k, w := range weights {
			load += w
			worst = max(worst, load)
			if k < n-1 && mask>>k&1 == 1 {
				groups, load = groups+1, 0
			}
		}
		if groups <= days && (best == -1 || worst < best) {
			best = worst
		}
	}
	return best
}

type shipIn struct {
	weights []int
	days    int
}

func TestShipStress(t *testing.T) {
	gen := func(r *rand.Rand) shipIn {
		w := stress.Ints(r, 1+r.IntN(8), 1, 9)
		return shipIn{w, 1 + r.IntN(len(w))}
	}
	stress.Check(t, 1011, 2000, gen,
		func(in shipIn) int { return shipWithinDays(in.weights, in.days) },
		func(in shipIn) int { return shipBrute(in.weights, in.days) })
}

// ---- LeetCode 981: videodagi kod ----

func TestTimeMap(t *testing.T) {
	m := Constructor()
	m.Set("olma", "12000", 10)
	m.Set("olma", "13500", 20)
	m.Set("olma", "11000", 30)
	m.Set("oʻrik", "30000", 15)
	cases := []struct {
		key  string
		at   int
		want string
	}{
		{"olma", 25, "13500"},
		{"olma", 20, "13500"}, // aynan oʻzgargan payt: yangi narx
		{"olma", 19, "12000"},
		{"olma", 10, "12000"},
		{"olma", 5, ""}, // hali narx yoʻq
		{"olma", 99, "11000"},
		{"oʻrik", 15, "30000"},
		{"oʻrik", 14, ""},
		{"non", 25, ""}, // bunday mahsulot yoʻq
	}
	for _, c := range cases {
		if got := m.Get(c.key, c.at); got != c.want {
			t.Errorf("Get(%q, %d) = %q, %q kutilgan", c.key, c.at, got, c.want)
		}
	}
}

func TestTimeMapStress(t *testing.T) {
	// Har urinish: 0 … 9 ta Set (t qatʼiy oʻsadi, qadam 1 … 3), keyin 0 … 30 oraligʻidagi bitta Get.
	type in struct {
		ts []int
		at int
	}
	gen := func(r *rand.Rand) in {
		ts, cur := []int{}, 0
		for range r.IntN(10) {
			cur += 1 + r.IntN(3)
			ts = append(ts, cur)
		}
		return in{ts, r.IntN(31)}
	}
	build := func(ts []int) (TimeMap, []entry) {
		m, hist := Constructor(), []entry{}
		for _, x := range ts {
			v := fmt.Sprint("narx", x)
			m.Set("olma", v, x)
			hist = append(hist, entry{x, v})
		}
		return m, hist
	}
	stress.Check(t, 981, 2000, gen,
		func(q in) string { m, _ := build(q.ts); return m.Get("olma", q.at) },
		func(q in) string { _, hist := build(q.ts); return getLinear(hist, q.at) })
}

// ---- Vazifa: LeetCode 2187 (TASK.md) ----

func TestVazifaMinimumTime(t *testing.T) {
	cases := []struct {
		time       []int
		totalTrips int
		want       int64
		izoh       string
	}{
		{[]int{3, 5, 8}, 10, 16, "16-daqiqada: 5 + 3 + 2 = 10"},
		{[]int{3, 5, 8}, 1, 3, "birinchi buyurtma: eng tez kuryer"},
		{[]int{7}, 3, 21, "bitta kuryer: 3 × 7"},
		{[]int{2, 2, 2}, 7, 6, "6-daqiqada 9 ta, 5-daqiqada 6 ta"},
		{[]int{1, 10_000_000}, 10_000_000, 10_000_000, "sekin kuryer deyarli yordam bermaydi"},
	}
	for _, c := range cases {
		if got := minimumTime(c.time, c.totalTrips); got != c.want {
			t.Errorf("minimumTime(%v, %d) = %d, %d kutilgan (%s)", c.time, c.totalTrips, got, c.want, c.izoh)
		}
	}
}

func TestVazifaBinarySearch(t *testing.T) {
	// Javob boʻyicha binary search'mi? firstTrue oʻz f chaqiruvlarini sanaydi (firsttrue.go: firstTrueCalls).
	// [1000], 1000 → javob 10⁶: binary search ~20 ta chaqiruv, birma-bir sinash firstTrue'ni chaqirmaydi
	// (yoki 10⁶ marta chaqiradi). Kichik javob: chiziqli yechim ham tez tugaydi, test osilib qolmaydi.
	firstTrueCalls = 0
	if got := minimumTime([]int{1000}, 1000); got != 1_000_000 {
		t.Fatalf("minimumTime([1000], 1000) = %d, 1000000 kutilgan", got)
	}
	if firstTrueCalls < 10 || firstTrueCalls > 64 {
		t.Fatalf("minimumTime([1000], 1000): firstTrue'dagi f %d marta chaqirildi, 10 … 64 kutilgan: javob boʻyicha "+
			"binary search kerak, firstTrue(n, f) bilan; daqiqalarni birma-bir sinash javob 10¹⁴ boʻlganda 10¹⁴ ta tekshiruv",
			firstTrueCalls)
	}
	// Asl chegara: bitta kuryer, 10⁷ daqiqada bitta buyurtma, 10⁷ buyurtma → 10¹⁴ daqiqa (~46 chaqiruv).
	got := minimumTime([]int{10_000_000}, 10_000_000)
	if want := int64(100_000_000_000_000); got != want {
		t.Errorf("minimumTime([10000000], 10000000) = %d, %d kutilgan (javob oraligʻi katta: n'ni qanday tanladingiz?)", got, want)
	}
	// 10⁵ ta sekin kuryer (har biri 10⁷ daqiqa), 10⁷ buyurtma: javob 10⁹. n = (hamma vaqt yigʻindisi) × totalTrips
	// = 10¹² × 10⁷ = 10¹⁹ int'ga sigʻmaydi (eng kattasi ~9,2·10¹⁸, GB-1.03).
	slow := make([]int, 100_000)
	for i := range slow {
		slow[i] = 10_000_000
	}
	if got := minimumTime(slow, 10_000_000); got != 1_000_000_000 {
		t.Errorf("minimumTime(10⁵ × [10000000], 10000000) = %d, 1000000000 kutilgan (n toshib ketmadimi? GB-1.03)", got)
	}
	// 10⁵ ta tez kuryer: javob kichik, lekin har chaqiruv 10⁵ kuryerni koʻradi.
	many := make([]int, 100_000)
	for i := range many {
		many[i] = 1 + i%3
	}
	if got := minimumTime(many, 10_000_000); got != 164 {
		t.Errorf("minimumTime(10⁵ kuryer: 1, 2, 3, 1, 2, 3 …, 10000000) = %d, 164 kutilgan", got)
	}
}

func TestVazifaStress(t *testing.T) {
	type in struct {
		time       []int
		totalTrips int
	}
	gen := func(r *rand.Rand) in { return in{stress.Ints(r, 1+r.IntN(5), 1, 6), 1 + r.IntN(20)} }
	stress.Check(t, 2187, 2000, gen,
		func(q in) int64 { return minimumTime(q.time, q.totalTrips) },
		func(q in) int64 { return minimumTimeLinear(q.time, q.totalTrips) })
}
