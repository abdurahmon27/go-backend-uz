package main

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// Videodagi oʻlchovlar. Tekshiruvga kirmaydi, hech qachon yiqilmaydi.
// Ishga tushirish (bitta P-yadroga bogʻlab): bash olchov.sh 2 (README «Oʻlchovlar»).
// Kirishlar b.Loop'dan oldin yasaladi (vaqtga kirmaydi); b.Loop sikl ichidagi chaqiruvlarning
// natijasini tirik saqlaydi, kompilyator ishni olib tashlay olmaydi (go doc testing.B.Loop).
// Ikkala versiya bir xil canMove'ni chaqiradi: farq faqat chaqiruvlar sonida.

// kokoInput: n ta partiya, har birida 1 … m quti (qatʼiy seed), eng kattasi aynan m.
func kokoInput(n, m int) []int {
	r := rand.New(rand.NewPCG(875, uint64(n)<<32|uint64(m)))
	piles := make([]int, n)
	for i := range piles {
		piles[i] = 1 + r.IntN(m)
	}
	piles[0] = m
	return piles
}

var kokoVersions = []struct {
	name string
	f    func([]int, int) int
	maxM int
}{
	{"linear", minEatingSpeedLinear, 1 << 16},
	{"binary", minEatingSpeed, 1 << 30},
}

// BenchmarkKokoM — n = 1000 partiya, hours = 2n; eng katta partiya m = 2¹⁰ … 2³⁰ (linear 2¹⁶ gacha).
// Javob m bilan birga oʻsadi: birma-bir sinash m'ga proporsional, binary search log m.
func BenchmarkKokoM(b *testing.B) {
	const n = 1000
	for _, v := range kokoVersions {
		for m := 1 << 10; m <= v.maxM; m *= 2 {
			piles := kokoInput(n, m)
			b.Run(fmt.Sprintf("impl=%s/m=%d", v.name, m), func(b *testing.B) {
				for b.Loop() {
					v.f(piles, 2*n)
				}
			})
		}
	}
}

// BenchmarkKokoN — binary, m = 2²⁰, n = 2⁸ … 2¹⁴ partiya, hours = 2n: har chaqiruv n partiyani koʻradi.
func BenchmarkKokoN(b *testing.B) {
	for n := 1 << 8; n <= 1<<14; n *= 2 {
		piles := kokoInput(n, 1<<20)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for b.Loop() {
				minEatingSpeed(piles, 2*n)
			}
		})
	}
}

// BenchmarkHook — asl masala chegarasida: 10⁴ partiya, eng kattasi 10⁹, hours = 10⁴ (javob = 10⁹,
// eng yomon holat). Binary: 29 chaqiruv (_video/sanoq). Birma-bir sinash 10⁹ chaqiruv: uni
// ishga tushirmaymiz, bitta chaqiruv narxidan hisoblaymiz (BenchmarkHook/impl=one = bitta canMove,
// k butun 1 … 10⁹ oraligʻidan).
func BenchmarkHook(b *testing.B) {
	const n, m = 10_000, 1_000_000_000
	piles := kokoInput(n, m)
	b.Run("impl=binary", func(b *testing.B) {
		for b.Loop() {
			minEatingSpeed(piles, n)
		}
	})
	b.Run("impl=one", func(b *testing.B) {
		k := 1
		for b.Loop() {
			canMove(piles, n, k)
			k = k*48271%m + 1 // k 1 … 10⁹ boʻylab sochiladi (birma-bir sinash ham shu oraliqni yuradi)
		}
	})
}
