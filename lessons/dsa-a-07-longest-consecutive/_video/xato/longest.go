// Videodagi xatoli holat (DSA-A.07): longestSort takror kunlarni hisobga olmaydi.
// Qoʻlda yozilgan misollar oʻtadi, stress test va fuzz esa xatoni topadi:
//
//	go test -run Misollar ./_video/xato     # ok
//	go test -run Stress ./_video/xato       # FAIL: seed 1, …
//	go test -fuzz=FuzzLongest -fuzztime=60s ./_video/xato
//
// Tuzatilgan versiya: papka ildizidagi longest.go.
package main

import "slices"

func longestBrute(nums []int) int {
	best := 0
	for _, x := range nums {
		run := 1
		for slices.Contains(nums, x+run) {
			run++
		}
		best = max(best, run)
	}
	return best
}

// XATO: s[i] == s[i-1] (takror kun) ham «zanjir uzildi» deb hisoblanadi.
func longestSort(nums []int) int {
	s := slices.Clone(nums)
	slices.Sort(s)
	best, run := 0, 0
	for i := range s {
		if i == 0 || s[i] != s[i-1]+1 {
			run = 0
		}
		run++
		best = max(best, run)
	}
	return best
}

func main() {}
