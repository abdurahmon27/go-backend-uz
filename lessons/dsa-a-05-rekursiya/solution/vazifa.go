package main

import "errors"

// Vazifa (TASK.md): LeetCode 1922. Count Good Numbers — https://leetcode.com/problems/count-good-numbers/

// Mod — javob shu songa boʻlingandagi qoldiq.
const Mod = 1_000_000_007

// mulMods — mulMod chaqiruvlari soni; tekshiruv shu sanoqqa qaraydi.
var mulMods int

// mulModLimit > 0 boʻlsa, mulMod shuncha chaqiruvdan keyin panic qiladi: sekin yechim testni soatlab
// band qilmasin. Uni faqat tekshiruv oʻrnatadi.
var mulModLimit int

var errTooManyMuls = errors.New("mulMod: koʻpaytirishlar chegaradan oshdi")

// mulMod a·b ning Mod ga boʻlingandagi qoldigʻi (a, b < Mod: koʻpaytma int64 ga sigʻadi).
// Vazifada har koʻpaytirish shu funksiya orqali boʻlsin.
func mulMod(a, b int64) int64 {
	mulMods++
	if mulModLimit > 0 && mulMods > mulModLimit {
		panic(errTooManyMuls)
	}
	return a * b % Mod
}

// powMod — x^n mod Mod, myPow kabi: daraja har qavatda yarmiga boʻlinadi, chuqurlik va
// koʻpaytirishlar O(log n). n = 10¹⁵ da 50 musbat qavat va base case.
func powMod(x, n int64) int64 {
	if n == 0 {
		return 1
	}
	half := powMod(x, n/2)
	r := mulMod(half, half)
	if n%2 == 1 {
		r = mulMod(r, x)
	}
	return r
}

// countGoodNumbers — n xonali «yaxshi» kodlar soni, Mod boʻyicha: juft oʻrinda (0, 2, 4, … — hisob
// noldan) juft raqam (5 xil), toq oʻrinda tub raqam (4 xil). Juft oʻrinlar (n+1)/2 ta, toqlari n/2 ta:
// javob 5^((n+1)/2) · 4^(n/2), ikkala daraja powMod bilan.
func countGoodNumbers(n int64) int {
	return int(mulMod(powMod(5, (n+1)/2), powMod(4, n/2)))
}
