package main

import (
	"maps"
	"slices"
)

// LeetCode 242. Valid Anagram va 49. Group Anagrams — bizning soʻzlarimiz bilan.
// Asl masalalar: https://leetcode.com/problems/valid-anagram/
//                https://leetcode.com/problems/group-anagrams/
// Anagram: ikki soʻzda aynan bir xil harflar, har biri bir xil marta (sut ↔ tus, gʻoz ↔ zogʻ).

// ---- Oracle: sekin, lekin toʻgʻriligi koʻrinib turadi ----

// letters soʻzdagi har bir rune necha marta uchrashini sanaydi (har qanday matn, oʻzbekcha ham).
func letters(w string) map[rune]int {
	m := map[rune]int{}
	for _, r := range w {
		m[r]++
	}
	return m
}

// isAnagram — LeetCode 242 imzosi: ikki soʻzning harf sanoqlari teng boʻlsa, anagram.
func isAnagram(s string, t string) bool {
	return maps.Equal(letters(s), letters(t))
}

// findGroup w qaysi guruhga tegishli ekanini topadi: har guruhning birinchi soʻzini
// isAnagram bilan tekshiradi. Topilmasa len(groups) — yangi guruh oʻrni.
func findGroup(groups [][]string, w string) int {
	for i, g := range groups {
		if isAnagram(g[0], w) {
			return i
		}
	}
	return len(groups)
}

// groupBrute — oracle: har soʻz mavjud guruhlar bilan bittalab solishtiriladi.
// Eng yomon holatda (anagram yoʻq) n(n−1)/2 ta isAnagram chaqiruvi: O(n²).
func groupBrute(words []string) [][]string {
	var groups [][]string
	for _, w := range words {
		i := findGroup(groups, w)
		if i == len(groups) {
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], w)
	}
	return groups
}

// ---- Kalit bilan: bitta oʻtish ----

// groupAnagrams — LeetCode 49 imzosi. Kalit: soʻzning saralangan rune'lari, string qilib.
// Anagramlarning kaliti bir xil, shuning uchun ular map'da bitta joyga tushadi.
// Har qanday UTF-8 matnda ishlaydi (oʻ, gʻ ham).
func groupAnagrams(strs []string) [][]string {
	groups := map[string][]string{}
	for _, s := range strs {
		r := []rune(s)
		slices.Sort(r)
		key := string(r)
		groups[key] = append(groups[key], s)
	}
	return slices.Collect(maps.Values(groups))
}

// groupAnagrams26 — kalit: 26 ta sanoqdan iborat massiv (a … z). Massivlar
// solishtiriladigan (comparable) tur, shuning uchun map kaliti boʻla oladi.
// Faqat asl masaladagi kichik lotin harflari uchun: boshqa belgida panic.
func groupAnagrams26(strs []string) [][]string {
	groups := map[[26]int][]string{}
	for _, s := range strs {
		var key [26]int
		for _, c := range s {
			key[c-'a']++
		}
		groups[key] = append(groups[key], s)
	}
	return slices.Collect(maps.Values(groups))
}

// isAnagram26 — LeetCode 242 ning massivli yechimi (faqat a … z):
// s'ning harflari +1, t'ning harflari −1; hammasi 0 boʻlsa, anagram.
func isAnagram26(s string, t string) bool {
	var count [26]int
	for _, c := range s {
		count[c-'a']++
	}
	for _, c := range t {
		count[c-'a']--
	}
	return count == [26]int{}
}
