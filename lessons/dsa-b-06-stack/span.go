package main

// priceSpan bizning bozor batch vazifamiz. atMost(old, current) oldingi narx
// hozirgidan kichik yoki tengligini bildiradi. Faqat shu callback bilan solishtiring.
// Har kun javobi: shu kunda tugaydigan, narxi shu kundagidan katta bo'lmagan
// ketma-ket kunlar soni (shu kun ham kiradi). Kirish o'zgarmaydi.
func priceSpan(n int, atMost func(old, current int) bool) []int {
	return make([]int, n) // TASK.md: monotonic stack bilan almashtiring.
}
