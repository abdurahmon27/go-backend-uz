package main

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// Videodagi oʻlchovlar. Tekshiruvga kirmaydi, hech qachon yiqilmaydi.
// Ishga tushirish (bitta P-yadroga bogʻlab): taskset -c 6 go test -run '^$' -bench .
// Kirishlar b.Loop'dan oldin yasaladi (vaqtga kirmaydi); b.Loop sikl ichidagi chaqiruvlarning
// natijasini tirik saqlaydi, kompilyator ishni olib tashlay olmaydi (go doc testing.B.Loop).

// pool — qidiruv qiymatlari soni (2²⁰, ikkining darajasi: k&(pool-1) = k % pool). Katta boʻlgani uchun
// protsessor qiymatlar ketma-ketligini yodlab qola olmaydi (1024 talik sikl buni qisman qilardi).
const pool = 1 << 20

// sortedInput n ta saralangan, takrorsiz son (0, 3, 6, …) va pool ta qidiruv qiymati qaytaradi.
// Qiymatlar slice ichidan, qatʼiy seed bilan tasodifiy: har chaqiruv boshqa yoʻldan yuradi.
func sortedInput(n int) (nums, targets []int) {
	nums = make([]int, n)
	for i := range nums {
		nums[i] = 3 * i
	}
	r := rand.New(rand.NewPCG(6, uint64(n)))
	targets = make([]int, pool)
	for k := range targets {
		targets[k] = nums[r.IntN(n)]
	}
	return nums, targets
}

var versions = []struct {
	name string
	f    func([]int, int) int
	maxN int
}{
	{"linear", searchLinear, 1 << 20},
	{"binary", search, 1 << 24},
}

// BenchmarkMillion — n = 2²⁰ = 1 048 576 narx: chiziqli qidiruv vs binary search, bir xil qiymatlar.
func BenchmarkMillion(b *testing.B) {
	nums, targets := sortedInput(1 << 20)
	for _, v := range versions {
		b.Run("impl="+v.name, func(b *testing.B) {
			k := 0
			for b.Loop() {
				v.f(nums, targets[k&(pool-1)])
				k++
			}
		})
	}
}

// BenchmarkDoubling — n = 2¹⁰ … 2²⁴ (linear 2²⁰ gacha): n ikki barobar oshganda bitta chaqiruv vaqti.
func BenchmarkDoubling(b *testing.B) {
	for _, v := range versions {
		for n := 1 << 10; n <= v.maxN; n *= 2 {
			nums, targets := sortedInput(n)
			b.Run(fmt.Sprintf("impl=%s/n=%d", v.name, n), func(b *testing.B) {
				k := 0
				for b.Loop() {
					v.f(nums, targets[k&(pool-1)])
					k++
				}
			})
		}
	}
}
