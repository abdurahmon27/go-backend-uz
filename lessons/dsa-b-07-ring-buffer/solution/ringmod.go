package main

// RingMod — videoda birinchi yozilgan versiya: indeks % bilan. Faqat oʻlchov uchun saqlangan
// (BenchmarkQueue/impl=ring-mod); asosiy Ring at() bilan ishlaydi.
type RingMod[T any] struct {
	buf  []T
	head int
	n    int
}

func (r *RingMod[T]) Push(x T) bool {
	if r.n == len(r.buf) {
		return false
	}
	r.buf[(r.head+r.n)%len(r.buf)] = x
	r.n++
	return true
}

func (r *RingMod[T]) Pop() (T, bool) {
	var zero T
	if r.n == 0 {
		return zero, false
	}
	x := r.buf[r.head]
	r.buf[r.head] = zero
	r.head = (r.head + 1) % len(r.buf)
	r.n--
	return x, true
}

// badBack — ataylab xato (video, umumiy xato): oxirgi indeksni halqaga qaytarmaslik.
func (r *RingMod[T]) badBack() T { return r.buf[r.head+r.n-1] }
