package main

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"dsa/stress"
)

var misollar = []struct {
	nums []int
	want int
}{
	{[]int{5, 1, 9, 3, 2, 4, 9}, 5}, // 1 2 3 4 5
	{[]int{}, 0},
	{[]int{7}, 1},
	{[]int{-2, -1, 0, 10}, 3}, // manfiy kunlar ham son
}

func TestMisollar(t *testing.T) {
	for _, m := range misollar {
		if got := longestSort(m.nums); got != m.want {
			t.Errorf("longestSort(%v) = %d, %d kutilgan", m.nums, got, m.want)
		}
	}
}

func TestStress(t *testing.T) {
	for _, hi := range []int{10, 1_000_000_000} {
		gen := func(r *rand.Rand) []int {
			return stress.Ints(r, r.IntN(12), 0, hi)
		}
		t.Run(fmt.Sprint(hi), func(t *testing.T) {
			stress.Check(t, 1, 1000, gen, longestSort, longestBrute)
		})
	}
}

func FuzzLongest(f *testing.F) {
	f.Add([]byte{5, 1, 9, 3, 2, 4, 9})
	f.Fuzz(func(t *testing.T, data []byte) {
		nums := kunlar(data)
		if got, want := longestSort(nums), longestBrute(nums); got != want {
			t.Errorf("kirish %v: javob %d, oracle %d", nums, got, want)
		}
	})
}

// kunlar: har bayt bitta kun, 0 … 255; koʻpi bilan 32 kun (oracle O(n³), fuzz target tez boʻlsin).
func kunlar(data []byte) []int {
	data = data[:min(len(data), 32)]
	nums := make([]int, len(data))
	for i, b := range data {
		nums[i] = int(b)
	}
	return nums
}
