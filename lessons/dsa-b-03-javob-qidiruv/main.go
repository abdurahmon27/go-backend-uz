package main

import "fmt"

// go run . → videodagi misollar: LeetCode 875, 1011 va 981.
func main() {
	fmt.Println(minEatingSpeed([]int{12, 7, 25, 3}, 6), minEatingSpeed([]int{12, 7, 25, 3}, 4))
	fmt.Println(shipWithinDays([]int{4, 8, 2, 7, 5, 3}, 3))

	prices := Constructor()
	prices.Set("olma", "12000", 10)
	prices.Set("olma", "13500", 20)
	prices.Set("olma", "11000", 30)
	fmt.Printf("%q %q\n", prices.Get("olma", 25), prices.Get("olma", 5))
	fmt.Printf("%q\n", prices.Get("oʻrik", 25)) // oʻrikning narx tarixi yoʻq
}
