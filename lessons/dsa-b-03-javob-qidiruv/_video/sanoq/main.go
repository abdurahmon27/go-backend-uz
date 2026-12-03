// go run ./_video/sanoq — shart necha marta chaqiriladi (vaqt emas, sanoq).
// LeetCode 875, eng yomon holat: 10 000 partiya, eng kattasi m quti, hours = 10 000
// (har partiyaga bir soat: javob = m). Birma-bir sinash k = 1, 2, …, m: m ta chaqiruv.
// Har qator: m, javob, firstTrue'dagi chaqiruvlar soni.
package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

func firstTrue(n int, f func(int) bool) int {
	i, j := 0, n
	for i < j {
		h := int(uint(i+j) >> 1)
		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}

func canMove(piles []int, hours, k int) bool {
	need := 0
	for _, p := range piles {
		need += (p + k - 1) / k
	}
	return need <= hours
}

func main() {
	for _, m := range []int{1_000, 1_000_000, 1_000_000_000} {
		r := rand.New(rand.NewPCG(875, uint64(m)))
		piles := make([]int, 10_000)
		for i := range piles {
			piles[i] = 1 + r.IntN(m)
		}
		piles[0] = m // eng kattasi aynan m
		calls := 0
		k := firstTrue(slices.Max(piles), func(k int) bool {
			calls++
			return k > 0 && canMove(piles, len(piles), k)
		})
		fmt.Println(m, k, calls)
	}
}
