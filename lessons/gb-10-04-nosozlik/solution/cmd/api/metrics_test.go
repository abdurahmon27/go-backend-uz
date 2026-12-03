package main

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abdurahmon27/bozor/internal/metrics"
)

func TestMetricsInternalListener(t *testing.T) {
	m := metrics.New(metrics.GoodBuckets)
	h := measuredHandler(nil, slog.New(slog.NewTextHandler(io.Discard, nil)), m)
	for _, path := range []string{"/health", "/metrics"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		want := 200
		if path == "/metrics" {
			want = 404
		}
		if rec.Code != want {
			t.Fatalf("ochiq %s: %d, kerak %d", path, rec.Code, want)
		}
	}
	rec := httptest.NewRecorder()
	metricsMux(m).ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `bozor_http_requests_total{route="GET /health",status="200"} 1`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	metricsMux(m).ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if rec.Code != 404 {
		t.Fatal("ichki listener faqat /metrics")
	}
}
