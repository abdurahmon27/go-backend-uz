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

// countGoodNumbers — n xonali «yaxshi» kodlar soni, Mod boʻyicha: juft oʻrinda (0, 2, 4, … — hisob
// noldan) juft raqam (5 xil), toq oʻrinda tub raqam (4 xil).
// Hozirgi yechim toʻgʻri, lekin har xona uchun bitta koʻpaytirish: O(n). n = 10¹⁵ da bu soatlar.
// VAZIFA: O(log n) koʻpaytirish (TASK.md).
func countGoodNumbers(n int64) int {
	r := int64(1)
	for i := int64(0); i < n; i++ {
		if i%2 == 0 {
			r = mulMod(r, 5)
		} else {
			r = mulMod(r, 4)
		}
	}
	return int(r)
}
