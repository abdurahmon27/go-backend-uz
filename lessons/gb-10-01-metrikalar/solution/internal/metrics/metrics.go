// Package metrics counts completed HTTP requests. Labels come from ServeMux patterns.
package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var GoodBuckets = []float64{0.015, 0.025, 0.075, 0.085, 0.1, 0.25, 1}

type Metrics struct {
	Registry *prometheus.Registry
	Requests *prometheus.CounterVec
	Errors   *prometheus.CounterVec
	Duration *prometheus.HistogramVec
}

func New(buckets []float64) *Metrics {
	m := &Metrics{Registry: prometheus.NewRegistry()}
	m.Requests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "bozor_http_requests_total", Help: "Completed HTTP requests.",
	}, []string{"route", "status"})
	m.Errors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "bozor_http_errors_total", Help: "Completed HTTP requests with status 500 or above.",
	}, []string{"route"})
	m.Duration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "bozor_http_request_duration_seconds", Help: "Completed HTTP request duration in seconds.",
		Buckets: buckets,
	}, []string{"route", "status"})
	m.Registry.MustRegister(m.Requests, m.Errors, m.Duration, collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return m
}

// HandlerFor is promhttp.Handler's explicit-registry equivalent; no global registry.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{EnableOpenMetrics: false})
}

// UnmatchedRoute — TASK.md: mux topmagan yoʻllar uchun bitta cheklangan yorliq qaytaring.
func UnmatchedRoute(path string) string {
	return "unmatched"
}

func Route(mux *http.ServeMux, r *http.Request) string {
	_, pattern := mux.Handler(r)
	if pattern == "" {
		return UnmatchedRoute(r.URL.Path)
	}
	return pattern
}

func (m *Metrics) Wrap(mux *http.ServeMux, next http.Handler) http.Handler {
	return m.WrapRoute(func(r *http.Request) string { return Route(mux, r) }, next)
}

// WrapRoute is used by the isolated lab to demonstrate the deliberately unsafe raw-path label.
// Production calls Wrap. Duration includes handler and counter updates, excluding route lookup and client delivery.
func (m *Metrics) WrapRoute(route func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		label := route(r)
		start := time.Now()
		rec := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		statusText := strconv.Itoa(status)
		m.Requests.WithLabelValues(label, statusText).Inc()
		if status >= 500 {
			m.Errors.WithLabelValues(label).Inc()
		}
		m.Duration.WithLabelValues(label, statusText).Observe(time.Since(start).Seconds())
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	// Informational headers do not commit the final response (101 is final).
	if status >= 100 && status < 200 && status != http.StatusSwitchingProtocols {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
