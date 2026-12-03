package main

import "fmt"

// Videodagi keng tarqalgan xato: yarim ochiq oraliq [i, j) yangilanishlari (i = h + 1, j = h)
// bilan yopiq oraliq sharti i <= j aralashgan. Ming qadamdan keyin dastur oʻzi toʻxtatadi
// (hisoblagich videoda koʻrsatilmaydi); oxirgi chaqiruv panic beradi.
func main() {
	prices := []int{1200, 2500, 3100, 4000, 5200, 6400, 7700}
	lowerBoundBad(prices, 5200)
	fmt.Println(lowerBoundBad(prices, 9000))
}

func lowerBoundBad(nums []int, target int) int {
	i, j := 0, len(nums)
	for step := 1; i <= j; step++ {
		if step > 1000 {
			fmt.Println("ming qadam: tugamadi, i =", i, "j =", j)
			return -1
		}
		h := (i + j) / 2
		if nums[h] < target {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}
