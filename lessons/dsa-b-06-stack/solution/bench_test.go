package main

import (
	"fmt"
	"testing"
)

var benchSink []int

func BenchmarkDaily(b *testing.B) {
	for _, n := range []int{128, 256, 512, 1024, 2048, 4096, 8192} {
		input := make([]int, n)
		for i := range input {
			input[i] = 58
		}
		for _, impl := range []string{"brute", "stack"} {
			b.Run(fmt.Sprintf("n=%d/impl=%s", n, impl), func(b *testing.B) {
				f := dailyBrute
				if impl == "stack" {
					f = dailyTemperatures
				}
				b.ReportAllocs()
				for b.Loop() {
					benchSink = f(input)
				}
			})
		}
	}
}
