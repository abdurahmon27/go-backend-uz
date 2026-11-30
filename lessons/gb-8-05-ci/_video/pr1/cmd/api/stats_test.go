package main

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// get — h'ga bitta GET /health soʻrovi; javob kodi.
func get(h http.Handler) int {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	return rec.Code
}

func TestCount(t *testing.T) {
	var s stats
	h := s.count(http.HandlerFunc(healthHandler))
	for range 3 {
		get(h)
	}
	if s.requests != 3 {
		t.Errorf("3 ta soʻrovdan keyin sanagich %d", s.requests)
	}
}

// Server har soʻrovni alohida goroutine'da ishlatadi: test ham 50 ta soʻrovni bir vaqtda yuboradi.
func TestCountParallel(t *testing.T) {
	var s stats
	h := s.count(http.HandlerFunc(healthHandler))
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if code := get(h); code != http.StatusOK {
				t.Errorf("status %d, kutilgan 200", code)
			}
		})
	}
	wg.Wait()
}
