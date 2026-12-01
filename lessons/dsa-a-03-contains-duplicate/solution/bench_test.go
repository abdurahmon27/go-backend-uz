package main

import "testing"

// Asl masaladagi eng katta n = 100 000 (LeetCode 217), takrorsiz kirish (eng yomon holat).
// Bu benchmark vazifa tekshiruviga kirmaydi va hech qachon yiqilmaydi.
//
//	go test -run '^$' -bench ContainsDuplicate -count 10 . > natija/bench.txt
//	benchstat natija/bench.txt
//
// natija/bench.txt aslida natija/olchov.sh'dan: 10 aylanish, har birida -count 1, boshqa oʻlchovlar
// bilan navbatma-navbat (mashina band boʻlganda shovqin hamma versiyaga teng tushsin).
func BenchmarkContainsDuplicate(b *testing.B) {
	nums := distinctIDs(100_000)
	for _, name := range []string{"brute", "sort", "map"} {
		f := versions[name]
		b.Run("impl="+name, func(b *testing.B) {
			for b.Loop() {
				f(nums)
			}
		})
	}
}

// Katta n = 2²³ (8 388 608 ID, 64 MiB): O(n) map O(n log n) sort'dan sekinroqmi?
//
//	go test -run '^$' -bench Katta -count 10 . > natija/bench-katta.txt
//	benchstat -col /impl natija/bench-katta.txt
//
// natija/bench-katta.txt natija/olchov-katta.sh'dan (10 × -count 1).
func BenchmarkKatta(b *testing.B) {
	nums := distinctIDs(1 << 23)
	for _, name := range []string{"sort", "map"} {
		f := versions[name]
		b.Run("impl="+name, func(b *testing.B) {
			for b.Loop() {
				f(nums)
			}
		})
	}
}
