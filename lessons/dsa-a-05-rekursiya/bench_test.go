package main

import (
	"fmt"
	"testing"
)

// Videodagi benchmark'lar (README «Oʻlchovlar», olchov.sh). Hech qachon yiqilmaydi va vazifa tekshiruviga kirmaydi.

// BenchmarkFib: fib(30) oddiy rekursiya va memo bilan.
func BenchmarkFib(b *testing.B) {
	impls := []struct {
		name string
		f    func(int) int
	}{{"oddiy", fib}, {"memo", fibMemo}}
	for _, im := range impls {
		b.Run("impl="+im.name, func(b *testing.B) {
			for b.Loop() {
				im.f(30)
			}
		})
	}
}

// BenchmarkPow: x^n, n = 10⁶: sikl (n koʻpaytirish) va myPow (yarmiga boʻlish).
func BenchmarkPow(b *testing.B) {
	impls := []struct {
		name string
		f    func(float64, int) float64
	}{{"sikl", powLoop}, {"tez", myPow}}
	for _, im := range impls {
		b.Run(fmt.Sprintf("impl=%s", im.name), func(b *testing.B) {
			for b.Loop() {
				im.f(1.0000001, 1_000_000)
			}
		})
	}
}
