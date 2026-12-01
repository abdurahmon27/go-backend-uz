package olik

import "testing"

// Kirish paket darajasidagi oʻzgaruvchilarda: kompilyator yigʻindini oldindan hisoblab qoʻya olmaydi.
var x, y, sum = 300, 700, 1000

// isPair — Two Sum'ning ichki tekshiruvi: ikki narx yigʻindisi summaga tengmi.
func isPair(a, b, target int) bool { return a+b == target }

// Eski shakl: natija ishlatilmaydi, kompilyator chaqiruvni oʻchirib yuboradi.
func BenchmarkPairN(b *testing.B) {
	for i := 0; i < b.N; i++ {
		isPair(x, y, sum)
	}
}

// b.Loop: argumentlar va natija tirik saqlanadi, ish bajariladi.
func BenchmarkPairLoop(b *testing.B) {
	for b.Loop() {
		isPair(x, y, sum)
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
