package main

// maxOperations — LeetCode 1679, Max Number of K-Sum Pairs (bizning soʻzlarimiz: TASK.md).
// nums — mahsulot narxlari (tiyin), k — sovgʻa toʻplamining narxi (tiyin).
// Bitta toʻplam = narxlari yigʻindisi aynan k boʻlgan ikki mahsulot; har mahsulot koʻpi bilan bitta toʻplamga kiradi.
// Javob: eng koʻp nechta toʻplam yigʻish mumkin.
//
// Yechim, O(n) oʻrtacha: wait[x] — x narxli nechta mahsulot hali jufti kutmoqda.
// Har narx x kelganda: k−x kutayotgan boʻlsa, ular juft boʻladi; boʻlmasa x ham kutishga qoʻshiladi.
// (Ikkinchi yoʻl, O(n log n): slices.Clone + slices.Sort, keyin ikki uchdan yurish — TASK.md, 2-yoʻl.)
func maxOperations(nums []int, k int) int {
	wait := make(map[int]int, len(nums))
	ops := 0
	for _, x := range nums {
		if wait[k-x] > 0 {
			wait[k-x]--
			ops++
		} else {
			wait[x]++
		}
	}
	return ops
}
