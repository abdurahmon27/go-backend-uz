package dsa

import (
	"fmt"
	"testing"
)

// kvadrat: n×n jadval, har qator alohida []int (make), qiymatlar 0, 1, 2, …
func kvadrat(n int) [][]int {
	m := make([][]int, n)
	for i := range m {
		m[i] = make([]int, n)
		for j := range m[i] {
			m[i][j] = i*n + j
		}
	}
	return m
}

// BenchmarkTranspose: nusxa, qatorlab va ustunlab, n = 64 … 4096.
// ns/el — bitta elementga ketgan vaqt. Natija: natija/transpose.txt (olchov.sh).
func BenchmarkTranspose(b *testing.B) {
	for _, n := range []int{64, 128, 256, 512, 1024, 2048, 4096} {
		m, t := kvadrat(n), kvadrat(n)
		for _, u := range []struct {
			nom string
			f   func(m, t [][]int)
		}{{"nusxa", nusxa}, {"qator", qatorlab}, {"ustun", ustunlab}} {
			b.Run(fmt.Sprintf("n=%d/usul=%s", n, u.nom), func(b *testing.B) {
				for b.Loop() {
					u.f(m, t)
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n*n), "ns/el")
			})
		}
	}
}

// BenchmarkBlok: faqat yechimda. n = 4096, qatorlab va blokla (b = 8 … 64), natija/blok.txt.
func BenchmarkBlok(b *testing.B) {
	n := 4096
	m, t := kvadrat(n), kvadrat(n)
	b.Run("qatorlab", func(b *testing.B) {
		for b.Loop() {
			qatorlab(m, t)
		}
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n*n), "ns/el")
	})
	for _, k := range []int{8, 16, 32, 64} {
		b.Run(fmt.Sprintf("b=%d", k), func(b *testing.B) {
			for b.Loop() {
				blokla(m, t, k)
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n*n), "ns/el")
		})
	}
}
