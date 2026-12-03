package main

// cheapestLastMinute — TASK.md. times kamaymaydi (soniya). Har i uchun (times[i]−60, times[i]]
// oraligʻidagi va i dan oldingi yoki i ning oʻzi boʻlgan takliflardan eng arzonining indeksini qaytaring;
// teng narxlarda eng yangisi (kattaroq indeks). noMore(a, b) — a narxi b narxidan katta emasmi (≤).
// Narxlarning oʻzi berilmaydi: solishtirish faqat noMore orqali; times[i]−60 int64 ga sigʻadi.
func cheapestLastMinute(times []int64, noMore func(a, b int) bool) []int {
	return make([]int, len(times)) // starter: TASK.md
}
