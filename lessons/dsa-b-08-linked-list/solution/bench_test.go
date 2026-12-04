package main

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
)

// BenchmarkWalk — bitta O(n) yurish (yigʻindi) toʻrt xil xotirada, n = 2¹⁰ … 2²³:
//
//	slice    — []int, elementlar bitta massivda (8 bayt)
//	tartibli — ListNode lar ketma-ket yaratilgan va shu tartibda ulangan (16 bayt tugun)
//	aralash  — xuddi shunday yaratilgan, lekin aralash tartibda ulangan
//	stdlib   — container/list, PushBack bilan (Element + Value any)
//
// ns/el — bitta element (tugun) vaqti. Tayyorlash vaqtga kirmaydi (b.Loop birinchi chaqiruvda
// taymerni nolga qaytaradi), runtime.GC tayyorlash axlatini oʻlchovdan oldin yigʻadi (DSA-A.01).
func BenchmarkWalk(b *testing.B) {
	impls := map[string]func(n int) func() int{
		"slice": func(n int) func() int {
			s := make([]int, n)
			for i := range s {
				s[i] = i
			}
			return func() int { return sumSlice(s) }
		},
		"tartibli": func(n int) func() int {
			h := buildInOrder(n)
			return func() int { return sumList(h) }
		},
		"aralash": func(n int) func() int {
			h := buildShuffled(n, rand.New(rand.NewPCG(1, uint64(n))))
			return func() int { return sumList(h) }
		},
		"stdlib": func(n int) func() int {
			l := buildStd(n)
			return func() int { return sumStd(l) }
		},
	}
	for _, impl := range []string{"slice", "tartibli", "aralash", "stdlib"} {
		b.Run("impl="+impl, func(b *testing.B) {
			olcha(b, impls[impl])
		})
	}
}

// olcha — DSA-A.01 dagi harness: har n uchun alohida sub-benchmark, ns/el ustuni bilan.
func olcha(b *testing.B, tayyorla func(n int) func() int) {
	for k := 10; k <= 23; k++ {
		n := 1 << k
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			ish := tayyorla(n)
			runtime.GC()
			for b.Loop() {
				ish()
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/el")
		})
	}
}

// BenchmarkCycle — LeetCode 142, n = 10³, 10⁴ (asl masalaning eng kattasi), 10⁵; halqa oʻrtadan:
// map oracle (O(n) xotira) va fast/slow (O(1) xotira). -benchmem bilan.
func BenchmarkCycle(b *testing.B) {
	for _, n := range []int{1000, 10_000, 100_000} {
		head, _ := fromSlice(make([]int, n), n/2)
		b.Run(fmt.Sprintf("n=%d/impl=map", n), func(b *testing.B) {
			for b.Loop() {
				detectCycleMap(head)
			}
		})
		b.Run(fmt.Sprintf("n=%d/impl=floyd", n), func(b *testing.B) {
			for b.Loop() {
				detectCycle(head)
			}
		})
	}
}

// BenchmarkMiddle — oʻrtadagi elementni olib tashlab, yana oʻsha joyga qoʻyish:
// container/list (element pointeri qoʻlda: O(1)) va slice (slices.Delete + slices.Insert: O(n) koʻchirish).
func BenchmarkMiddle(b *testing.B) {
	for _, n := range []int{1 << 10, 1 << 13, 1 << 16} {
		b.Run(fmt.Sprintf("n=%d/impl=list", n), func(b *testing.B) {
			l := buildStd(n)
			e := l.Front()
			for range n / 2 {
				e = e.Next()
			}
			for b.Loop() {
				next := e.Next()
				v := l.Remove(e)
				e = l.InsertBefore(v, next)
			}
		})
		b.Run(fmt.Sprintf("n=%d/impl=slice", n), func(b *testing.B) {
			s := make([]int, n)
			for i := range s {
				s[i] = i
			}
			mid := n / 2
			for b.Loop() {
				v := s[mid]
				s = slices.Delete(s, mid, mid+1)
				s = slices.Insert(s, mid, v)
			}
		})
	}
}

// BenchmarkPalindrome — vazifadagi isPalindrome: starter (slice nusxa) B/op n bilan oʻsadi,
// toʻgʻri yechimda 0 B/op. -benchmem bilan.
func BenchmarkPalindrome(b *testing.B) {
	for _, n := range []int{1000, 10_000, 100_000} {
		vals := make([]int, n)
		for i := range n / 2 {
			vals[i], vals[n-1-i] = i%10, i%10
		}
		head, _ := fromSlice(vals, -1)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for b.Loop() {
				isPalindrome(head)
			}
		})
	}
}

// BenchmarkPushBack — container/list: har PushBack nechta ajratish? (-benchmem)
// Element 40 bayt (ajratishda 48 baytlik oʻlcham sinfi) + 255 dan katta int any ichida alohida ajratiladi.
// Roʻyxat har 4096 qoʻshishda Init bilan tozalanadi, heap cheksiz oʻsmasin.
func BenchmarkPushBack(b *testing.B) {
	l := buildStd(0)
	v := 1000
	for b.Loop() {
		v++
		if l.Len() == 4096 {
			l.Init()
		}
		l.PushBack(v)
	}
}
