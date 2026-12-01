package main

import (
	"math/rand/v2"
	"slices"
)

// Oʻlchov kirishlari (bench_test.go va go run . uchun). Seed qatʼiy: bir xil n — bir xil kirish.

// oddNums n ta toq son beradi, −99 999 … 99 999 oraligʻida (asl masala: |x| ≤ 10⁵).
// Uchta toq sonning yigʻindisi toq, demak hech qachon 0 emas: javob yoʻq, lekin ikkala
// yechim ham oxirigacha ishlaydi — qidiruvning eng yomon holati, javob yozish vaqti aralashmaydi.
func oddNums(n int) []int {
	r := rand.New(rand.NewPCG(15, uint64(n)))
	s := make([]int, n)
	for i := range s {
		s[i] = 2*r.IntN(100_000) - 99_999
	}
	return s
}

// pairAtEnd n ta saralangan son va target beradi (asl masala: |x| ≤ 1000): n−2 ta son
// −1000 … 249 oraligʻida, oxirida 499 va 500, target = 999. Javob yagona va eng oxirida:
// ikki koʻrsatkich ham, map ham hamma elementni koʻradi — ikkalasi uchun eng yomon holat.
func pairAtEnd(n int) ([]int, int) {
	r := rand.New(rand.NewPCG(167, uint64(n)))
	s := make([]int, 0, n)
	for range n - 2 {
		s = append(s, r.IntN(1250)-1000)
	}
	slices.Sort(s)
	return append(s, 499, 500), 999
}
