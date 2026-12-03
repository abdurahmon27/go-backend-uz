package main

import (
	"dsa/stress"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestRing(t *testing.T) {
	r := NewRing[*int](3)
	if _, ok := r.Pop(); ok {
		t.Fatal("boʻsh Pop: false kutilgan")
	}
	a, b, c, d := 1, 2, 3, 4
	for _, p := range []*int{&a, &b, &c} {
		if !r.Push(p) {
			t.Fatal("sigʻim 3: uchta Push true boʻlishi kerak")
		}
	}
	if r.Push(&d) {
		t.Fatal("toʻla halqa: Push false qaytarishi kerak")
	}
	x, ok := r.Pop()
	if !ok || x != &a || r.buf[0] != nil {
		t.Fatal("Pop birinchi elementni qaytarib, slotni nil qilishi kerak")
	}
	if !r.Push(&d) || r.buf[0] != &d {
		t.Fatal("boʻshagan 0-slotga halqa boʻylab yozilishi kerak")
	}
	if f, _ := r.Front(); f != &b {
		t.Fatal("Front: ikkinchi qoʻshilgan element")
	}
	if l, _ := r.Back(); l != &d {
		t.Fatal("Back: oxirgi qoʻshilgan element")
	}
	var z Ring[int]
	if z.Push(1) {
		t.Fatal("sigʻimi 0 halqa: Push false")
	}
}

// LeetCode 622: oracle — oddiy slice, sigʻim tekshiruvi bilan.
func TestCircularQueueStress(t *testing.T) {
	r := rand.New(rand.NewPCG(622, 622))
	for range 300 {
		k := 1 + r.IntN(5)
		q := Constructor(k)
		var model []int
		for range 200 {
			switch r.IntN(6) {
			case 0, 1:
				v := r.IntN(1001)
				want := len(model) < k
				if want {
					model = append(model, v)
				}
				if got := q.EnQueue(v); got != want {
					t.Fatalf("k=%d EnQueue(%d): %v kutilgan, %v qaytdi", k, v, want, got)
				}
			case 2:
				want := len(model) > 0
				if want {
					model = model[1:]
				}
				if got := q.DeQueue(); got != want {
					t.Fatalf("k=%d DeQueue: %v kutilgan", k, want)
				}
			}
			front, rear := -1, -1
			if len(model) > 0 {
				front, rear = model[0], model[len(model)-1]
			}
			if q.Front() != front || q.Rear() != rear || q.IsEmpty() != (len(model) == 0) || q.IsFull() != (len(model) == k) {
				t.Fatalf("k=%d navbat %v: Front %d Rear %d kutilgan, %d %d qaytdi", k, model, front, rear, q.Front(), q.Rear())
			}
		}
	}
}

func TestSlidingWindow(t *testing.T) {
	for _, tc := range []struct {
		nums []int
		k    int
		want []int
	}{
		{[]int{900, 600, 800, 700, 650, 950}, 3, []int{900, 800, 800, 950}},
		{[]int{5}, 1, []int{5}},
		{[]int{-3, -3, -3}, 2, []int{-3, -3}},
		{[]int{1, 2, 3, 4}, 4, []int{4}},
	} {
		if got := maxSlidingWindow(tc.nums, tc.k); !slices.Equal(got, tc.want) {
			t.Fatalf("%v, k=%d: %v kutilgan, %v qaytdi", tc.nums, tc.k, tc.want, got)
		}
	}
	stress.Check(t, 239, 3000, func(r *rand.Rand) [2][]int {
		a := stress.Ints(r, 1+r.IntN(40), -5, 5)
		return [2][]int{a, {1 + r.IntN(len(a))}}
	}, func(in [2][]int) string { return fmt.Sprint(maxSlidingWindow(in[0], in[1][0])) },
		func(in [2][]int) string { return fmt.Sprint(maxBrute(in[0], in[1][0])) })
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		a := stress.Ints(r, 1+r.IntN(300), -10000, 10000)
		k := 1 + r.IntN(len(a))
		w, _ := bruteCounts(a, k)
		d, cmp, push, pop := dequeCounts(a, k)
		if !slices.Equal(w, maxBrute(a, k)) || !slices.Equal(d, maxSlidingWindow(a, k)) || cmp >= 2*len(a) || push != len(a) || pop > push {
			t.Fatal("sanoq nusxalari asl funksiyalardan farq qiladi yoki deque 2n dan koʻp solishtirdi")
		}
	}
}

// --- TASK.md: cheapestLastMinute ---

// minuteOracle — mustaqil sekin yechim: har i uchun oynani boshidan koʻradi.
func minuteOracle(times []int64, price []int64) []int {
	out := make([]int, len(times))
	for i := range times {
		best := i
		for j := i - 1; j >= 0 && times[j] > times[i]-60; j-- {
			if price[j] < price[best] {
				best = j
			}
		}
		out[i] = best
	}
	return out
}

func checkMinute(t *testing.T, times, price []int64) []int {
	t.Helper()
	n := len(times)
	want := minuteOracle(times, price)
	calls := 0
	ct, cp := slices.Clone(times), slices.Clone(price)
	got := cheapestLastMinute(times, func(a, b int) bool {
		if a < 0 || a >= n || b < 0 || b >= n {
			t.Fatalf("TASK.md: noMore indeksi chegaradan chiqdi: %d, %d (n=%d)", a, b, n)
		}
		calls++
		if calls > 4*n {
			t.Fatalf("TASK.md: %d ta taklifda %d ta noMore chaqiruvi; 4*n dan oshdi — har oynani qayta koʻrmang, monotonic deque ishlating", n, calls)
		}
		return price[a] <= price[b]
	})
	if !slices.Equal(times, ct) || !slices.Equal(price, cp) {
		t.Fatal("TASK.md: kirish oʻzgarmasin")
	}
	if !slices.Equal(got, want) {
		if n <= 40 {
			t.Fatalf("TASK.md: vaqt %v, narx %v uchun %v kutilgan, %v qaytdi", times, price, want, got)
		}
		if len(got) != n {
			t.Fatalf("TASK.md: n=%d ta taklif uchun %d ta javob kutilgan, %d qaytdi", n, n, len(got))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("TASK.md: n=%d, %d-taklif (vaqt %d): indeks %d kutilgan, %d qaytdi", n, i, times[i], want[i], got[i])
			}
		}
	}
	return got
}

func TestCheapestLastMinute(t *testing.T) {
	for _, tc := range []struct{ times, price []int64 }{
		{[]int64{0, 10, 30, 65, 70, 100}, []int64{900, 600, 800, 700, 950, 990}},
		{[]int64{0, 60, 120}, []int64{1, 1, 1}},
		{[]int64{5, 5, 5}, []int64{7, 7, 7}},
		{[]int64{0, 1, 2, 3}, []int64{4, 3, 2, 1}},
		{[]int64{0, 59, 60}, []int64{100, 200, 300}},
		{[]int64{0, 1, 100}, []int64{1, 2, 3}},
		{[]int64{-120, -61, -60, 0}, []int64{-5, 3, 3, 2}},
		{nil, nil},
	} {
		checkMinute(t, tc.times, tc.price)
	}
}

func TestCheapestLastMinuteStress(t *testing.T) {
	stress.Check(t, 60, 3000, func(r *rand.Rand) [2][]int64 {
		n := r.IntN(40)
		times, price := make([]int64, n), make([]int64, n)
		now := int64(r.IntN(100))
		for i := range n {
			now += int64(r.IntN(31))
			times[i], price[i] = now, int64(r.IntN(7)-3)
		}
		return [2][]int64{times, price}
	}, func(in [2][]int64) string { return fmt.Sprint(checkMinute(t, in[0], in[1])) },
		func(in [2][]int64) string { return fmt.Sprint(minuteOracle(in[0], in[1])) })
}

// Ish hajmi, ikki xil vaqt: (1) 4096 taklif 0…40 soniyada — oyna butun kirish; (2) har soniyada bitta
// taklif — oyna 60 taklif boʻylab haqiqatan suriladi. Narxlar teng, oʻsuvchi, kamayuvchi va arra shaklida.
// Har oynani qayta koʻradigan yoki eng arzoni eskirganda oynani qayta koʻradigan yechim 4n chegarasida
// rad etiladi; vaqt oʻlchanmaydi.
func TestCheapestLastMinuteWork(t *testing.T) {
	for _, mode := range []string{"equal", "rising", "falling", "saw", "slide-equal", "slide-rising", "slide-falling", "slide-saw"} {
		n := 4096
		times, price := make([]int64, n), make([]int64, n)
		for i := range n {
			times[i] = int64(i / 100)
			if strings.HasPrefix(mode, "slide-") {
				times[i] = int64(i)
			}
			switch strings.TrimPrefix(mode, "slide-") {
			case "rising":
				price[i] = int64(i)
			case "falling":
				price[i] = int64(n - i)
			case "saw":
				price[i] = int64(i % 37)
			}
		}
		checkMinute(t, times, price)
	}
}
