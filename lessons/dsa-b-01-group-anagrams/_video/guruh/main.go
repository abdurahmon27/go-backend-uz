package main

import (
	"fmt"
	"maps"
	"slices"
)

// Videodagi ishga tushirish: groupAnagrams misol soʻzlarda va oʻzbekcha soʻzlarda.
// Guruhlar map'dan keladi, shuning uchun ularning tartibi har ishga tushirishda boshqacha boʻlishi mumkin (GB-2.02).
func main() {
	fmt.Println(groupAnagrams([]string{"sut", "nok", "mol", "kon", "tus", "non", "lom"}))
	fmt.Println(groupAnagrams([]string{"gʻoz", "oʻrik", "zogʻ"}))
}

// groupAnagrams — papka ildizidagi anagram.go'dagi bilan aynan bir xil.
func groupAnagrams(strs []string) [][]string {
	groups := map[string][]string{}
	for _, s := range strs {
		r := []rune(s)
		slices.Sort(r)
		key := string(r)
		groups[key] = append(groups[key], s)
	}
	return slices.Collect(maps.Values(groups))
}
