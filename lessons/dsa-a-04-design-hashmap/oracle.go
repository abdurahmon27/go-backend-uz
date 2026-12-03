package main

// pairMap — sekin, lekin toʻgʻriligi koʻrinib turgan oracle (DSA-A.07): hamma yozuv bitta
// slice'da, har amal uni boshidan oxirigacha koʻradi. MyHashMap bilan faqat entry turini
// boʻlishadi, kodini emas.
type pairMap struct {
	items []entry
}

func (p *pairMap) Put(key int, value int) {
	for i := range p.items {
		if p.items[i].key == key {
			p.items[i].val = value
			return
		}
	}
	p.items = append(p.items, entry{key, value})
}

func (p *pairMap) Get(key int) int {
	for _, e := range p.items {
		if e.key == key {
			return e.val
		}
	}
	return -1
}

func (p *pairMap) Remove(key int) {
	for i, e := range p.items {
		if e.key == key {
			p.items = append(p.items[:i], p.items[i+1:]...)
			return
		}
	}
}
