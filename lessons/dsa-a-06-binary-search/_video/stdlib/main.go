package main

import (
	"fmt"
	"slices"
	"sort"
)

// Videodagi ishga tushirish: standart kutubxonadagi binary search, darsdagi narxlar bilan.
func main() {
	prices := []int{1200, 2500, 3100, 4000, 5200, 6400, 7700}
	fmt.Println(slices.BinarySearch(prices, 5200))
	fmt.Println(slices.BinarySearch(prices, 4500))
	fmt.Println(sort.Search(len(prices), func(i int) bool { return prices[i] >= 4500 }))
}
