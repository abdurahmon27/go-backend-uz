// go run ./_video/nol — keng tarqalgan xato: shart k = 0 ni hisobga olmaydi.
// firstTrue f'ni [0, n) ichidagi istalgan joyda chaqirishi mumkin, k = 0 ham shu oraliqda.
// Javob 12 boʻlganda 0 soʻralmaydi; javob 1 boʻlganda soʻraladi: nolga boʻlish, panic.
package main

import (
	"fmt"
	"slices"
)

func firstTrue(n int, f func(int) bool) int {
	i, j := 0, n
	for i < j {
		h := int(uint(i+j) >> 1)
		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}

func canMove(piles []int, hours, k int) bool {
	need := 0
	for _, p := range piles {
		need += (p + k - 1) / k
	}
	return need <= hours
}

// minEatingSpeed — videodagidek, lekin k > 0 tekshiruvisiz.
func minEatingSpeed(piles []int, hours int) int {
	return firstTrue(slices.Max(piles), func(k int) bool {
		return canMove(piles, hours, k)
	})
}

func main() {
	fmt.Println(minEatingSpeed([]int{12, 7, 25, 3}, 6))
	fmt.Println(minEatingSpeed([]int{3, 2}, 10))
}
