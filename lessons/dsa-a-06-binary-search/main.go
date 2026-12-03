package main

import "fmt"

// go run . → videodagi misollar: LeetCode 704 (search) va 35 (searchInsert).
// prices: mahsulot narxlari, soʻmda, oʻsish tartibida, takrorsiz.
func main() {
	prices := []int{1200, 2500, 3100, 4000, 5200, 6400, 7700}
	fmt.Println(search(prices, 5200), search(prices, 3000))
	fmt.Println(searchInsert(prices, 4500), searchInsert(prices, 9000))
}
