package main

// LeetCode 219. Contains Duplicate II — bizning soʻzlarimiz bilan: nums — buyurtmalardagi mahsulot
// ID'lari, kelgan tartibida. Bir xil ID ikki marta, orasida koʻpi bilan k qadam boʻlib uchradimi?
// Asl masala: https://leetcode.com/problems/contains-duplicate-ii/
//
// [7 3 9 7], k = 3 → true  (masofa 3 ≤ k)
// [7 3 9 7], k = 2 → false
//
// Yechim: last[id] — id oxirgi marta koʻringan indeks. Har element bitta qidiruv va bitta
// yozuv: oʻrtacha O(n), k qanchalik katta boʻlmasin. Oxirgi indeks yetadi: undan oldingilari
// i'dan yanada uzoqroq.
func containsNearbyDuplicate(nums []int, k int) bool {
	last := make(map[int]int)
	for i, id := range nums {
		if j, ok := last[id]; ok && i-j <= k {
			return true
		}
		last[id] = i
	}
	return false
}
