package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"

	"dsa/bigo"
)

// Buyruqlar (README «Ishga tushirish»):
//
//	go run . sanoq royxat yoq   n ta Put: tanlangan jadvallarda jami amallar va nisbat
//	go run . sanoq plyus karra    (royxat, yoq, plyus, karra — variants.go)
//	go run . osish              MyHashMap: savatlar, koʻchirishlar, koʻchirish/n, bitta Put'dagi eng koʻp koʻchirish
//	go run . hujum 1024         2²⁰ ga karrali kalitlar, indeks key % len: doubling (vaqt va nisbat)
//	go run . seed 1024          oʻsha kalitlar, oʻsha countMap, indeks maphash seed bilan: doubling
//	go run . hujum-sanoq        hujum kalitlarida bitta Put'ga solishtirishlar: key % len va seed
func main() {
	if len(os.Args) >= 3 && os.Args[1] == "sanoq" && validRules(os.Args[2:]) {
		sanoq(os.Args[2:])
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "hujum-sanoq" {
		hujumSanoq()
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "osish" {
		osish()
		return
	}
	if len(os.Args) == 3 {
		n0, err := strconv.Atoi(os.Args[2])
		if err == nil && n0 > 0 {
			switch os.Args[1] {
			case "hujum":
				bigo.Doubling(os.Stdout, n0, attackKeys, func(keys []int) bool {
					m := newCountMap("karra", false)
					for _, k := range keys {
						m.Put(k, 1)
					}
					return m.n == len(keys)
				})
				return
			case "seed":
				bigo.Doubling(os.Stdout, n0, attackKeys, func(keys []int) bool {
					m := newCountMap("karra", true)
					for _, k := range keys {
						m.Put(k, 1)
					}
					return m.n == len(keys)
				})
				return
			}
		}
	}
	fmt.Fprintln(os.Stderr, "ishlatish: go run . sanoq royxat|yoq|plyus|karra … | osish | hujum-sanoq | hujum 1024 | seed 1024")
	os.Exit(2)
}

var ruleNames = map[string]string{"royxat": "roʻyxat", "yoq": "oʻsmaydi", "plyus": "+8 savat", "karra": "×2"}

func validRules(rules []string) bool {
	for _, r := range rules {
		if _, ok := ruleNames[r]; !ok {
			return false
		}
	}
	return true
}

// randomKeys n ta har xil tasodifiy kalit (mahsulot ID'lari, 0 … 10⁹), qatʼiy seed bilan (DSA-A.03).
func randomKeys(n int) []int {
	r := rand.New(rand.NewPCG(706, uint64(n)))
	seen := make(map[int]bool, n)
	keys := make([]int, 0, n)
	for len(keys) < n {
		k := r.IntN(1_000_000_000)
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	return keys
}

// attackKeys n ta kalit: 0, 2²⁰, 2·2²⁰, … — hammasi 2²⁰ ga karrali.
// key % len savatlar soni 2²⁰ dan oshmaguncha hammasini 0-savatga tushiradi.
func attackKeys(n int) []int {
	keys := make([]int, n)
	for i := range keys {
		keys[i] = i << 20
	}
	return keys
}

// sanoq: bir xil kalitlar tanlangan jadvallarga yoziladi; har jadval uchun jami amallar
// (kalit solishtirishlari + oʻsishda koʻchirishlar) va oldingi qatorga nisbat. Indeks: key % len.
func sanoq(rules []string) {
	fmt.Printf("%6s", "n")
	for _, r := range rules {
		fmt.Printf(" %11s %6s", ruleNames[r], "nisbat")
	}
	fmt.Println()
	prev := make([]int, len(rules))
	for n := 1024; n <= 65536; n *= 2 {
		keys := randomKeys(n)
		fmt.Printf("%6d", n)
		for j, rule := range rules {
			m := newCountMap(rule, false)
			for i, k := range keys {
				m.Put(k, i)
			}
			ops := m.Cmp + m.Moved
			if prev[j] == 0 {
				fmt.Printf(" %11d %6s", ops, "-")
			} else {
				fmt.Printf(" %11d %6.2f", ops, float64(ops)/float64(prev[j]))
			}
			prev[j] = ops
		}
		fmt.Println()
	}
}

// osish: videodagi MyHashMap'ning oʻz sanoqlari; «bittada» — bitta Put ichida koʻchirilgan eng koʻp yozuv.
func osish() {
	fmt.Printf("%9s %9s %9s %7s %9s\n", "n", "savatlar", "Moved", "Moved/n", "bittada")
	for _, n := range []int{10_000, 100_000, 1_000_000, 1 << 20, 1<<20 + 1} {
		m := Constructor()
		most := 0
		for i, k := range randomKeys(n) {
			before := m.Moved
			m.Put(k, i)
			most = max(most, m.Moved-before)
		}
		fmt.Printf("%9d %9d %9d %7.2f %9d\n", m.n, m.Buckets(), m.Moved, float64(m.Moved)/float64(m.n), most)
	}
}

// hujumSanoq: 2²⁰ ga karrali n ta kalit, ×2 oʻsish; bitta Put'ga oʻrtacha kalit solishtirishlari.
// key % len'da hammasi bitta savatda (≈ n/2), seed bilan esa n'ga bogʻliq emas.
func hujumSanoq() {
	fmt.Printf("%6s %12s %12s\n", "n", "key%len/Put", "seed/Put")
	for n := 1024; n <= 65536; n *= 2 {
		keys := attackKeys(n)
		mod, seed := newCountMap("karra", false), newCountMap("karra", true)
		for _, k := range keys {
			mod.Put(k, 1)
			seed.Put(k, 1)
		}
		fmt.Printf("%6d %12.2f %12.2f\n", n, float64(mod.Cmp)/float64(n), float64(seed.Cmp)/float64(n))
	}
}
