package main

// cheapestLastMinute — TASK.md. times kamaymaydi (soniya). Har i uchun (times[i]−60, times[i]]
// oraligʻidagi va i dan oldingi yoki i ning oʻzi boʻlgan takliflardan eng arzonining indeksini qaytaring;
// teng narxlarda eng yangisi (kattaroq indeks). noMore(a, b) — a narxi b narxidan katta emasmi (≤).
// Narxlarning oʻzi berilmaydi: solishtirish faqat noMore orqali; times[i]−60 int64 ga sigʻadi.
//
// Yechim: monotonic deque. dq[head:] — oynadagi nomzod indekslar, narxlari qatʼiy oʻsib boradi.
// Har indeks bir marta kiradi, koʻpi bilan bir marta chiqadi: noMore chaqiruvlari < 2n.
func cheapestLastMinute(times []int64, noMore func(a, b int) bool) []int {
	out := make([]int, len(times))
	dq := make([]int, 0, len(times))
	head := 0
	for i, now := range times {
		for head < len(dq) && times[dq[head]] <= now-60 {
			head++ // bir daqiqadan eski: oldidan
		}
		for len(dq) > head && noMore(i, dq[len(dq)-1]) {
			dq = dq[:len(dq)-1] // yangisi arzonroq yoki teng: eskisi hech qachon javob boʻlmaydi
		}
		dq = append(dq, i)
		out[i] = dq[head]
	}
	return out
}
