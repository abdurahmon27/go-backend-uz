package main

import "net/http"

// stats — server ishga tushgandan beri kelgan soʻrovlar soni.
type stats struct {
	requests int64
}

// count — middleware: har soʻrovda sanagichni bittaga oshiradi.
func (s *stats) count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests++
		next.ServeHTTP(w, r)
	})
}
