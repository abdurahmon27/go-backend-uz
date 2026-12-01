package main

import (
	"math/rand/v2"
	"slices"
)

// Oʻlchov kirishlari (bench_test.go va go run . uchun). Seed qatʼiy: bir xil n — bir xil kirish.

// distinctWords n ta 8 harfli soʻz beradi (a … z), hech qaysi ikkitasi anagram emas:
// har soʻz oʻz guruhida, groupBrute uchun eng yomon holat (n(n−1)/2 solishtirish).
func distinctWords(n int) []string {
	r := rand.New(rand.NewPCG(1, uint64(n)))
	seen := make(map[string]bool, n)
	words := make([]string, 0, n)
	for len(words) < n {
		w := randomWord(r, 8)
		b := []byte(w)
		slices.Sort(b)
		if !seen[string(b)] {
			seen[string(b)] = true
			words = append(words, w)
		}
	}
	return words
}

// anagramWords n ta soʻz beradi: n/4 ta tasodifiy 8 harfli soʻz va har biridan
// 4 ta aralashtirilgan nusxa (anagram), hammasi aralash tartibda — n/4 guruh.
func anagramWords(n int) []string {
	r := rand.New(rand.NewPCG(2, uint64(n)))
	words := make([]string, 0, n)
	for len(words) < n {
		w := []byte(randomWord(r, 8))
		for range 4 {
			r.Shuffle(len(w), func(i, j int) { w[i], w[j] = w[j], w[i] })
			words = append(words, string(w))
		}
	}
	words = words[:n]
	r.Shuffle(len(words), func(i, j int) { words[i], words[j] = words[j], words[i] })
	return words
}

// randomWord n ta tasodifiy kichik lotin harfidan soʻz yasaydi.
func randomWord(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('a' + r.IntN(26))
	}
	return string(b)
}
