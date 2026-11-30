package main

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
func (s stats) Requests() int64 {
	return s.requests.Load()
}
