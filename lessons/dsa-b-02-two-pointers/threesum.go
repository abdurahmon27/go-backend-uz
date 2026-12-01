package main

import "slices"

// LeetCode 15. 3Sum (asl imzo): https://leetcode.com/problems/3sum/
// Yigʻindisi 0 boʻlgan hamma uchliklar (har xil indekslar), takrorsiz; tartib istalgan.

// threeSumBrute — oracle: hamma uchliklarni tekshiradi, takrorni [3]int kalitli map
// bilan tashlaydi (massiv — map kaliti, DSA-B.01). Saralangan nusxada i < j < k boʻlgani
// uchun uchlik ichida ham tartib bor. Uchta ichma-ich sikl.
func threeSumBrute(nums []int) [][]int {
	s := slices.Clone(nums)
	slices.Sort(s)
	seen := map[[3]int]bool{}
	var out [][]int
	for i := range s {
		for j := i + 1; j < len(s); j++ {
			for k := j + 1; k < len(s); k++ {
				t := [3]int{s[i], s[j], s[k]}
				if t[0]+t[1]+t[2] == 0 && !seen[t] {
					seen[t] = true
					out = append(out, []int{t[0], t[1], t[2]})
				}
			}
		}
	}
	return out
}

// threeSum — saralash + ikki koʻrsatkich: har i uchun qolgan qismda twoSum (target = −s[i]).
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
