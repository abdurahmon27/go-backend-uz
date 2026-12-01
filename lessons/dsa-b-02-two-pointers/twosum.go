package main

// LeetCode 167. Two Sum II (asl imzo): https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/
// numbers saralangan (kamaymaydigan tartibda); yigʻindisi target boʻlgan ikki elementning
// indekslari, 1 dan sanab ([i+1, j+1]). Asl masalada javob aynan bitta.
func twoSum(numbers []int, target int) []int {
	i, j := 0, len(numbers)-1
	for i < j {
		sum := numbers[i] + numbers[j]
		switch {
		case sum < target:
			i++ // numbers[i] eng katta qolgan son bilan ham yetmaydi: u javobda yoʻq
		case sum > target:
			j-- // numbers[j] eng kichik qolgan son bilan ham oshib ketadi: u javobda yoʻq
		default:
			return []int{i + 1, j + 1}
		}
	}
	return nil
}

// twoSumMap — DSA-A.02 dagi map versiyasi (indekslar 0 dan), oʻlchovda solishtirish uchun.
func twoSumMap(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, x := range nums {
		if j, ok := seen[target-x]; ok {
			return []int{j, i}
		}
		seen[x] = i
	}
	return nil
}
