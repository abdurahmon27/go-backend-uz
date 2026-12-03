package main

// Vazifa (TASK.md), ikki qism.
//
// 1. firstTrue — oʻzingizning sort.Search'ingiz: [0, n) oraligʻida f(i) rost boʻladigan eng kichik i;
// hech qayerda rost boʻlmasa, n. f oraliq boshida false, keyin true: false … false true … true.
//
// Invariant: f(i-1) == false, f(j) == true (f(-1) = false, f(n) = true deb olamiz).
func firstTrue(n int, f func(int) bool) int {
	i, j := 0, n
	for i < j {
		h := int(uint(i+j) >> 1) // i ≤ h < j; i+j int'dan toshsa ham toʻgʻri
		if !f(h) {
			i = h + 1 // f(h) == false → f(i-1) == false saqlanadi
		} else {
			j = h // f(h) == true → f(j) == true saqlanadi
		}
	}
	return i // i == j: f(i-1) == false, f(i) == true
}

// 2. LeetCode 34. Find First and Last Position of Element in Sorted Array.
// Ikki marta binary search: birinchi nums[i] >= target va birinchi nums[i] > target.
// lowerBound(nums, target+1) ham ikkinchisini berardi, lekin target = math.MaxInt boʻlsa
// target+1 toshib ketadi (GB-1.03): shart bilan yozish xavfsiz.
func searchRange(nums []int, target int) []int {
	first := firstTrue(len(nums), func(i int) bool { return nums[i] >= target })
	if first == len(nums) || nums[first] != target {
		return []int{-1, -1}
	}
	after := firstTrue(len(nums), func(i int) bool { return nums[i] > target })
	return []int{first, after - 1}
}
