package metrics

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestUnmatchedRouteTask(t *testing.T) {
	mux := http.NewServeMux()
	for _, path := range []string{"/yoq/1", "/yoq/2", "/yoq/user-99"} {
		if got := Route(mux, httptest.NewRequest("GET", path, nil)); got != "unmatched" {
			t.Errorf("topilmagan yoʻllar route=unmatched boʻlishi kerak; %s uchun %q chiqdi", path, got)
		}
	}
}
func TestKnownRouteAnd503(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) })
	m := New(GoodBuckets)
	h := m.Wrap(mux, mux)
	for _, id := range []string{"1", "2"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/products/"+id, nil))
	}
	if got := testutil.ToFloat64(m.Requests.WithLabelValues("GET /products/{id}", "503")); got != 2 {
		t.Fatalf("503 soʻrovlari: %v", got)
	}
	if got := testutil.ToFloat64(m.Errors.WithLabelValues("GET /products/{id}")); got != 2 {
		t.Fatalf("503 Errors ichida ham sanalsin: %v", got)
	}
}
func TestWriterAndExposition(t *testing.T) {
	for _, mode := range []string{"empty", "body", "double", "info"} {
		t.Run(mode, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
				switch mode {
				case "body":
					fmt.Fprint(w, "ok")
				case "double":
					w.WriteHeader(204)
					w.WriteHeader(503)
				case "info":
					w.WriteHeader(103)
					w.WriteHeader(204)
				}
			})
			m := New(GoodBuckets)
			m.Wrap(mux, mux).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/health", nil))
			status := "200"
			if mode == "double" || mode == "info" {
				status = "204"
			}
			if got := testutil.ToFloat64(m.Requests.WithLabelValues("GET /health", status)); got != 1 {
				t.Fatal(got)
			}
			out := httptest.NewRecorder()
			m.Handler().ServeHTTP(out, httptest.NewRequest("GET", "/metrics", nil))
			for _, token := range []string{"# HELP bozor_http_requests_total", "# TYPE bozor_http_request_duration_seconds histogram", "_bucket{", "le=", "_sum{", "_count{"} {
				if !strings.Contains(out.Body.String(), token) {
					t.Fatal(token)
				}
			}
		})
	}
}
func BenchmarkRequest(b *testing.B) {
	for _, measured := range []bool{false, true} {
		name := "plain"
		if measured {
			name = "metrics"
		}
		b.Run(name, func(b *testing.B) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
			var h http.Handler = mux
			if measured {
				h = New(GoodBuckets).Wrap(mux, mux)
			}
			r := httptest.NewRequest("GET", "/health", nil)
			w := &discardWriter{header: make(http.Header)}
			h.ServeHTTP(w, r) // warm metric children and routing outside the timer
			b.ReportAllocs()
			for b.Loop() {
				h.ServeHTTP(w, r)
			}
		})
	}
}

type discardWriter struct{ header http.Header }

func (w *discardWriter) Header() http.Header         { return w.header }
func (w *discardWriter) WriteHeader(int)             {}
func (w *discardWriter) Write(b []byte) (int, error) { return len(b), nil }

func TestSuccessfulLatencySeparateFrom503(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /preview", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("busy") == "1" {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	})
	m := New(GoodBuckets)
	h := m.Wrap(mux, mux)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/preview", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/preview?busy=1", nil))
	out := httptest.NewRecorder()
	m.Handler().ServeHTTP(out, httptest.NewRequest("GET", "/metrics", nil))
	for _, status := range []string{"204", "503"} {
		needle := `bozor_http_request_duration_seconds_count{route="GET /preview",status="` + status + `"} 1`
		if !strings.Contains(out.Body.String(), needle) {
			t.Fatal("muvaffaqiyat va rad vaqtlari ajralsin: " + needle)
		}
	}
}
func TestCanonicalRedirectLabelBounded(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products/{id}", func(http.ResponseWriter, *http.Request) {})
	for _, path := range []string{"/products//1", "/products//2", "/products/../products/1"} {
		got := Route(mux, httptest.NewRequest("GET", path, nil))
		if got != "GET /products/{id}" {
			t.Fatalf("redirect raw path label boʻlmasin: %q", got)
		}
	}
}
