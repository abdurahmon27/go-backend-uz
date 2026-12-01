package main

import "slices"

// LeetCode 217. Contains Duplicate — bizning soʻzlarimiz bilan: bozor katalogidagi mahsulot
// ID'lari orasida bir xil ID ikki marta uchraydimi? Asl masala:
// https://leetcode.com/problems/contains-duplicate/
// Uch yechim, eng sekinidan: hammasi bir xil javob beradi, faqat oʻsishi har xil.

// containsDuplicateBrute har juftlikni bir marta solishtiradi: n(n-1)/2 solishtirish, O(n²).
func containsDuplicateBrute(nums []int) bool {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i] == nums[j] {
				return true
			}
		}
	}
	return false
}

// containsDuplicateSort nusxani saralaydi: bir xil ID'lar yonma-yon tushadi,
// qoʻshnilarni solishtirish yetadi. Saralash O(n log n), qoʻshnilar O(n).
// Clone: chaqiruvchining slice'i oʻzgarmasin (sort joyida saralaydi).
func containsDuplicateSort(nums []int) bool {
	s := slices.Clone(nums)
	slices.Sort(s)
	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			return true
		}
	}
	return false
}

// containsDuplicate — bozor'ning Load'idagi usul (gb-3-06, internal/store/file.go):
// koʻrilgan ID'lar map'da. Har element bitta qidiruv va bitta yozuv: oʻrtacha O(n).
func containsDuplicate(nums []int) bool {
	seen := make(map[int]bool)
	for _, id := range nums {
		if seen[id] {
			return true
		}
		seen[id] = true
	}
	return false
}
