package main

// Ring sigʻimi oldindan berilgan FIFO navbat: halqa (ring buffer).
// head — birinchi element indeksi, n — elementlar soni; keyingi boʻsh joy at(head+n).
// Nusxalab ishlatmang: buf backing array umumiy (DSA-B.06 Stack bilan bir xil qoida).
// Bir nechta goroutine uchun xavfsiz emas: buning uchun channel yoki mutex kerak.
type Ring[T any] struct {
	buf  []T
	head int
	n    int
}

// NewRing sigʻimi capacity boʻlgan boʻsh halqa qaytaradi; buf bir marta ajratiladi.
func NewRing[T any](capacity int) Ring[T] {
	return Ring[T]{buf: make([]T, capacity)}
}

// at halqa indeksini qaytaradi: i < 2·len(buf) boʻlgani uchun bitta ayirish yetadi.
// runtime/chan.go ham % ishlatmaydi: recvx++ va recvx == dataqsiz boʻlsa 0.
func (r *Ring[T]) at(i int) int {
	if i >= len(r.buf) {
		i -= len(r.buf)
	}
	return i
}

// Push oxiriga qoʻshadi; joy yoʻq boʻlsa false (oʻsmaydi, kutmaydi).
func (r *Ring[T]) Push(x T) bool {
	if r.n == len(r.buf) {
		return false
	}
	r.buf[r.at(r.head+r.n)] = x
	r.n++
	return true
}

// Pop boshidan oladi va boʻshagan slotni nol qiymat bilan tozalaydi (GC, DSA-B.06).
func (r *Ring[T]) Pop() (T, bool) {
	var zero T
	if r.n == 0 {
		return zero, false
	}
	x := r.buf[r.head]
	r.buf[r.head] = zero
	r.head = r.at(r.head + 1)
	r.n--
	return x, true
}

// Len elementlar soni.
func (r *Ring[T]) Len() int { return r.n }

// Cap sigʻim (oʻzgarmaydi).
func (r *Ring[T]) Cap() int { return len(r.buf) }

// Front birinchi elementni olmasdan oʻqiydi.
func (r *Ring[T]) Front() (T, bool) {
	if r.n == 0 {
		var zero T
		return zero, false
	}
	return r.buf[r.head], true
}

// Back oxirgi elementni olmasdan oʻqiydi.
func (r *Ring[T]) Back() (T, bool) {
	if r.n == 0 {
		var zero T
		return zero, false
	}
	return r.buf[r.at(r.head+r.n-1)], true
}
