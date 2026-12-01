package main

import (
	"flag"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// Videodagi oʻlchovlar. Tekshiruvga kirmaydi, hech qachon yiqilmaydi.
// Ishga tushirish (bitta P-yadroga bogʻlab): taskset -c 2 go test -run '^$' -bench . -benchmem

// BenchmarkIsAnagram — LeetCode 242: 10 000 harfli soʻz va uning aralashtirilgan nusxasi
// (asl masalada uzunlik 5·10⁴ gacha). map[rune]int sanoq vs [26]int sanoq.
func BenchmarkIsAnagram(b *testing.B) {
	r := rand.New(rand.NewPCG(3, 242))
	s := randomWord(r, 10_000)
	tb := []byte(s)
	r.Shuffle(len(tb), func(i, j int) { tb[i], tb[j] = tb[j], tb[i] })
	t := string(tb)
	b.Run("impl=map", func(b *testing.B) {
		for b.Loop() {
			isAnagram(s, t)
		}
	})
	b.Run("impl=arr", func(b *testing.B) {
		for b.Loop() {
			isAnagram26(s, t)
		}
	})
}

// BenchmarkGroup — LeetCode 49: 10 000 soʻz (asl masaladagi n chegarasi), 2500 guruh.
// Kalit: saralangan rune'lar (string) vs [26]int vs [26]uint8 (Chuqurroq: kalit hajmi).
func BenchmarkGroup(b *testing.B) {
	words := anagramWords(10_000)
	b.Run("impl=string", func(b *testing.B) {
		for b.Loop() {
			groupAnagrams(words)
		}
	})
	b.Run("impl=arr26", func(b *testing.B) {
		for b.Loop() {
			groupAnagrams26(words)
		}
	})
	b.Run("impl=arr26u8", func(b *testing.B) {
		for b.Loop() {
			groupAnagrams26u8(words)
		}
	})
}

var chegara = flag.Bool("chegara", false, "BenchmarkChegara'ni ham ishga tushirish (brute ~14 s bir chaqiruvga)")

// BenchmarkChegara — asl masaladagi chegara n = 10⁴, eng yomon holat (anagram yoʻq):
// oracle (groupBrute) vs kalit (groupAnagrams). Brute bitta chaqiruvi ~14 soniya, shuning uchun
// faqat -chegara bayrogʻi bilan: go test -run '^$' -bench Chegara -args -chegara
func BenchmarkChegara(b *testing.B) {
	if !*chegara {
		b.Skip("-chegara bayrogʻisiz oʻtkazib yuborildi (olchov.sh uni yoqadi)")
	}
	words := distinctWords(10_000)
	b.Run("impl=brute", func(b *testing.B) {
		for b.Loop() {
			groupBrute(words)
		}
	})
	b.Run("impl=string", func(b *testing.B) {
		for b.Loop() {
			groupAnagrams(words)
		}
	})
}

// groupAnagrams26u8 — groupAnagrams26 bilan bir xil, faqat sanoq bir baytda: kalit 26 bayt
// (208 emas). Go map'i 128 baytdan katta kalitni slotda emas, alohida xotirada saqlaydi.
func groupAnagrams26u8(strs []string) [][]string {
	groups := map[[26]uint8][]string{}
	for _, s := range strs {
		var key [26]uint8
		for _, c := range s {
			key[c-'a']++
		}
		groups[key] = append(groups[key], s)
	}
	return slices.Collect(maps.Values(groups))
}
