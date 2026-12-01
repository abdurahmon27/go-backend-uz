package sikl

import (
	"fmt"
	"testing"
)

// worstCase va twoSumBrute — dsa-a-02-two-sum'dagi nusxa (quiz: tayyorlash sikl ichida).
func worstCase(n int) ([]int, int) {
	nums := make([]int, n)
	for i := range nums {
		nums[i] = 100_000 + 500*i
	}
	return nums, nums[n-2] + nums[n-1]
}

func twoSumBrute(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}

// Toʻgʻri: tayyorlash sikldan oldin.
func BenchmarkTashqarida(b *testing.B) {
	for _, n := range []int{8, 1000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			nums, target := worstCase(n)
			for b.Loop() {
				twoSumBrute(nums, target)
			}
		})
	}
}

// Xato: worstCase ham oʻlchanadi.
func BenchmarkIchida(b *testing.B) {
	for _, n := range []int{8, 1000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for b.Loop() {
				nums, target := worstCase(n)
				twoSumBrute(nums, target)
			}
		})
	}
}
