package main

import "hash/maphash"

// countMap — oʻlchov uchun MyHashMap'ning nusxasi (Put va Get algoritmi hashmap.go bilan bir xil),
// lekin ikki narsani tanlash mumkin va har amal sanaladi:
//   - oʻsish qoidasi: "royxat" (1 savat, oʻsmaydi: oracle pairMap bilan bir xil solishtirishlar),
//     "yoq" (8 savat, oʻsmaydi), "plyus" (+8 savat), "karra" (ikki barobar);
//   - indeks: seeded=false → key % len (videoning birinchi varianti), true → maphash seed bilan.
//
// Cmp — Put va Get'dagi kalit solishtirishlari, Moved — oʻsishda koʻchirilgan yozuvlar,
// MaxMoved — bitta Put ichidagi eng koʻp koʻchirish. Moved va MaxMoved deterministik; Cmp seed'li indeksda oʻzgaradi (vaqt emas).
type countMap struct {
	buckets  [][]entry
	n        int
	rule     string
	seeded   bool
	seed     maphash.Seed
	Cmp      int
	Moved    int
	MaxMoved int
}

func newCountMap(rule string, seeded bool) *countMap {
	size := 8
	if rule == "royxat" {
		size = 1
	}
	return &countMap{buckets: make([][]entry, size), rule: rule, seeded: seeded, seed: maphash.MakeSeed()}
}

func (m *countMap) index(key int) int {
	if m.seeded {
		return int(maphash.Comparable(m.seed, key) % uint64(len(m.buckets)))
	}
	return key % len(m.buckets)
}

func (m *countMap) Put(key int, value int) {
	b := m.index(key)
	for i, e := range m.buckets[b] {
		m.Cmp++
		if e.key == key {
			m.buckets[b][i].val = value
			return
		}
	}
	m.buckets[b] = append(m.buckets[b], entry{key, value})
	m.n++
	if m.n > len(m.buckets) && (m.rule == "plyus" || m.rule == "karra") {
		size := 2 * len(m.buckets)
		if m.rule == "plyus" {
			size = len(m.buckets) + 8
		}
		m.grow(size)
	}
}

func (m *countMap) grow(size int) {
	old := m.buckets
	m.buckets = make([][]entry, size)
	moved := 0
	for _, bucket := range old {
		for _, e := range bucket {
			b := m.index(e.key)
			m.buckets[b] = append(m.buckets[b], e)
			moved++
		}
	}
	m.Moved += moved
	m.MaxMoved = max(m.MaxMoved, moved)
}

func (m *countMap) Get(key int) int {
	for _, e := range m.buckets[m.index(key)] {
		m.Cmp++
		if e.key == key {
			return e.val
		}
	}
	return -1
}
