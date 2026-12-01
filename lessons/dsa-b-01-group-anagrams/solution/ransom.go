package main

// VAZIFA (TASK.md) — LeetCode 383. Ransom Note, bizning soʻzlarimiz bilan.
// Asl masala: https://leetcode.com/problems/ransom-note/
//
// Doʻkon peshtaxtasi uchun yozuv yigʻamiz: qutida harf plitalari bor (magazine),
// har plita bitta harf (rune) va faqat bir marta ishlatiladi. Yozuvni (ransomNote)
// shu plitalardan yigʻish mumkin boʻlsa true, aks holda false.
// Yozuvda oʻzbekcha harflar ham boʻladi: "oʻrik" uchun ʻ plitasi ham kerak.

// canConstruct — javob: qutidagi plitalarni sanaymiz, yozuvning har harfi bitta plitani oladi.
// Sanoq manfiyga tushsa, plita yetmadi. O(len(magazine) + len(ransomNote)).
// Kalit rune boʻlgani uchun oʻzbekcha harflar ham ishlaydi ([26]int bu yerda panic beradi).
func canConstruct(ransomNote string, magazine string) bool {
	stock := map[rune]int{}
	for _, r := range magazine {
		stock[r]++
	}
	for _, r := range ransomNote {
		stock[r]--
		if stock[r] < 0 {
			return false
		}
	}
	return true
}
