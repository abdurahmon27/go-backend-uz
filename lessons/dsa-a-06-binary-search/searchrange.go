package main

// Vazifa (TASK.md), ikki qism.
//
// 1. firstTrue — oʻzingizning sort.Search'ingiz: [0, n) oraligʻida f(i) rost boʻladigan eng kichik i;
// hech qayerda rost boʻlmasa, n. f oraliq boshida false, keyin true: false … false true … true.
// f faqat 0 ≤ i < n uchun chaqirilsin; n = math.MaxInt boʻlsa ham ishlasin.
// Hozir hech narsa qilmaydi: n qaytaradi.
func firstTrue(n int, f func(int) bool) int {
	return n
}

// 2. LeetCode 34. Find First and Last Position of Element in Sorted Array.
// nums saralangan (kamaymaydigan), takrorlar bor: target turgan birinchi va oxirgi indeks,
// yoʻq boʻlsa [-1 -1]. Maqsad: O(log n), firstTrue bilan.
// Hozir hech narsa qilmaydi: [-1 -1] qaytaradi.
func searchRange(nums []int, target int) []int {
	return []int{-1, -1}
}
