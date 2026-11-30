package main

// Soʻrovlar sanagichi (GB-8.05: jamoadoshning PR'i). Birinchi variantda `requests int64` va `s.requests++` edi:
// soʻrovlar alohida goroutine'larda ishlaydi, ++ esa oʻqish va yozish — data race. Laptop'da `go test` oʻtdi,
// CI'dagi `go test -race` uni topdi. Tuzatish: atomic.Int64 (GB-7.05). Requests'ning receiver'i pointer:
// qiymat receiver struct'ni nusxalaydi, atomic.Int64 esa nusxalanmasligi kerak (go vet copylocks).

import (
	"net/http"
	"sync/atomic"
)

// stats — server ishga tushgandan beri kelgan soʻrovlar soni.
type stats struct {
	requests atomic.Int64
}

// count — middleware: har soʻrovda sanagichni bittaga oshiradi.
func (s *stats) count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

// Requests — hozirgacha kelgan soʻrovlar soni.
func (s *stats) Requests() int64 {
	return s.requests.Load()
}
