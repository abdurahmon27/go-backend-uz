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
