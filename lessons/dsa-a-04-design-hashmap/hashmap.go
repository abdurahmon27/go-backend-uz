package main

import "hash/maphash"

// entry — savatdagi bitta yozuv: kalit va qiymat.
type entry struct {
	key int
	val int
}

// MyHashMap — LeetCode 706 (Design HashMap): oʻsadigan hash jadval.
// Har savat (bucket) — yozuvlar slice'i; bir savatga tushgan kalitlar oʻsha slice'da turadi.
// Yozuvlar soni savatlar sonidan oshsa, savatlar ikki barobar koʻpayadi va hamma yozuv
// yangi indeksiga koʻchiriladi (grow). Moved shu ishni sanaydi.
type MyHashMap struct {
	buckets [][]entry    // savatlar
	n       int          // yozuvlar soni
	seed    maphash.Seed // shu jadvalning tasodifiy seed'i
	Moved   int          // oʻsishlarda jami koʻchirilgan yozuvlar
}

// Constructor 8 ta boʻsh savatli jadval qaytaradi (LeetCode imzosi).
func Constructor() MyHashMap {
	return MyHashMap{buckets: make([][]entry, 8), seed: maphash.MakeSeed()}
}

// index kalit qaysi savatga tushishini hisoblaydi: seed bilan hash, keyin savatlar soniga qoldiq.
func (m *MyHashMap) index(key int) int {
	h := maphash.Comparable(m.seed, key)
	return int(h % uint64(len(m.buckets)))
}

// Put kalitga qiymat yozadi: kalit bor boʻlsa qiymatni almashtiradi, yoʻq boʻlsa qoʻshadi.
func (m *MyHashMap) Put(key int, value int) {
	b := m.index(key)
	for i, e := range m.buckets[b] {
		if e.key == key {
			m.buckets[b][i].val = value
			return
		}
	}
	m.buckets[b] = append(m.buckets[b], entry{key, value})
	m.n++
	if m.n > len(m.buckets) {
		m.grow()
	}
}

// grow savatlarni ikki barobar koʻpaytiradi va har yozuvni yangi indeksiga koʻchiradi.
func (m *MyHashMap) grow() {
	old := m.buckets
	m.buckets = make([][]entry, 2*len(old))
	for _, bucket := range old {
		for _, e := range bucket {
			b := m.index(e.key)
			m.buckets[b] = append(m.buckets[b], e)
			m.Moved++
		}
	}
}

// Get kalitning qiymatini qaytaradi, kalit yoʻq boʻlsa -1.
func (m *MyHashMap) Get(key int) int {
	for _, e := range m.buckets[m.index(key)] {
		if e.key == key {
			return e.val
		}
	}
	return -1
}

// Remove kalitni oʻchiradi: oxirgi yozuv oʻchirilgan joyga qoʻyiladi, savat bittaga qisqaradi.
// Hozir jadval kichraymaydi: bu — TASK.md vazifasi.
func (m *MyHashMap) Remove(key int) {
	b := m.index(key)
	bucket := m.buckets[b]
	for i, e := range bucket {
		if e.key == key {
			last := len(bucket) - 1
			bucket[i] = bucket[last]
			m.buckets[b] = bucket[:last]
			m.n--
			return
		}
	}
}

// Buckets savatlar sonini qaytaradi (tekshiruv va oʻlchov uchun).
func (m *MyHashMap) Buckets() int {
	return len(m.buckets)
}
