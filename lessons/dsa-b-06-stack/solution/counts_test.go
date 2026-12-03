package main

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestCountedCopies(t *testing.T) {
	r := rand.New(rand.NewPCG(739, 20))
	for range 1000 {
		a := make([]int, r.IntN(100))
		for i := range a {
			a[i] = 30 + r.IntN(71)
		}
		for _, mono := range []bool{false, true} {
			out, c, p, q := dailyCounts(a, mono)
			if !slices.Equal(out, dailyTemperatures(a)) {
				t.Fatal("sanoq nusxasi farq qiladi")
			}
			if mono && (c > 2*len(a) || p != len(a) || q > len(a)) {
				t.Fatal("chiziqli sanoq chegarasi buzildi")
			}
		}
	}
}
