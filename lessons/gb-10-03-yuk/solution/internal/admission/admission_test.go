package admission

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSaturationAndReuse(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	h := New(1, time.Second).Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(entered)
			<-release
		}
		w.WriteHeader(204)
	}))
	done := make(chan struct{})
	go func() { defer close(done); h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil)) }()
	<-entered
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 503 || rec.Result().Header.Get("Retry-After") != "1" || calls.Load() != 1 {
		t.Errorf("joy toʻlsa dependency chaqirilmasin: 503 va Retry-After: 1 kerak; kod=%d chaqiriq=%d", rec.Code, calls.Load())
	}
	close(release)
	<-done
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 204 {
		t.Errorf("tugagan ish joyni qaytarsin, kod=%d", rec.Code)
	}
}

func TestDeadlineAndParentCancellation(t *testing.T) {
	for _, parentCanceled := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		if parentCanceled {
			cancel()
		}
		h := New(1, 5*time.Millisecond).Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := r.Context().Deadline(); !ok {
				t.Error("har qabul qilingan ishda deadline boʻlsin")
			}
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
				t.Error("bekor qilish dependency'ga yetmadi")
			}
		}))
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/", nil))
		cancel()
	}
}
