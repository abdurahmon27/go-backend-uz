package main

import "slices"

// LeetCode 875. Koko Eating Bananas — oʻz soʻzlarimiz bilan (README):
// omborda partiyalar turibdi, piles[i] — i-partiyadagi qutilar soni. Har soatda bitta partiyadan
// min(k, qolgan) quti tashiladi.
// hours soatda hamma qutini tashish uchun eng kichik butun k? Asl masalada len(piles) ≤ hours.
// Funksiya nomi va imzosi asl masaladagidek (minEatingSpeed), parametr nomlari bizniki.

// canMove: k tezlikda hours soatda ulguradimi? Har partiya p/k soat, yuqoriga yaxlitlangan:
// (p + k - 1) / k. k > 0 boʻlishi shart (k = 0 da nolga boʻlish). int 8 bayt: p + k ≤ 2·10⁹, toshmaydi.
func canMove(piles []int, hours, k int) bool {
	need := 0
	for _, p := range piles {
		need += (p + k - 1) / k
	}
	return need <= hours
}

// minEatingSpeed — javob boʻyicha binary search: k oʻsishi bilan canMove false … false true … true.
// n = eng katta partiya: shu tezlikda har partiya bir soat, len(piles) ≤ hours → f(n) haqiqatan rost.
// k = 0 imkonsiz tezlik: shart uni false deydi (nolga boʻlmaydi).
func minEatingSpeed(piles []int, hours int) int {
	return firstTrue(slices.Max(piles), func(k int) bool {
		return k > 0 && canMove(piles, hours, k)
	})
}
