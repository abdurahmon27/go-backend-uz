// xato: oʻsishda yozuvlarni qayta joylash oʻrniga savatlarni copy bilan koʻchirish.
// Indeks — videoning birinchi varianti: key % len(buckets).
package main

import "fmt"

type entry struct {
	key int
	val int
}

type badMap struct {
	buckets [][]entry
	n       int
}

func (m *badMap) index(key int) int {
	return key % len(m.buckets)
}

func (m *badMap) Put(key int, value int) {
	b := m.index(key)
	m.buckets[b] = append(m.buckets[b], entry{key, value})
	m.n++
	if m.n > len(m.buckets) {
		m.grow()
	}
}

// grow — XATO: savatlar eski indeksida qoladi.
func (m *badMap) grow() {
	old := m.buckets
	m.buckets = make([][]entry, 2*len(old))
	copy(m.buckets, old)
}

func (m *badMap) Get(key int) int {
	for _, e := range m.buckets[m.index(key)] {
		if e.key == key {
			return e.val
		}
	}
	return -1
}

func main() {
	m := badMap{buckets: make([][]entry, 8)}
	for key := 1; key <= 9; key++ {
		m.Put(key, key*100)
	}
	fmt.Println("savatlar:", len(m.buckets))
	fmt.Println("Get(3) =", m.Get(3))
	fmt.Println("Get(9) =", m.Get(9))
}
