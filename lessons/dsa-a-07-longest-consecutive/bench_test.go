package main

import (
	"slices"
	"testing"
)

// Bu benchmark'lar vazifa tekshiruviga kirmaydi va hech qachon yiqilmaydi.
// natija/*.txt natija/olchov.sh'dan: 10 aylanish, har birida -count 1, boshqa oʻlchovlar bilan
// navbatma-navbat (mashina band boʻlganda shovqin hamma versiyaga teng tushsin).

// Bitta «amal» narxi shu mashinada: slices.Contains ichidagi bitta solishtirish.
// Million nol ichidan -1 qidiriladi: topilmaydi, demak har chaqiruv aynan 1 000 000 solishtirish.
// ns/op ÷ 1 000 000 = bitta solishtirish, nanosekund.
//
//	go test -run '^$' -bench Amal .
func BenchmarkAmal(b *testing.B) {
	nums := make([]int, 1_000_000)
	for b.Loop() {
		_ = slices.Contains(nums, -1)
	}
}

// Asl masaladagi eng katta n = 100 000 (LeetCode 128), bitta uzun zanjir (eng yomon holat).
// brute bu yerda yoʻq: n³/4 ≈ 2,5·10¹⁴ solishtirish (README «Oʻlchovlar»).
//
//	go test -run '^$' -bench Longest -count 10 . > natija/longest.txt
//	benchstat -col /impl natija/longest.txt
//
// Darsdagi fayllar: natija/longest-tinch.txt (render yoʻq) va natija/longest-render.txt (render paytida),
// ikkalasi ham natija/olchov.sh'dan.
func BenchmarkLongest(b *testing.B) {
	nums := shuffledDays(100_000)
	for _, name := range []string{"sort", "set"} {
		f := versions[name]
		b.Run("impl="+name, func(b *testing.B) {
			for b.Loop() {
				f(nums)
			}
		})
	}
}
