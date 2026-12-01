// Brute force'ning solishtirishlar sonini sanaydi (vaqt emas: natija har safar bir xil).
// Kirish — main.go'dagi kabi aralash kunlar 0 … n-1 (bitta uzun zanjir, eng yomon holat).
//
//	go run ./_video/sanash
package main

import (
	"fmt"
	"math/rand/v2"
)

// contains — slices.Contains bilan bir xil yurish, lekin har solishtirishni sanaydi.
func contains(nums []int, v int, count *int) bool {
	for _, x := range nums {
		*count++
		if x == v {
			return true
		}
	}
	return false
}

func longestBruteCount(nums []int) (best, count int) {
	for _, x := range nums {
		run := 1
		for contains(nums, x+run, &count) {
			run++
		}
		best = max(best, run)
	}
	return best, count
}

func main() {
	fmt.Printf("%8s %16s %7s %8s\n", "n", "solishtirish", "nisbat", "/(n³/4)")
	prev := 0
	for n := 32; n <= 4096; n *= 2 {
		nums := rand.New(rand.NewPCG(7, uint64(n))).Perm(n)
		_, c := longestBruteCount(nums)
		r := "-"
		if prev > 0 {
			r = fmt.Sprintf("%.2f", float64(c)/float64(prev))
		}
		fmt.Printf("%8d %16d %7s %8.2f\n", n, c, r, float64(c)/(float64(n)*float64(n)*float64(n)/4))
		prev = c
	}
}
