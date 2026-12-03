package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPreviewAdmissionTask(t *testing.T) {
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			if _, ok := r.Context().Deadline(); !ok {
				t.Error("preview ishida context deadline boʻlishi kerak")
			}
			close(entered)
			<-release
		}
		w.WriteHeader(204)
	})
	h := protectPreview(next, 1, time.Second)
	go func() {
		defer close(done)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/notification-preview", nil))
	}()
	<-entered
	rec := httptest.NewRecorder()
	rec.Header().Set("X-Request-Id", "lab-test")
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/notification-preview", nil))
	close(release)
	<-done
	if rec.Code != 503 || calls.Load() != 1 {
		t.Errorf("preview sigʻimi toʻlsa next chaqirilmasin: 503 kerak, hozir kod=%d chaqiriq=%d", rec.Code, calls.Load())
	}
	if rec.Result().Header.Get("Retry-After") != "1" || rec.Result().Header.Get("Content-Type") != "application/problem+json" {
		t.Errorf("preview rad javobi Retry-After: 1 va application/problem+json bilan boʻlsin: %v", rec.Result().Header)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["status"] != float64(503) || body["request_id"] != "lab-test" {
		t.Errorf("preview radida 503 problem JSON kerak: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/notification-preview", nil))
	if rec.Code != 204 {
		t.Errorf("ish tugagach joy qaytsin, kod=%d", rec.Code)
	}
}

func TestPreviewDeadlineTask(t *testing.T) {
	var cause error
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			cause = r.Context().Err()
		case <-time.After(100 * time.Millisecond):
		}
		previewUnavailable(w, r)
	})
	rec := httptest.NewRecorder()
	protectPreview(next, 1, 5*time.Millisecond).ServeHTTP(rec, httptest.NewRequest("GET", "/notification-preview", nil))
	if cause != context.DeadlineExceeded {
		t.Errorf("preview muddati dependency'ga yetsin: hozir %v", cause)
	}
	if rec.Code != 503 || rec.Result().Header.Get("Retry-After") != "1" {
		t.Error("preview deadline javobi 503 va Retry-After: 1 boʻlsin")
	}
}
