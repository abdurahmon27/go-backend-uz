package main

// LeetCode 704. Binary Search: saralangan, takrorsiz nums ichida target'ning indeksi,
// yoʻq boʻlsa -1.
func search(nums []int, target int) int {
	i := lowerBound(nums, target)
	if i < len(nums) && nums[i] == target {
		return i
	}
	return -1
}

// LeetCode 35. Search Insert Position: target'ning indeksi yoki u qoʻyiladigan joy
// (tartib buzilmasligi uchun).
func searchInsert(nums []int, target int) int {
	return lowerBound(nums, target)
}

// lowerBound nums[i] >= target boʻlgan eng kichik i'ni qaytaradi; hammasi kichik boʻlsa, len(nums).
//
// Invariant (har qadam boshida rost): nums[i-1] < target va nums[j] >= target.
// nums[-1] = −∞ va nums[n] = +∞ deb olamiz: boshida i = 0, j = n boʻlganda ham rost.
func lowerBound(nums []int, target int) int {
	i, j := 0, len(nums)
	for i < j {
		h := int(uint(i+j) >> 1) // i ≤ h < j; i+j int'dan toshsa ham toʻgʻri (sort.Search kabi)
		if nums[h] < target {
			i = h + 1 // nums[h] < target → nums[i-1] < target saqlanadi
		} else {
			j = h // nums[h] >= target → nums[j] >= target saqlanadi
		}
	}
	return i // i == j: nums[i-1] < target <= nums[i]
}
