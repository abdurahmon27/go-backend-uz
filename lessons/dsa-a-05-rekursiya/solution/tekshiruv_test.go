package main

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"dsa/stress"
)

// Bu fayl videodagi kodni va TASK.md vazifasini tekshiradi. Uni oʻzgartirmang.
// Hamma tekshiruv deterministik: misollar, sanoqlar (calls, muls, mulMods) va qatʼiy seed'li
// tasodifiy kirishlarda oracle bilan solishtirish. Vaqt hech qayerda oʻlchanmaydi.

// --- Video: LeetCode 509 va 50 ---

// fibLoop — oracle: sikl bilan, rekursiyasiz (fib bilan kod boʻlishmaydi).
func fibLoop(n int) int {
	a, b := 0, 1
	for range n {
		a, b = b, a+b
	}
	return a
}

func TestFib509(t *testing.T) {
	for _, c := range []struct{ n, want int }{{0, 0}, {1, 1}, {7, 13}, {10, 55}, {30, 832040}} {
		if got := fib(c.n); got != c.want {
			t.Errorf("fib(%d) = %d, %d kutilgan", c.n, got, c.want)
		}
		if got := fibMemo(c.n); got != c.want {
			t.Errorf("fibMemo(%d) = %d, %d kutilgan", c.n, got, c.want)
		}
	}
	stress.Check(t, 509, 200, func(r *rand.Rand) int { return r.IntN(31) }, fibMemo, fibLoop)
}

func TestFibChaqiruvlar(t *testing.T) {
	for _, n := range []int{1, 2, 10, 40, 90} {
		calls = 0
		fibMemo(n)
		if calls != 2*n-1 {
			t.Errorf("fibMemo(%d): %d chaqiruv, 2n-1 = %d kutilgan (har fib(i) bir marta hisoblanadi)", n, calls, 2*n-1)
		}
	}
	calls = 0
	fib(30)
	if calls != 2*fibLoop(31)-1 {
		t.Errorf("fib(30): %d chaqiruv, 2·fib(31)-1 = %d kutilgan", calls, 2*fibLoop(31)-1)
	}
}

func TestPow50(t *testing.T) {
	cases := []struct {
		x    float64
		n    int
		want float64
	}{{3, 4, 81}, {2, -3, 0.125}, {1.5, 3, 3.375}, {-2, 3, -8}, {7, 0, 1}, {1, math.MinInt32, 1}, {-1, math.MaxInt32, -1}}
	for _, c := range cases {
		if got := myPow(c.x, c.n); got != c.want {
			t.Errorf("myPow(%v, %d) = %v, %v kutilgan", c.x, c.n, got, c.want)
		}
	}
	r := rand.New(rand.NewPCG(50, 50))
	for i := range 300 {
		x, n := 0.5+r.Float64(), r.IntN(201)-100
		got, want := myPow(x, n), powLoop(x, n)
		if math.Abs(got-want) > 1e-9*math.Abs(want) {
			t.Fatalf("seed 50, %d-urinish: myPow(%v, %d) = %v, powLoop %v", i+1, x, n, got, want)
		}
	}
}

func TestPowKopaytirishlar(t *testing.T) {
	for _, n := range []int{1, 2, 1000, 1 << 20, math.MaxInt32} {
		muls = 0
		myPow(1.0000001, n)
		if limit := 2 * bits.Len(uint(n)); muls > limit {
			t.Errorf("myPow(x, %d): %d koʻpaytirish, ≤ %d kutilgan (O(log n))", n, muls, limit)
		}
	}
}

// --- Vazifa: LeetCode 1922 (TASK.md) ---

// goodLoop — oracle: oddiy sikl, oddiy koʻpaytirish (mulMod'siz).
func goodLoop(n int64) int {
	r := int64(1)
	for i := range n {
		if i%2 == 0 {
			r = r * 5 % Mod
		} else {
			r = r * 4 % Mod
		}
	}
	return int(r)
}

// goodBig — katta n uchun oracle: math/big bilan 5^⌈n/2⌉ · 4^⌊n/2⌋ mod Mod.
func goodBig(n int64) int {
	m := big.NewInt(Mod)
	a := new(big.Int).Exp(big.NewInt(5), big.NewInt((n+1)/2), m)
	b := new(big.Int).Exp(big.NewInt(4), big.NewInt(n/2), m)
	return int(a.Mul(a, b).Mod(a, m).Int64())
}

// countLimited countGoodNumbers(n) ni mulMod chegarasi bilan chaqiradi.
func countLimited(n int64, limit int) (got, used int, stopped bool) {
	mulMods, mulModLimit = 0, limit
	defer func() {
		mulModLimit = 0
		if r := recover(); r != nil {
			if err, ok := r.(error); ok && errors.Is(err, errTooManyMuls) {
				used, stopped = mulMods, true
				return
			}
			panic(r)
		}
	}()
	got = countGoodNumbers(n)
	return got, mulMods, false
}

func TestVazifaMisollar(t *testing.T) {
	// Bizning misollar: 2 xona — juft raqam, keyin tub raqam: 5 · 4 = 20 ta kod ("25", "07", …).
	for _, c := range []struct {
		n    int64
		want int
	}{{2, 20}, {3, 100}, {5, 2000}, {6, 8000}, {10, 3_200_000}} {
		if got := countGoodNumbers(c.n); got != c.want {
			t.Errorf("countGoodNumbers(%d) = %d, %d kutilgan", c.n, got, c.want)
		}
	}
	stress.Check(t, 1922, 300, func(r *rand.Rand) int64 { return 1 + r.Int64N(3000) }, countGoodNumbers, goodLoop)
}

func TestVazifaLogN(t *testing.T) {
	for _, n := range []int64{1_000_000, 999_999_999_999_999, 1_000_000_000_000_000} {
		limit := 4 * (bits.Len64(uint64(n)) + 1)
		got, used, stopped := countLimited(n, limit)
		if stopped {
			t.Fatalf("n = %d: mulMod %d martadan koʻp chaqirildi — yechim O(n). Daraja har qadamda yarmiga boʻlinsin: O(log n) koʻpaytirish (TASK.md)", n, limit)
		}
		// Har qanday tez daraja kamida ~log₂ n marta kvadratga oshiradi. Kamroq mulMod — koʻpaytirishlar
		// mulMod'dan tashqarida (a * b % Mod) qilingan: sanoq ishni koʻrsatmaydi.
		if low := bits.Len64(uint64(n)) - 2; used < low {
			t.Fatalf("n = %d: mulMod %d marta chaqirildi, kamida %d kutilgan — har koʻpaytirish mulMod orqali boʻlsin (TASK.md)", n, used, low)
		}
		if want := goodBig(n); got != want {
			t.Errorf("countGoodNumbers(%d) = %d, %d kutilgan (%d ta mulMod)", n, got, want, used)
		}
	}
}
