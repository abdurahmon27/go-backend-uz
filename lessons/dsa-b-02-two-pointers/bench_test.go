package main

import (
	"flag"
	"testing"
)

// Videodagi oʻlchovlar. Tekshiruvga kirmaydi, hech qachon yiqilmaydi.
// Ishga tushirish (bitta P-yadroga bogʻlab): taskset -c 6 go test -run '^$' -bench . -benchmem
// Kirishlar benchmark ichida, b.Loop'dan oldin yasaladi (vaqtga kirmaydi); b.Loop sikl ichidagi
// chaqiruvlarning natijasini tirik saqlaydi, kompilyator ishni olib tashlay olmaydi (go doc testing.B.Loop).

// BenchmarkTwoSum — LeetCode 167: n = 30 000 (asl masaladagi chegara), juft eng oxirida.
// Ikki koʻrsatkich (twoSum) vs DSA-A.02 dagi map versiyasi (twoSumMap), bir xil kirishda.
func BenchmarkTwoSum(b *testing.B) {
	nums, target := pairAtEnd(30_000)
	b.Run("impl=map", func(b *testing.B) {
		for b.Loop() {
			twoSumMap(nums, target)
		}
	})
	b.Run("impl=pointers", func(b *testing.B) {
		for b.Loop() {
			twoSum(nums, target)
		}
	})
}

var chegara = flag.Bool("chegara", false, "BenchmarkChegara'ni ham ishga tushirish (brute bir necha soniya bir chaqiruvga)")

// BenchmarkChegara — LeetCode 15 chegarasi n = 3000, javobsiz kirish (oddNums):
// uchta ichma-ich sikl (threeSumBrute) vs saralash + ikki koʻrsatkich (threeSum).
// Brute bir chaqiruvi bir necha soniya, shuning uchun faqat -chegara bayrogʻi bilan.
func BenchmarkChegara(b *testing.B) {
	if !*chegara {
		b.Skip("-chegara bayrogʻisiz oʻtkazib yuborildi (olchov.sh uni yoqadi)")
	}
	nums := oddNums(3000)
	b.Run("impl=brute", func(b *testing.B) {
		for b.Loop() {
			threeSumBrute(nums)
		}
	})
	b.Run("impl=pointers", func(b *testing.B) {
		for b.Loop() {
			threeSum(nums)
		}
	})
}
