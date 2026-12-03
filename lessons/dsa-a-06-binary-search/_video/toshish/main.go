package main

import (
	"fmt"
	"math"
	"sort"
)

// Videodagi ishga tushirish: 64-bitli int'da ham toshish real boʻladigan joy. sort.Search'ning n'i
// slice uzunligi emas, istalgan int: bu yerda 0 … math.MaxInt oraligʻidagi sonlar ichida
// x >= 7·10¹⁸ shart rost boʻladigan birinchi x qidiriladi.
func main() {
	f := func(x int) bool { return x >= 7_000_000_000_000_000_000 }
	naiveSearch(math.MaxInt, f)
	fmt.Println(sort.Search(math.MaxInt, f))
}

// naiveSearch — sort.Search bilan bir xil, faqat oʻrta (i+j)/2 bilan. Million qadamda toʻxtatamiz.
func naiveSearch(n int, f func(int) bool) int {
	i, j := 0, n
	for step := 1; i < j; step++ {
		h := (i + j) / 2
		if step <= 2 {
			fmt.Println(i, j, h)
		}
		if step == 1_000_000 {
			fmt.Println("million qadam: tugamadi")
			return -1
		}
		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}
