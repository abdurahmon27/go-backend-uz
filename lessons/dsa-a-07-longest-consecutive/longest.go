package main

import "slices"

// LeetCode 128 · Longest Consecutive Sequence (bizning soʻzlarimiz: README.md).
// nums — mahsulot sotilgan kunlar raqamlari, tartibsiz, takrorlar bilan.
// Javob: ketma-ket kunlarning eng uzun zanjiri uzunligi.
// Qiymatlar asl masaladagidek −10⁹ … 10⁹: x+1 va x−1 int'da toʻlib ketmaydi (math.MaxInt atrofida esa
// uchala yechim ham notoʻgʻri boʻladi — oracle ham, shuning uchun bu chegara shartda aytilgan).

// longestBrute — oracle: har x uchun x+1, x+2, … ni slice'da topguncha yoki oxirigacha qidiradi.
// Toʻgʻriligi koʻrinib turadi; tezligi esa yomon: eng yomon holatda O(n³).
func longestBrute(nums []int) int {
	best := 0
	for _, x := range nums {
		run := 1
		for slices.Contains(nums, x+run) {
			run++
		}
		best = max(best, run)
	}
	return best
}

// longestSort — O(n log n): nusxani saralaymiz, keyin bir marta yuramiz.
func longestSort(nums []int) int {
	s := slices.Clone(nums)
	slices.Sort(s)
	best, run := 0, 0
	for i := range s {
		if i > 0 && s[i] == s[i-1] {
			continue // takror kun: zanjir uzilmaydi va uzaymaydi
		}
		if i == 0 || s[i] != s[i-1]+1 {
			run = 0 // yangi zanjir boshlanadi
		}
		run++
		best = max(best, run)
	}
	return best
}

// longestConsecutive — O(n): kunlarni set'ga (map[int]bool) yozamiz va faqat zanjir boshidan yuramiz.
// Har kun koʻpi bilan ikki marta tekshiriladi: bir marta «boshimi?», bir marta zanjir ichida.
func longestConsecutive(nums []int) int {
	set := make(map[int]bool, len(nums))
	for _, x := range nums {
		set[x] = true
	}
	best := 0
	for x := range set {
		if set[x-1] {
			continue
		}
		run := 1
		for set[x+run] {
			run++
		}
		best = max(best, run)
	}
	return best
}
