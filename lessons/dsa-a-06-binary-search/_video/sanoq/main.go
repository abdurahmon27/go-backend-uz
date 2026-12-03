package main

import (
	"fmt"
	"sort"
)

// Videodagi ishga tushirish: binary search necha marta solishtiradi. Slice yoʻq, sort.Search
// 0 … n−1 oraligʻidagi sonlarda qidiradi; har chaqiruvda calls bittaga oshadi. Eng oxirgi son
// qidiriladi. Natija deterministik: vaqt emas, sanoq.
func main() {
	for _, n := range []int{1_000, 30_000, 1_000_000, 1_000_000_000} {
		calls := 0
		sort.Search(n, func(x int) bool {
			calls++
			return x >= n-1
		})
		fmt.Println(n, calls)
	}
}
