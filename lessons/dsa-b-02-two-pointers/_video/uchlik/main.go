package main

import (
	"fmt"
	"slices"
)

// Videodagi ishga tushirish: threeSum papka ildizidagi threesum.go'dagi bilan bir xil.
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
		if i > 0 && s[i] == s[i-1] {
			continue // shu birinchi son bilan uchliklar allaqachon topilgan
		}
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
				for lo < hi && s[lo] == s[lo-1] {
					lo++ // bir xil ikkinchi son: bir xil uchlik
				}
			}
		}
	}
	return out
}
