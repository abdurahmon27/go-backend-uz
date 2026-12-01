package main

// VAZIFA (TASK.md) — LeetCode 26. Remove Duplicates from Sorted Array: javob.
// Asl masala: https://leetcode.com/problems/remove-duplicates-from-sorted-array/

// removeDuplicates — oʻqish va yozish koʻrsatkichlari, ikkalasi bir yoʻnalishda.
// r har elementni oʻqiydi; w — keyingi yangi qiymat yoziladigan joy. nums saralangan,
// shuning uchun takror faqat oxirgi yozilgan qiymat bilan bir xil boʻlishi mumkin.
func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	w := 1
	for r := 1; r < len(nums); r++ {
		if nums[r] != nums[w-1] {
			nums[w] = nums[r]
			w++
		}
	}
	return w
}
