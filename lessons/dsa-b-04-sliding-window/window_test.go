package main

import (
	"dsa/stress"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestWindowExamples(t *testing.T) {
	for _, c := range []struct {
		s    string
		want int
	}{{"", 0}, {"x", 1}, {"nonvoy", 4}, {"non", 2}, {"nn", 1}, {"abcbda", 4}, {"N n", 3}, {"abba", 2}} {
		if got := lengthOfLongestSubstring(c.s); got != c.want {
			t.Fatalf("%q: uzunlik %d kutilgan, %d qaytdi", c.s, c.want, got)
		}
	}
	for _, c := range []struct{ s, w, want string }{{"NONXON", "NNO", "NON"}, {"non", "nn", "non"}, {"NNO", "NNN", ""}, {"aA", "A", "A"}, {"", "A", ""}, {"ABC", "", ""}, {"ABBC", "BC", "BC"}, {"AAAAB", "AAB", "AAB"}, {"XAZBYA", "AB", "AZB"}} {
		if got := minWindow(c.s, c.w); got != c.want {
			t.Fatalf("s=%q t=%q: %q kutilgan, %q qaytdi", c.s, c.w, c.want, got)
		}
	}
}
func TestWindowStress(t *testing.T) {
	text := func(r *rand.Rand, n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = "Aa B"[r.IntN(4)]
		}
		return string(b)
	}
	stress.Check(t, 76, 2000, func(r *rand.Rand) [2]string { return [2]string{text(r, r.IntN(15)), text(r, r.IntN(6))} },
		func(x [2]string) string { return minWindow(x[0], x[1]) }, func(x [2]string) string { return minWindowBrute(x[0], x[1]) })
	stress.Check(t, 3, 2000, func(r *rand.Rand) string { return text(r, r.IntN(30)) }, lengthOfLongestSubstring, longestBrute)
}
func TestCountedWindow(t *testing.T) {
	for n := 256; n <= 16384; n *= 2 {
		s := make([]byte, n)
		for i := range s {
			s[i] = 'A'
		}
		a, b := longestSteps(string(s))
		if a != n || b > n {
			t.Fatal("ikki indeks orqaga yurdi")
		}
		target, add, remove := windowSteps(string(s), string(s))
		if target != n || add != n || remove > n {
			t.Fatal("oyna qadam chegarasidan oshdi")
		}
	}
}

func TestRecentErrors(t *testing.T) {
	for _, c := range []struct {
		in   []int64
		want []int
	}{
		{nil, []int{}}, {[]int64{0, 59, 60}, []int{1, 2, 2}},
		{[]int64{10, 10, 70}, []int{1, 2, 1}},
		{[]int64{0, 1000}, []int{1, 1}},
	} {
		if got := recentErrorCounts(c.in); !slices.Equal(got, c.want) {
			t.Fatalf("vaqtlar %v: %v kutilgan, %v qaytdi", c.in, c.want, got)
		}
	}
}
