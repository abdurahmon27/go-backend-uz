package dsa

import (
	"fmt"
	"testing"
)

func BenchmarkRange(b *testing.B) {
	for _, n := range []int{64, 128, 256, 512, 1024, 2048, 4096, 10000} {
		nums := make([]int, n)
		queries := make([][2]int, n)
		for i := range nums {
			nums[i] = i%11 - 5
			queries[i] = [2]int{0, n - 1}
		}
		for _, impl := range []string{"brute", "prefix"} {
			b.Run(fmt.Sprintf("n=%d/impl=%s", n, impl), func(b *testing.B) {
				for b.Loop() {
					RangeBatch(nums, queries, impl == "prefix")
				}
			})
		}
	}
}
