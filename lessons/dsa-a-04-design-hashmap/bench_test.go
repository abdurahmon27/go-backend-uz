package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"testing"
	"time"
)

// Videodagi oʻlchovlar. Benchmark'lar hech qachon yiqilmaydi va vazifa tekshiruviga kirmaydi.
// Ishga tushirish: bash olchov.sh (README «Oʻlchovlar»).

// BenchmarkPut: n ta har xil kalitni boʻsh jadvalga yozish; ns/put — bitta Put'ning oʻrtacha vaqti
// (oʻsishlar ham ichida). Kalitlar oldindan tayyor (vaqtga kirmaydi).
func BenchmarkPut(b *testing.B) {
	for _, n := range []int{1 << 20} {
		keys := randomKeys(n)
		b.Run(fmt.Sprintf("impl=ours/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				m := Constructor()
				for i, k := range keys {
					m.Put(k, i)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/put")
		})
		b.Run(fmt.Sprintf("impl=gomap/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				m := map[int]int{}
				for i, k := range keys {
					m[k] = i
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/put")
		})
	}
}

// BenchmarkMaxPut: bitta jadvalga n ta Put, har biri alohida vaqt bilan; max-µs — eng sekin bitta Put.
// GC shu qurish davomida oʻchiriladi (debug.SetGCPercent(-1)): taskset bilan bitta yadroda GOMAXPROCS=1,
// GC ishi Put bilan bitta yadroda navbat kutadi va uning toʻxtashlari Put'ning oʻz ishiga aralashmasin.
// -benchtime 1x bilan ishlating: bitta namuna = bitta qurish. Bitta qurishning max'i shovqinli:
// 10 namunaning medianasi va oraligʻi oʻqiladi.
func BenchmarkMaxPut(b *testing.B) {
	for n := 1 << 12; n <= 1<<20; n *= 4 {
		keys := randomKeys(n)
		b.Run(fmt.Sprintf("impl=ours/n=%d", n), func(b *testing.B) {
			worst := maxPut(b, keys, func() func(k, v int) {
				m := Constructor()
				return m.Put
			})
			b.ReportMetric(float64(worst.Nanoseconds())/1e3, "max-µs")
		})
		b.Run(fmt.Sprintf("impl=gomap/n=%d", n), func(b *testing.B) {
			worst := maxPut(b, keys, func() func(k, v int) {
				m := map[int]int{}
				return func(k, v int) { m[k] = v }
			})
			b.ReportMetric(float64(worst.Nanoseconds())/1e3, "max-µs")
		})
	}
}

func maxPut(b *testing.B, keys []int, fresh func() func(k, v int)) time.Duration {
	runtime.GC()
	old := debug.SetGCPercent(-1)
	defer func() {
		debug.SetGCPercent(old)
		runtime.GC()
	}()
	var worst time.Duration
	for b.Loop() {
		put := fresh()
		for i, k := range keys {
			start := time.Now()
			put(k, i)
			worst = max(worst, time.Since(start))
		}
	}
	return worst
}

// BenchmarkHujum: 2²⁰ ga karrali n ta kalit, ikkala variant ham bitta kod (countMap, ×2 oʻsish):
// impl=mod — indeks key % len (hamma kalit bitta savatda), impl=seed — indeks maphash seed bilan.
func BenchmarkHujum(b *testing.B) {
	for _, n := range []int{8192} {
		keys := attackKeys(n)
		b.Run(fmt.Sprintf("impl=mod/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				m := newCountMap("karra", false)
				for _, k := range keys {
					m.Put(k, 1)
				}
			}
		})
		b.Run(fmt.Sprintf("impl=seed/n=%d", n), func(b *testing.B) {
			for b.Loop() {
				m := newCountMap("karra", true)
				for _, k := range keys {
					m.Put(k, 1)
				}
			}
		})
	}
}
