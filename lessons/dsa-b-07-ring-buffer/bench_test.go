package main

import (
	"fmt"
	"testing"
)

var sinkInt int
var sinkSlice []int

// BenchmarkQueue: aylanish chegaralarida 1024 element, Push dan keyin 1025; op = Push+Pop.
func BenchmarkQueue(b *testing.B) {
	const backlog = 1024
	b.Run("impl=ring-mod", func(b *testing.B) {
		r := RingMod[int]{buf: make([]int, backlog+1)}
		for i := range backlog {
			r.Push(i)
		}
		b.ReportAllocs()
		for b.Loop() {
			r.Push(1)
			x, _ := r.Pop()
			sinkInt += x
		}
	})
	b.Run("impl=ring-at", func(b *testing.B) {
		r := NewRing[int](backlog + 1)
		for i := range backlog {
			r.Push(i)
		}
		b.ReportAllocs()
		for b.Loop() {
			r.Push(1)
			x, _ := r.Pop()
			sinkInt += x
		}
	})
	b.Run("impl=slice", func(b *testing.B) {
		var s SliceQueue[int]
		for i := range backlog {
			s.Push(i)
		}
		b.ReportAllocs()
		for b.Loop() {
			s.Push(1)
			x, _ := s.Pop()
			sinkInt += x
		}
	})
	b.Run("impl=chan", func(b *testing.B) {
		ch := make(chan int, backlog+1)
		for i := range backlog {
			ch <- i
		}
		b.ReportAllocs()
		for b.Loop() {
			ch <- 1
			sinkInt += <-ch
		}
	})
}

// BenchmarkWindow: LeetCode 239, n = 65536, k = 1024.
func BenchmarkWindow(b *testing.B) {
	nums := randomNums(1 << 16)
	const k = 1024
	for _, impl := range []string{"brute", "deque"} {
		b.Run(fmt.Sprintf("k=%d/impl=%s", k, impl), func(b *testing.B) {
			f := maxSlidingWindow
			if impl == "brute" {
				f = maxBrute
			}
			b.ReportAllocs()
			for b.Loop() {
				sinkSlice = f(nums, k)
			}
		})
	}
}

// BenchmarkRingBacklog: Ring Push+Pop narxi navbat uzunligiga bogʻliq emasligini tekshiradi (O(1)).
func BenchmarkRingBacklog(b *testing.B) {
	for _, backlog := range []int{16, 1024, 65536} {
		b.Run(fmt.Sprintf("backlog=%d", backlog), func(b *testing.B) {
			r := NewRing[int](backlog + 1)
			for i := range backlog {
				r.Push(i)
			}
			for b.Loop() {
				r.Push(1)
				x, _ := r.Pop()
				sinkInt += x
			}
		})
	}
}
