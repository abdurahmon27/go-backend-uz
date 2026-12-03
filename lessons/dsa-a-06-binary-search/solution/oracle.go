package main

// Sekin, lekin toʻgʻriligi koʻrinib turadigan versiyalar (oracle, DSA-A.07): har elementni chapdan
// oʻngga koʻradi, O(n). Tez versiyalar bilan kod boʻlishmaydi. Testlar va benchmark'lar ishlatadi.

// searchLinear — LeetCode 704 ning chiziqli versiyasi.
func searchLinear(nums []int, target int) int {
	for i, x := range nums {
		if x == target {
			return i
		}
	}
	return -1
}

// lowerBoundLinear — nums[i] >= target boʻlgan birinchi i, chiziqli.
func lowerBoundLinear(nums []int, target int) int {
	for i, x := range nums {
		if x >= target {
			return i
		}
	}
	return len(nums)
}

// searchRangeLinear — LeetCode 34 ning chiziqli versiyasi (vazifa uchun oracle).
func searchRangeLinear(nums []int, target int) []int {
	first, last := -1, -1
	for i, x := range nums {
		if x == target {
			if first == -1 {
				first = i
			}
			last = i
		}
	}
	return []int{first, last}
}
