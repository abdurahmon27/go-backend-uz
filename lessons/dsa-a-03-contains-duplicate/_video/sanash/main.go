// Chuqurroq sahnasi "sanash": vaqt emas, solishtirishlar soni.
// slices.SortFunc slices.Sort bilan bir xil algoritm (pdqsort, ikkalasi gen_sort_variants.go'dan
// yasalgan); farqi — solishtirishni biz bergan funksiya qiladi, shuning uchun uni sanay olamiz.
// Natija deterministik: kirish qatʼiy seed'li, vaqt oʻlchanmaydi.
//
//	go run ./_video/sanash
package main

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
)

func main() {
	fmt.Printf("%8s %12s %7s %9s\n", "n", "solishtirish", "nisbat", "/n·log2n")
	prev := 0
	for n := 1 << 14; n <= 1<<20; n *= 2 {
		ids := rand.New(rand.NewPCG(1, uint64(n))).Perm(n)
		count := 0
		slices.SortFunc(ids, func(a, b int) int {
			count++
			return cmp.Compare(a, b)
		})
		per := float64(count) / (float64(n) * math.Log2(float64(n)))
		if prev == 0 {
			fmt.Printf("%8d %12d %7s %9.2f\n", n, count, "-", per)
		} else {
			fmt.Printf("%8d %12d %7.2f %9.2f\n", n, count, float64(count)/float64(prev), per)
		}
		prev = count
	}
}
