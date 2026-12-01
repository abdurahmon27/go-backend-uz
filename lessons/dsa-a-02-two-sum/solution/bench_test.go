package dsa

import (
	"fmt"
	"testing"
)

// worstCase n ta narx (tiyin) va target qaytaradi: yagona juft — oxirgi ikkitasi.
// Narxlar oʻsib boradi, shuning uchun eng katta yigʻindi faqat oxirgi ikkitasida.
func worstCase(n int) ([]int, int) {
	nums := make([]int, n)
	for i := range nums {
		nums[i] = 100_000 + 500*i
	}
	return nums, nums[n-2] + nums[n-1]
}

func BenchmarkBrute(b *testing.B) {
	nums, target := worstCase(1000)
	for b.Loop() {
		twoSumBrute(nums, target)
	}
}

func BenchmarkMap(b *testing.B) {
	nums, target := worstCase(1000)
	for b.Loop() {
		twoSum(nums, target)
	}
}

func BenchmarkTwoSum(b *testing.B) {
	for _, n := range []int{8, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096} {
		nums, target := worstCase(n)
		b.Run(fmt.Sprintf("brute/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				twoSumBrute(nums, target)
			}
		})
		b.Run(fmt.Sprintf("map/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				twoSum(nums, target)
			}
		})
	}
}

// 🟡 TASK.md 2-qism: n = 1000 buyurtma, 50 xil mahsulot.
func BenchmarkGoodPairs(b *testing.B) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i % 50
	}
	for b.Loop() {
		numIdenticalPairs(nums)
	}
}
