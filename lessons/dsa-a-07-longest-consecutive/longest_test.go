package main

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"dsa/stress"
)

// Videodagi testlar: qoʻlda yozilgan misollar, stress test (oracle — longestBrute) va fuzz test.
// Vazifa tekshiruvi alohida: tekshiruv_test.go.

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
	impls := []struct {
		name string
		f    func([]int) int
	}{
		{"longestBrute", longestBrute},
		{"longestSort", longestSort},
		{"longestConsecutive", longestConsecutive},
	}
	for _, impl := range impls {
		for _, m := range misollar {
			if got := impl.f(m.nums); got != m.want {
				t.Errorf("%s(%v) = %d, %d kutilgan", impl.name, m.nums, got, m.want)
			}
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
			stress.Check(t, 2, 1000, gen, longestConsecutive, longestBrute)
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
		if got, want := longestConsecutive(nums), longestBrute(nums); got != want {
			t.Errorf("longestConsecutive: kirish %v: javob %d, oracle %d", nums, got, want)
		}
	})
}

// kunlar fuzzer bergan baytlarni kunlarga aylantiradi: har bayt bitta kun, 0 … 255.
// f.Fuzz faqat oddiy turlarni oladi ([]byte, string, int, …), []int'ni emas.
// Koʻpi bilan 32 kun: oracle O(n³), uzun kirishda fuzzer sekinlashadi («fuzz target should be fast», go doc testing.F.Fuzz);
// tartib va takror xatolari qisqa kirishda ham chiqadi.
func kunlar(data []byte) []int {
	data = data[:min(len(data), 32)]
	nums := make([]int, len(data))
	for i, b := range data {
		nums[i] = int(b)
	}
	return nums
}
