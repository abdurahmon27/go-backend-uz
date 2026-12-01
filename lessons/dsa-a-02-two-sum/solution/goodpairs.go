package dsa

// numIdenticalPairs: buyurtmalar roʻyxatida (har biri — mahsulot ID'si) bir xil
// mahsulotli juftlar soni (i < j, nums[i] == nums[j]). LeetCode 1512.
// Bitta oʻtish: har ID oldin necha marta koʻringan boʻlsa, u shuncha yangi juft beradi.
func numIdenticalPairs(nums []int) int {
	seen := make(map[int]int, len(nums))
	count := 0
	for _, id := range nums {
		count += seen[id]
		seen[id]++
	}
	return count
}
