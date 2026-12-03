package main

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"

	"dsa/stress"
)

// Bu fayl videodagi yechimlarni va TASK.md vazifasini tekshiradi. Uni oʻzgartirmang.
// Hamma tekshiruv deterministik: misollar, chekka holatlar va qatʼiy seed'li tasodifiy
// kirishlarda sekin oracle (oracle.go) bilan solishtirish. Vaqt hech qayerda oʻlchanmaydi.

var prices = []int{1200, 2500, 3100, 4000, 5200, 6400, 7700}

// ---- LeetCode 704 va 35: videodagi kod ----

func TestSearch(t *testing.T) {
	cases := []struct {
		nums          []int
		target        int
		want, wantIns int
	}{
		{prices, 5200, 4, 4},
		{prices, 3000, -1, 2},
		{prices, 4500, -1, 4},
		{prices, 1200, 0, 0},
		{prices, 7700, 6, 6},
		{prices, 900, -1, 0},  // hammasidan kichik
		{prices, 9000, -1, 7}, // hammasidan katta: len(nums)
		{[]int{5}, 5, 0, 0},
		{[]int{5}, 7, -1, 1},
		{[]int{-9, -3, 0, 4}, -3, 1, 1},
		{[]int{}, 1, -1, 0},
	}
	for _, c := range cases {
		if got := search(c.nums, c.target); got != c.want {
			t.Errorf("search(%v, %d) = %d, %d kutilgan", c.nums, c.target, got, c.want)
		}
		if got := searchInsert(c.nums, c.target); got != c.wantIns {
			t.Errorf("searchInsert(%v, %d) = %d, %d kutilgan", c.nums, c.target, got, c.wantIns)
		}
	}
}

type query struct {
	nums   []int
	target int
}

// sortedQuery: 0 … 12 uzunlikdagi saralangan slice, qiymatlar −3 … 3 (takrorlar koʻp),
// target −4 … 4 (chegaradan tashqari ham). Kichik oraliq chekka holatlarni tez topadi (DSA-A.07).
func sortedQuery(r *rand.Rand) query {
	nums := stress.Ints(r, r.IntN(13), -3, 3)
	slices.Sort(nums)
	return query{nums, -4 + r.IntN(9)}
}

// distinctQuery: takrorsiz saralangan slice (LeetCode 704/35 sharti).
func distinctQuery(r *rand.Rand) query {
	q := sortedQuery(r)
	return query{slices.Compact(q.nums), q.target}
}

func TestSearchStress(t *testing.T) {
	stress.Check(t, 6, 2000, sortedQuery,
		func(q query) int { return lowerBound(q.nums, q.target) },
		func(q query) int { return lowerBoundLinear(q.nums, q.target) })
	stress.Check(t, 704, 2000, distinctQuery,
		func(q query) int { return search(q.nums, q.target) },
		func(q query) int { return searchLinear(q.nums, q.target) })
}

// ---- Vazifa, 1-qism: firstTrue (TASK.md) ----

// counter f'ning chaqiruvlarini sanaydi va f oraliqdan tashqarida yoki haddan koʻp chaqirilsa,
// testni Oʻzbekcha xabar bilan toʻxtatadi (i <= j kabi xato sikl testni osib qoʻymasin).
type counter struct {
	t     *testing.T
	n     int
	calls int
}

func (c *counter) pred(first int) func(int) bool {
	return func(x int) bool {
		c.calls++
		if x < 0 || x >= c.n {
			c.t.Fatalf("firstTrue(%d, f): f(%d) chaqirildi, lekin f faqat 0 … n−1 uchun chaqirilishi kerak (oʻrta oraliqdan chiqdi: toshish yoki i <= j?)", c.n, x)
		}
		if c.calls > 200 {
			c.t.Fatalf("firstTrue(%d, f): f 200 martadan koʻp chaqirildi; binary search'ga koʻpi bilan 64 ta yetadi (chiziqli sikl yoki tugamaydigan sikl: shart i < j va j = h mos keladimi?)", c.n)
		}
		return x >= first
	}
}

func TestVazifaFirstTrue(t *testing.T) {
	cases := []struct {
		n, first int // f(x) = x >= first; first >= n boʻlsa, hech qayerda rost emas
		izoh     string
	}{
		{10, 3, "oʻrtada"},
		{10, 0, "hammasi true"},
		{10, 10, "hammasi false: javob n"},
		{1, 0, "bitta element, true"},
		{1, 1, "bitta element, false"},
		{0, 0, "boʻsh oraliq: f umuman chaqirilmaydi"},
		{1 << 20, 777_777, "million: koʻpi bilan 21 chaqiruv"},
		{math.MaxInt, 7_000_000_000_000_000_000, "0 … math.MaxInt: i+j toshadi (videodagi toshish)"},
		{math.MaxInt, math.MaxInt - 1, "eng oxirgi son"},
	}
	for _, c := range cases {
		cnt := &counter{t: t, n: c.n}
		got := firstTrue(c.n, cnt.pred(c.first))
		want := min(c.first, c.n)
		if got != want {
			t.Errorf("firstTrue(%d, x >= %d) = %d, %d kutilgan (%s)", c.n, c.first, got, want, c.izoh)
			continue
		}
		// Deterministik murakkablik tekshiruvi: binary search ⌊log₂ n⌋ + 1 dan koʻp chaqirmaydi.
		if limit := bits.Len(uint(c.n)); cnt.calls > limit {
			t.Errorf("firstTrue(%d, x >= %d): f %d marta chaqirildi, koʻpi bilan %d boʻlishi kerak (binary search, %s)", c.n, c.first, cnt.calls, limit, c.izoh)
		}
	}
}

// ---- Vazifa, 2-qism: LeetCode 34 (TASK.md) ----

func TestVazifaSearchRange(t *testing.T) {
	cases := []struct {
		nums   []int
		target int
		want   []int
		izoh   string
	}{
		{[]int{1200, 1500, 1500, 1500, 2000, 3500}, 1500, []int{1, 3}, "1500 uch marta: 1, 2, 3-indekslarda"},
		{[]int{1200, 1500, 1500, 1500, 2000, 3500}, 1800, []int{-1, -1}, "1800 yoʻq"},
		{[]int{1200, 1500, 1500, 1500, 2000, 3500}, 3500, []int{5, 5}, "oxirgi element, bir marta"},
		{[]int{1200, 1500, 1500, 1500, 2000, 3500}, 1200, []int{0, 0}, "birinchi element"},
		{[]int{7, 7, 7, 7}, 7, []int{0, 3}, "hammasi bir xil"},
		{[]int{7, 7, 7, 7}, 8, []int{-1, -1}, "hammasidan katta"},
		{[]int{7, 7, 7, 7}, 6, []int{-1, -1}, "hammasidan kichik"},
		{[]int{4}, 4, []int{0, 0}, "bitta element"},
		{[]int{}, 4, []int{-1, -1}, "boʻsh slice"},
		{[]int{-5, -5, 0, 3, 3}, -5, []int{0, 1}, "manfiy narx (chegirma)"},
		{[]int{1, math.MaxInt, math.MaxInt}, math.MaxInt, []int{1, 2}, "bizning kengaytma, asl masalada |x| ≤ 10⁹: eng katta int, target+1 toshib ketadi (GB-1.03)"},
	}
	for _, c := range cases {
		got := searchRange(c.nums, c.target)
		if !slices.Equal(got, c.want) {
			t.Errorf("searchRange(%v, %d) = %v, %v kutilgan (%s)", c.nums, c.target, got, c.want, c.izoh)
		}
	}
}

func TestVazifaSearchRangeStress(t *testing.T) {
	// stress.Check javoblarni == bilan solishtiradi; []int comparable emas, shuning uchun matn qilamiz.
	asText := func(f func([]int, int) []int) func(query) string {
		return func(q query) string { return fmt.Sprint(f(slices.Clone(q.nums), q.target)) }
	}
	stress.Check(t, 34, 2000, sortedQuery, asText(searchRange), asText(searchRangeLinear))
}
