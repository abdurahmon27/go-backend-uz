package dsa

// numIdenticalPairs: buyurtmalar roʻyxatida (har biri — mahsulot ID'si) bir xil
// mahsulotli juftlar soni (i < j, nums[i] == nums[j]). LeetCode 1512.
// Hozir: ichma-ich sikl, har juftni solishtiradi. Vazifa (TASK.md): bitta oʻtish, map bilan.
func numIdenticalPairs(nums []int) int {
	count := 0
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i] == nums[j] {
				count++
			}
		}
	}
	return count
}
