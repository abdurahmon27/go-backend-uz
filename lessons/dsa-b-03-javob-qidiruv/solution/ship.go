package main

import "slices"

// LeetCode 1011. Capacity To Ship Packages Within D Days — oʻz soʻzlarimiz bilan (README):
// buyurtmalar navbatda, weights[i] — i-buyurtmaning ogʻirligi (kg). Har kuni mashina navbat boshidan
// ketma-ket buyurtmalarni oladi, yuk sigʻim c dan oshmasin; tartib oʻzgarmaydi. days kunda hammasini
// yetkazish uchun eng kichik c?

// canShip: c sigʻim bilan days kunda ulguradimi? Ochkoʻz yuklash: sigʻmasa, ertangi kunga.
// c har bir buyurtmadan kichik emas deb olinadi (shipWithinDays buni shartda tekshiradi).
func canShip(weights []int, days, c int) bool {
	used, load := 1, 0 // kunlar soni, bugungi yuk
	for _, w := range weights {
		if load+w > c {
			used, load = used+1, 0 // ertangi kunga
		}
		load += w
	}
	return used <= days
}

// shipWithinDays — oʻsha qolip: n = hamma ogʻirlik yigʻindisi (bir kunda hammasi: f(n) rost),
// eng ogʻir buyurtmadan kichik sigʻim imkonsiz → false.
func shipWithinDays(weights []int, days int) int {
	heaviest, total := slices.Max(weights), 0
	for _, w := range weights {
		total += w
	}
	return firstTrue(total, func(c int) bool {
		return c >= heaviest && canShip(weights, days, c)
	})
}
