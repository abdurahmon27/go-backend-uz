package main

import (
	"dsa/stress"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestStack(t *testing.T) {
	var s Stack[*int]
	if x, ok := s.Pop(); ok || x != nil {
		t.Fatal("bo'sh Pop: nil,false kutilgan")
	}
	if _, ok := s.Peek(); ok {
		t.Fatal("bo'sh Peek: false kutilgan")
	}
	a, b := 4, 9
	s.Push(&a)
	s.Push(&b)
	if s.Len() != 2 {
		t.Fatal("ikkita element kutilgan")
	}
	x, ok := s.Pop()
	if !ok || x != &b {
		t.Fatal("oxirgi qo'shilgan pointer qaytishi kerak")
	}
	if s.data[:cap(s.data)][1] != nil {
		t.Fatal("Pop olingan slotni nil qilishi kerak")
	}
	x, ok = s.Peek()
	if !ok || x != &a {
		t.Fatal("Peek birinchi pointer bo'lishi kerak")
	}
}
func TestProblems(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want bool
	}{{"", true}, {"{[()()]}", true}, {"{[(])}", false}, {"]", false}, {"((", false}, {"x", false}} {
		if got := isValid(tc.s); got != tc.want {
			t.Fatalf("%q uchun %v kutilgan, %v qaytdi", tc.s, tc.want, got)
		}
	}
	s := Constructor()
	s.Push(7)
	s.Push(2)
	s.Push(2)
	s.Push(9)
	for _, want := range []int{2, 2, 2, 7} {
		if got := s.GetMin(); got != want {
			t.Fatalf("minimum %d kutilgan, %d qaytdi", want, got)
		}
		s.Pop()
	}
	s.Push(-2147483648)
	s.Push(2147483647)
	if s.Top() != 2147483647 || s.GetMin() != -2147483648 {
		t.Fatal("int32 chegaralari noto'g'ri")
	}
	for _, a := range [][]int{nil, {58}, {58, 58}, {58, 61, 59, 64}, {100, 30, 30, 100}} {
		if got, want := dailyTemperatures(a), dailyBrute(a); !slices.Equal(got, want) {
			t.Fatalf("%v uchun %v kutilgan, %v qaytdi", a, want, got)
		}
	}
}
func TestDailyStress(t *testing.T) {
	stress.Check(t, 739, 2000, func(r *rand.Rand) []int { return stress.Ints(r, r.IntN(65), 30, 100) },
		func(a []int) string { return fmt.Sprint(dailyTemperatures(a)) }, func(a []int) string { return fmt.Sprint(dailyBrute(a)) })
}
func TestBracketAndMinStress(t *testing.T) {
	r := rand.New(rand.NewPCG(20, 155))
	for range 1000 {
		var b strings.Builder
		for range r.IntN(40) {
			b.WriteByte("()[]{}"[r.IntN(6)])
		}
		s := b.String()
		reduced := s
		for {
			next := strings.NewReplacer("()", "", "[]", "", "{}", "").Replace(reduced)
			if next == reduced {
				break
			}
			reduced = next
		}
		if got := isValid(s); got != (reduced == "") {
			t.Fatalf("qavs %q: oracle bilan farq", s)
		}
	}
	s := Constructor()
	var values []int
	for range 4000 {
		if len(values) == 0 || r.IntN(3) != 0 {
			x := r.IntN(21) - 10
			values = append(values, x)
			s.Push(x)
		} else {
			values = values[:len(values)-1]
			s.Pop()
		}
		if len(values) > 0 && (s.GetMin() != slices.Min(values) || s.Top() != values[len(values)-1]) {
			t.Fatal("MinStack oracle bilan farq")
		}
	}
}
func spanOracle(a []int64) []int {
	out := make([]int, len(a))
	for i := range a {
		out[i] = 1
		for j := i - 1; j >= 0 && a[j] <= a[i]; j-- {
			out[i]++
		}
	}
	return out
}
func checkSpan(t *testing.T, a []int64) []int {
	t.Helper()
	want := spanOracle(a)
	calls := 0
	original := slices.Clone(a)
	got := priceSpan(len(a), func(old, current int) bool {
		if old < 0 || old >= len(a) || current < 0 || current >= len(a) {
			t.Fatalf("taqqoslash indeksi chegaradan chiqdi: %d,%d", old, current)
		}
		calls++
		if calls > 4*len(a) {
			t.Fatalf("TASK.md: %d kunda %d ta taqqoslash; 4*n chegaradan oshdi, monotonic stack ishlating", len(a), calls)
		}
		return a[old] <= a[current]
	})
	if !slices.Equal(a, original) {
		t.Fatal("TASK.md: kirish narxlari o'zgarmasin")
	}
	if !slices.Equal(got, want) {
		if len(a) <= 16 {
			t.Fatalf("TASK.md: narxlar %v uchun span %v kutilgan, %v qaytdi", a, want, got)
		}
		t.Fatalf("TASK.md: n=%d uchun span oracle bilan teng bo'lishi kerak", len(a))
	}
	return got
}
func TestPriceSpan(t *testing.T) {
	for _, a := range [][]int64{nil, {700}, {700, 700}, {900, 600, 800, 800, 1000}, {-3, -2, -2, -5}, {2147483649, 2147483648, 2147483650}} {
		checkSpan(t, a)
	}
}
func TestPriceSpanStress(t *testing.T) {
	stress.Check(t, 901, 2000, func(r *rand.Rand) []int64 {
		a := make([]int64, r.IntN(65))
		for i := range a {
			a[i] = int64(r.IntN(11) - 5)
		}
		return a
	},
		func(a []int64) string { return fmt.Sprint(checkSpan(t, a)) }, func(a []int64) string { return fmt.Sprint(spanOracle(a)) })
}
func TestPriceSpanWork(t *testing.T) {
	// Oracle remains modest. The callback bound, not elapsed time, rejects a nested scan.
	for _, mode := range []string{"equal", "rising", "falling", "saw"} {
		a := make([]int64, 2048)
		for i := range a {
			switch mode {
			case "rising":
				a[i] = int64(i)
			case "falling":
				a[i] = int64(len(a) - i)
			case "saw":
				a[i] = int64(i % 31)
			}
		}
		checkSpan(t, a)
	}
}
