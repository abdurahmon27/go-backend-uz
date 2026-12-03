package dsa

import (
	"math/rand/v2"
	"slices"
	"testing"

	"dsa/stress"
)

func TestRange(t *testing.T) {
	for _, nums := range [][]int{{7}, {4, -2, 6, 0, 3}, {0, 0}, {100000, -100000, 100000}} {
		a := Constructor(nums)
		for l := range nums {
			for r := l; r < len(nums); r++ {
				if got, want := a.SumRange(l, r), sumBrute(nums, l, r); got != want {
					t.Fatalf("%v, [%d,%d]: %d kutilgan, %d qaytdi", nums, l, r, want, got)
				}
			}
		}
	}
	nums := []int{4, -2, 6}
	a := Constructor(nums)
	nums[0] = 900
	if got := a.SumRange(0, 2); got != 8 {
		t.Fatalf("snapshot 8 boʻlishi kerak, %d qaytdi", got)
	}
	p := RevenuePrefix([]int64{5000000000, -1000000000, 7000000000})
	if got := p[3] - p[1]; got != 6000000000 {
		t.Fatalf("tushum int64: 6000000000 kutilgan, %d qaytdi", got)
	}
}

func TestSubarray(t *testing.T) {
	for _, tc := range []struct {
		a       []int
		k, want int
	}{
		{nil, 0, 0}, {[]int{0}, 0, 1}, {[]int{0, 0, 0}, 0, 6},
		{[]int{4, -4, 4}, 4, 3}, {[]int{-2, 3, -1, 2}, 2, 3},
	} {
		if got := subarraySum(tc.a, tc.k); got != tc.want {
			t.Fatalf("%v k=%d: %d kutilgan, %d qaytdi", tc.a, tc.k, tc.want, got)
		}
	}
	type input struct {
		a []int
		k int
	}
	stress.Check(t, 560, 2000, func(r *rand.Rand) input {
		return input{stress.Ints(r, r.IntN(30), -4, 4), r.IntN(17) - 8}
	}, func(in input) int { return subarraySum(in.a, in.k) },
		func(in input) int { return subarrayBrute(in.a, in.k) })
}

func TestProduct(t *testing.T) {
	for _, a := range [][]int{nil, {7}, {3, 0, -2, 4}, {0, 2, 0}, {-1, -1, 1}, {2, 3, 5}, {30, 30, 30, 30}} {
		if got, want := productExceptSelf(a), productBrute(a); !slices.Equal(got, want) {
			t.Fatalf("%v: %v kutilgan, %v qaytdi", a, want, got)
		}
	}
	stress.Check(t, 238, 2000, func(r *rand.Rand) []int { return stress.Ints(r, r.IntN(10), -3, 3) },
		func(a []int) bool { return slices.Equal(productExceptSelf(a), productBrute(a)) }, func([]int) bool { return true })
}

func quotaOracle(n int, updates []Update) []int64 {
	out := make([]int64, n)
	for _, u := range updates {
		for i := u.Left; i <= u.Right; i++ {
			out[i] += u.Delta
		}
	}
	return out
}

func TestQuota(t *testing.T) {
	for _, tc := range []struct {
		n int
		u []Update
	}{
		{0, nil}, {4, nil}, {1, []Update{{0, 0, 7}}},
		{5, []Update{{1, 3, 7}, {2, 4, -2}}},
		{2, []Update{{0, 1, 5000000000}, {0, 0, -2}, {1, 1, 3}}},
	} {
		want := quotaOracle(tc.n, tc.u)
		before := slices.Clone(tc.u)
		got := ApplyQuota(tc.n, tc.u)
		if !slices.Equal(tc.u, before) {
			t.Fatalf("TASK.md: updates oʻzgarmasligi kerak: oldin %v, keyin %v", before, tc.u)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("TASK.md: kvota n=%d, oʻzgarishlar=%v: %v kutilgan, %v qaytdi", tc.n, tc.u, want, got)
		}
	}
	type input struct {
		n int
		u []Update
	}
	stress.Check(t, 305, 2000, func(r *rand.Rand) input {
		n := 1 + r.IntN(25)
		u := make([]Update, r.IntN(30))
		for i := range u {
			l := r.IntN(n)
			u[i] = Update{l, l + r.IntN(n-l), int64(r.IntN(21) - 10)}
		}
		return input{n, u}
	}, func(in input) bool {
		work := slices.Clone(in.u)
		got := ApplyQuota(in.n, work)
		return slices.Equal(got, quotaOracle(in.n, in.u)) && slices.Equal(work, in.u)
	},
		func(input) bool { return true })
}

// Limit oracle har kunni barcha updateʼlar bilan alohida hisoblaydi.
func firstOverOracle(n int, updates []Update, limit int64) int {
	for day := range n {
		var quota int64
		for _, u := range updates {
			if u.Left <= day && day <= u.Right {
				quota += u.Delta
			}
		}
		if quota > limit {
			return day
		}
	}
	return -1
}

func TestFirstOverQuota(t *testing.T) {
	for _, tc := range []struct {
		n     int
		u     []Update
		limit int64
	}{
		{0, nil, 0}, {4, nil, 0}, {1, []Update{{0, 0, 7}}, 6},
		{1, []Update{{0, 0, 7}}, 7}, // teng boʻlsa oshmagan.
		{5, []Update{{1, 3, 7}, {2, 4, -2}}, 6},
		{3, []Update{{0, 2, 10}, {0, 1, -10}}, 5}, // faqat yakuniy holat; javob oxirgi kun.
		{2, []Update{{0, 1, 5000000000}, {0, 0, -2}}, 4999999999},
	} {
		want := firstOverOracle(tc.n, tc.u, tc.limit)
		before := slices.Clone(tc.u)
		got := FirstOverQuota(tc.n, tc.u, tc.limit)
		if !slices.Equal(tc.u, before) {
			t.Fatalf("TASK.md: updates oʻzgarmasin: oldin %v, keyin %v", before, tc.u)
		}
		if got != want {
			t.Fatalf("TASK.md: n=%d, updates=%v, limit=%d: birinchi oshgan kun %d kutilgan, %d qaytdi", tc.n, tc.u, tc.limit, want, got)
		}
	}
	type input struct {
		n     int
		u     []Update
		limit int64
	}
	stress.Check(t, 3505, 2000, func(r *rand.Rand) input {
		n := r.IntN(26)
		u := []Update{}
		if n > 0 {
			for range r.IntN(30) {
				l := r.IntN(n)
				u = append(u, Update{l, l + r.IntN(n-l), int64(r.IntN(21) - 10)})
			}
		}
		return input{n, u, int64(r.IntN(31))}
	}, func(in input) bool {
		work := slices.Clone(in.u)
		got := FirstOverQuota(in.n, work, in.limit)
		return got == firstOverOracle(in.n, in.u, in.limit) && slices.Equal(work, in.u)
	}, func(input) bool { return true })
}
