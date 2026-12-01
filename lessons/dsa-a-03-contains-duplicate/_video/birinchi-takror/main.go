// README "Videodagi buyruqlar": randomIDs (_video/takror) kirishida birinchi takror qaysi indeksda chiqadi.
// Kutilgan qiymat ≈ √(πN/2) ≈ 1253 (N = 1 000 000, tugʻilgan kun masalasi).
//
//	go run ./_video/birinchi-takror
package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	for n := 1024; n <= 65536; n *= 2 {
		r := rand.New(rand.NewPCG(1, uint64(n)))
		ids := make([]int, n)
		for i := range ids {
			ids[i] = r.IntN(1_000_000)
		}
		seen := make(map[int]bool)
		pos := -1
		for i, id := range ids {
			if seen[id] {
				pos = i
				break
			}
			seen[id] = true
		}
		fmt.Println(n, pos)
	}
}
