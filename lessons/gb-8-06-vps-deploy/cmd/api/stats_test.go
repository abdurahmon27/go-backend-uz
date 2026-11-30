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
	if n := s.Requests(); n != 3 {
		t.Errorf("3 ta soʻrovdan keyin sanagich %d", n)
	}
}

// Server har soʻrovni alohida goroutine'da ishlatadi: test ham 50 ta soʻrovni bir vaqtda yuboradi.
// Data race'ni bu test emas, `go test -race` topadi (CI'da, GB-8.05).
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
	if n := s.Requests(); n != 50 {
		t.Errorf("50 ta soʻrovdan keyin sanagich %d", n)
	}
}
