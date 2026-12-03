package tracing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const wire = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

func TestAttachTask(t *testing.T) {
	ctx := W3C.Extract(context.Background(), propagation.MapCarrier{"traceparent": wire, "tracestate": "bozor=lab"})
	h := http.Header{"Content-Type": {"application/json"}}
	Attach(ctx, h)
	if h.Get("traceparent") != wire {
		t.Fatalf("traceparent HTTP sarlavhasiga yozilsin: hozir %q", h.Get("traceparent"))
	}
	if h.Get("tracestate") != "bozor=lab" {
		t.Fatal("tracestate ham saqlansin")
	}
	if h.Get("Content-Type") != "application/json" {
		t.Fatal("Content-Type oʻzgarmasin")
	}
	if h.Get("baggage") != "" {
		t.Fatal("baggage koʻchmasin")
	}
	empty := http.Header{}
	Attach(context.Background(), empty)
	if empty.Get("traceparent") != "" {
		t.Fatal("span yoʻq context uchun traceparent yaratilmasin")
	}
}

func TestHTTPParentAndWorker(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec), sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(0))))
	defer tp.Shutdown(context.Background())
	mux := http.NewServeMux()
	var carrier propagation.MapCarrier
	mux.HandleFunc("POST /orders/{id}", func(w http.ResponseWriter, r *http.Request) { carrier = Carrier(r.Context()); w.WriteHeader(204) })
	req := httptest.NewRequest("POST", "/orders/41", nil)
	req.Header.Set("traceparent", wire)
	h := WithTracer(tp.Tracer("test"), mux, mux)
	h.ServeHTTP(httptest.NewRecorder(), req)
	spans := rec.Ended()
	if len(spans) != 1 || spans[0].Name() != "POST /orders/{id}" || spans[0].Parent().SpanID().String() != "00f067aa0ba902b7" {
		t.Fatalf("HTTP parent/route: %v", spans)
	}
	ctx := WorkerContext(context.Background(), carrier["traceparent"], carrier["tracestate"])
	_, sp := tp.Tracer("test").Start(ctx, "outbox.deliver", trace.WithSpanKind(trace.SpanKindConsumer))
	sp.End()
	spans = rec.Ended()
	if len(spans) != 2 || spans[1].Parent().SpanID() != spans[0].SpanContext().SpanID() || spans[1].SpanContext().TraceID() != spans[0].SpanContext().TraceID() {
		t.Fatal("worker API span'ining bolasi boʻlsin")
	}
	// ParentBased(0): sampled parent qoladi, roots va unsampled parent tashlanadi.
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/orders/41", nil))
	req.Header.Set("traceparent", wire[:len(wire)-2]+"00")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if len(rec.Ended()) != 2 {
		t.Fatal("root ratio nol va sampled emas parent yozilmasin")
	}
	bad := WorkerContext(context.Background(), "buzuq", "")
	if trace.SpanContextFromContext(bad).IsValid() {
		t.Fatal("buzuq traceparent qabul qilinmasin")
	}
}

func TestRatio(t *testing.T) {
	for _, v := range []string{"NaN", "-1", "2", "x"} {
		if _, err := Ratio(v); err == nil {
			t.Fatalf("%s rad etilsin", v)
		}
	}
	if r, err := Ratio(""); err != nil || r != .1 {
		t.Fatal(r, err)
	}
}

// Same middleware/handler, one core. syncer includes a real OTLP/HTTP ack for EVERY request.
// This is a deliberately synchronous cost bound, NOT the production batcher's throughput.
func BenchmarkHTTP(b *testing.B) {
	var tr trace.Tracer
	var tp *sdktrace.TracerProvider
	var failures atomic.Int64
	old := otel.GetErrorHandler()
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(error) { failures.Add(1) }))
	defer otel.SetErrorHandler(old)
	switch os.Getenv("TRACE_BENCH") {
	case "otlp":
		endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
		if endpoint == "" {
			b.Fatal("OTEL_EXPORTER_OTLP_ENDPOINT qoʻying: Jaeger ishlasin")
		}
		exp, err := otlptracehttp.New(context.Background(), otlptracehttp.WithEndpointURL(endpoint), otlptracehttp.WithURLPath("/v1/traces"))
		if err != nil {
			b.Fatal(err)
		}
		tp = sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp), sdktrace.WithSampler(sdktrace.AlwaysSample()), sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", "bozor-bench"))))
		tr = tp.Tracer("bench")
	default:
		tr = noop.NewTracerProvider().Tracer("bench")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	h := WithTracer(tr, mux, mux)
	req := httptest.NewRequest("GET", "/health", nil)
	w := &discardWriter{header: make(http.Header)}
	b.ReportAllocs()
	for b.Loop() {
		h.ServeHTTP(w, req)
	}
	if tp != nil {
		if err := tp.Shutdown(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
	if failures.Load() != 0 {
		b.Fatalf("export xatolari: %d", failures.Load())
	}
}

type discardWriter struct{ header http.Header }

func (w *discardWriter) Header() http.Header         { return w.header }
func (w *discardWriter) WriteHeader(int)             {}
func (w *discardWriter) Write(p []byte) (int, error) { return len(p), nil }
