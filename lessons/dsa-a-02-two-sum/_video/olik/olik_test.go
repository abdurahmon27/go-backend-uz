package olik

import "testing"

// isPair — Two Sum'ning ichki tekshiruvi: ikki narx yigʻindisi targetga tengmi.
func isPair(a, b, target int) bool { return a+b == target }

// Eski shakl: natija ishlatilmaydi, kompilyator chaqiruvni oʻchirib yuboradi.
func BenchmarkPairN(b *testing.B) {
	for i := 0; i < b.N; i++ {
		isPair(300, 700, 1000)
	}
}

// b.Loop: argumentlar va natija tirik saqlanadi, ish bajariladi.
func BenchmarkPairLoop(b *testing.B) {
	for b.Loop() {
		isPair(300, 700, 1000)
	}
}

// Taqqoslash uchun: boʻsh sikl.
func BenchmarkEmpty(b *testing.B) {
	for i := 0; i < b.N; i++ {
	}
}

// Taqqoslash uchun: boʻsh b.Loop sikli.
func BenchmarkEmptyLoop(b *testing.B) {
	for b.Loop() {
	}
}
