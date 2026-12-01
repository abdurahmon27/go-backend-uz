package main

import (
	"fmt"
	"maps"
	"slices"
)

// Videodagi xato: [26]int kalit oʻzbekcha harfda. ʻ (U+02BB) = 699, 699 − 'a' (97) = 602:
// 26 katakli massivda bunday indeks yoʻq — panic.
func main() {
	fmt.Println(groupAnagrams26([]string{"gʻoz", "zogʻ"}))
}

// groupAnagrams26 — papka ildizidagi anagram.go'dagi bilan aynan bir xil.
func groupAnagrams26(strs []string) [][]string {
	groups := map[[26]int][]string{}
	for _, s := range strs {
		var key [26]int
		for _, c := range s {
			key[c-'a']++
		}
		groups[key] = append(groups[key], s)
	}
	return slices.Collect(maps.Values(groups))
}
