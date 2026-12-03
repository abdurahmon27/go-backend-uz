package main

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkWindow(b *testing.B) {
	for n := 256; n <= 16384; n *= 2 {
		s := strings.Repeat("A", n) // B yo'q: hech bir boshlanish erta javob topmaydi.
		b.Run(fmt.Sprintf("n=%d/impl=brute", n), func(b *testing.B) {
			for b.Loop() {
				minWindowBrute(s, "AB")
			}
		})
		b.Run(fmt.Sprintf("n=%d/impl=window", n), func(b *testing.B) {
			for b.Loop() {
				minWindow(s, "AB")
			}
		})
	}
}
func BenchmarkLongest(b *testing.B) {
	for n := 256; n <= 16384; n *= 2 {
		s := strings.Repeat("nonvoy", (n+5)/6)[:n]
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for b.Loop() {
				lengthOfLongestSubstring(s)
			}
		})
	}
}
