// Videodagi map-run/shovqin holati: twoSum hali map[int]int{} bilan (hajm maslahatisiz).
// Package dsa — DSA-A.02: Two Sum (LeetCode 1) ikki usulda va goodPairs vazifasi.
package dsa

// twoSumBrute har juftni tekshiradi: ichma-ich sikl. Sekin, lekin toʻgʻri:
// tezkor yechimni shu bilan solishtiramiz.
func twoSumBrute(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}

// twoSum bitta oʻtish: har narx uchun juftini (target - x) map'dan qidiradi.
func twoSum(nums []int, target int) []int {
	seen := map[int]int{}
	for i, x := range nums {
		if j, ok := seen[target-x]; ok {
			return []int{j, i}
		}
		seen[x] = i
	}
	return nil
}
