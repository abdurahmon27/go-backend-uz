// Package bigo funksiya vaqti kirish o'lchami n ikki barobar oshganda qanday o'sishini o'lchaydi
// (doubling): T(2n)/T(n) nisbati ≈ 2 — chiziqli, ≈ 4 — kvadratik, 2 dan sal ko'p — n log n.
//
// Keyingi DSA darslari bu papkani o'z papkasiga ko'chiradi (har dars papkasi mustaqil).
package bigo

import (
	"fmt"
	"io"
	"testing"
)

// Doubling n0'dan boshlab n'ni olti marta ikki barobar oshiradi (n0 … 64·n0, yetti qator).
// Har n uchun kirishni gen(n) bilan bir marta yasaydi (vaqtga kirmaydi), f'ning bitta chaqiruvi
// necha millisekund olishini testing.Benchmark bilan o'lchaydi va oldingi qatorga nisbatini yozadi.
func Doubling[T any](
	w io.Writer,
	n0 int,
	gen func(n int) T,
	f func(T) bool,
) {
	fmt.Fprintf(w, "%8s %10s %7s\n", "n", "ms", "nisbat")
	prev := 0.0
	for n := n0; n <= n0*64; n *= 2 {
		in := gen(n)
		r := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				f(in)
			}
		})
		ms := float64(r.NsPerOp()) / 1e6
		if prev == 0 {
			fmt.Fprintf(w, "%8d %10.3f %7s\n", n, ms, "-")
		} else {
			fmt.Fprintf(w, "%8d %10.3f %7.2f\n", n, ms, ms/prev)
		}
		prev = ms
	}
}
