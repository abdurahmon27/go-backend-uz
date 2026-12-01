package main

import (
	"fmt"
	"slices"
)

// Videodagi xato: threeSum takrorni tashlamaydi (papka ildizidagi threesum.go dagi ikki
// «continue / lo++» bloki yoʻq). Bir xil uchliklar ikki marta chiqadi.
func main() {
	for _, t := range threeSum([]int{3, -1, -2, 0, -1, 1, 2}) {
		fmt.Println(t)
	}
}

func threeSum(nums []int) [][]int {
	s := slices.Clone(nums) // chaqiruvchining slice'ini oʻzgartirmaymiz (DSA-A.03)
	slices.Sort(s)
	var out [][]int
	for i := 0; i+2 < len(s); i++ {
		lo, hi := i+1, len(s)-1
		for lo < hi {
			sum := s[i] + s[lo] + s[hi]
			switch {
			case sum < 0:
				lo++
			case sum > 0:
				hi--
			default:
				out = append(out, []int{s[i], s[lo], s[hi]})
				lo++
			}
		}
	}
	return out
}
