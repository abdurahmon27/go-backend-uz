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
	Moved   int          // oʻsish va kichrayishda jami koʻchirilgan yozuvlar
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

// grow savatlarni ikki barobar koʻpaytiradi.
func (m *MyHashMap) grow() {
	m.resize(2 * len(m.buckets))
}

// resize size ta yangi savat ochadi va har yozuvni yangi indeksiga koʻchiradi (oʻsish ham,
// kichrayish ham). Har koʻchirish Moved'ga qoʻshiladi.
func (m *MyHashMap) resize(size int) {
	old := m.buckets
	m.buckets = make([][]entry, size)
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
// Yozuvlar savatlarning toʻrtdan biridan kam qolsa (va savatlar 8 dan koʻp boʻlsa), jadval ikki
// barobar kichrayadi. Chegara yarmida emas, toʻrtdan birida: oʻsishdan keyin yozuvlar savatlarning
// yarmidan sal koʻp, shuning uchun bir-ikki Remove jadvalni darhol qayta kichraytirmaydi.
func (m *MyHashMap) Remove(key int) {
	b := m.index(key)
	bucket := m.buckets[b]
	for i, e := range bucket {
		if e.key == key {
			last := len(bucket) - 1
			bucket[i] = bucket[last]
			m.buckets[b] = bucket[:last]
			m.n--
			if m.n < len(m.buckets)/4 && len(m.buckets) > 8 {
				m.resize(len(m.buckets) / 2)
			}
			return
		}
	}
}

// Buckets savatlar sonini qaytaradi (tekshiruv va oʻlchov uchun).
func (m *MyHashMap) Buckets() int {
	return len(m.buckets)
}
