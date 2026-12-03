package main

// firstTrueCalls — firstTrue f'ni jami necha marta chaqirgani. Faqat tekshiruv uchun:
// vazifa testi minimumTime haqiqatan binary search qilganini shu bilan sanaydi (DSA-A.06 testi
// ham f chaqiruvlarini sanagan). Algoritmga taʼsiri yoʻq.
var firstTrueCalls int

// firstTrue — DSA-A.06 vazifasidagi oʻz sort.Search'ingiz (oʻsha papkadagi javob, koʻchirma):
// [0, n) oraligʻida f(i) rost boʻladigan eng kichik i; hech qayerda rost boʻlmasa, n.
// f oraliq boshida false, keyin true: false … false true … true.
//
// Invariant: f(i-1) == false, f(j) == true (f(-1) = false, f(n) = true deb olinadi).
// Javob qidirishda f(n) haqiqatan rost; TimeMap'da n — xayoliy chegara.
func firstTrue(n int, f func(int) bool) int {
	i, j := 0, n
	for i < j {
		h := int(uint(i+j) >> 1) // i ≤ h < j; i+j int'dan toshsa ham toʻgʻri (DSA-A.06)
		firstTrueCalls++
		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}
