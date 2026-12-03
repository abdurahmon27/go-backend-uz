package main

import (
	"fmt"
	"os"
	"strconv"

	"dsa/bigo"
)

var versions = map[string]func([]int) [][]int{
	"brute":    threeSumBrute,
	"pointers": threeSum,
}

// go run . brute 32 → n = 32 … 2048 uchun vaqt va nisbat jadvali (doubling, DSA-A.03).
// Kirish: oddNums — javobsiz kirish, natija yozish xarajatisiz oʻlchov.
func main() {
	if len(os.Args) == 3 {
		f, ok := versions[os.Args[1]]
		n0, err := strconv.Atoi(os.Args[2])
		if ok && err == nil && n0 > 0 {
			bigo.Doubling(os.Stdout, n0, oddNums, func(s []int) bool {
				return len(f(s)) > 0
			})
			return
		}
	}
	fmt.Fprintln(os.Stderr, "ishlatish: go run . brute|pointers 32")
	os.Exit(2)
}
