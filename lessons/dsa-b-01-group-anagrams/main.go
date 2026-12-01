package main

import (
	"fmt"
	"os"
	"strconv"

	"dsa/bigo"
)

var versions = map[string]func([]string) [][]string{
	"brute":  groupBrute,
	"string": groupAnagrams,
	"arr26":  groupAnagrams26,
}

// go run . brute 64 → n = 64 … 4096 uchun vaqt va nisbat jadvali (doubling, DSA-A.03).
// Kirish: distinctWords — anagram yoʻq, eng yomon holat.
func main() {
	if len(os.Args) == 3 {
		f, ok := versions[os.Args[1]]
		n0, err := strconv.Atoi(os.Args[2])
		if ok && err == nil && n0 > 0 {
			bigo.Doubling(os.Stdout, n0, distinctWords, func(w []string) bool {
				return len(f(w)) > 0
			})
			return
		}
	}
	fmt.Fprintln(os.Stderr, "ishlatish: go run . brute|string|arr26 64")
	os.Exit(2)
}
