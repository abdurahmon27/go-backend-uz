// Package tracing — GB-10.02: OTLP va W3C kontekst.
package tracing

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// Faqat traceparent va tracestate; cookie, body va baggage yoʻq.
var W3C = propagation.TraceContext{}

func New(ctx context.Context, service, endpoint string, ratio float64) (*sdktrace.TracerProvider, error) {
	if !(ratio >= 0 && ratio <= 1) {
		return nil, fmt.Errorf("sampling 0..1 boʻlsin")
	}
	exp, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint), otlptracehttp.WithURLPath("/v1/traces"), otlptracehttp.WithTimeout(2*time.Second))
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", service))),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))),
		sdktrace.WithBatcher(exp, sdktrace.WithMaxQueueSize(2048), sdktrace.WithMaxExportBatchSize(512)),
	)
	otel.SetTracerProvider(tp)
	return tp, nil
}

// Signal context'i bekor boʻlgan: Shutdown yangi deadline oladi va batch'ni chiqaradi.
func Stop(tp *sdktrace.TracerProvider) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return tp.Shutdown(ctx)
}
func Ratio(value string) (float64, error) {
	if value == "" {
		return .1, nil
	}
	r, err := strconv.ParseFloat(value, 64)
	if err != nil || !(r >= 0 && r <= 1) {
		return 0, fmt.Errorf("BOZOR_TRACE_RATIO 0..1 boʻlsin")
	}
	return r, nil
}
func HTTP(mux *http.ServeMux, next http.Handler) http.Handler {
	return WithTracer(otel.Tracer("bozor/http"), mux, next)
}

// Qoʻlda middleware: Extract → SERVER span → next → End. Raw URL/ID yozilmaydi.
func WithTracer(tr trace.Tracer, mux *http.ServeMux, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, route := mux.Handler(r)
		if route == "" {
			route = "unmatched"
		}
		ctx := W3C.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, span := tr.Start(ctx, route, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		rec := &statusWriter{ResponseWriter: w, status: 200}
		defer func() {
			span.SetAttributes(attribute.Int("http.response.status_code", rec.status))
			if rec.status >= 500 {
				span.SetStatus(codes.Error, "HTTP server xatosi")
			}
		}()
		next.ServeHTTP(rec, r.WithContext(ctx))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *statusWriter) WriteHeader(code int) {
	if code < 200 {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	if w.wrote {
		return
	}
	w.wrote = true
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(p)
}

// pgx.QueryTracer: returned context TraceQueryEnd'gacha yetadi.
// QueryRow'da End Scan tugagach; Query'da rows yopilgach ishlaydi.
// SQL argumentlari/matni yozilmaydi: faqat operation.
type QueryHook struct{}

func (QueryHook) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	op := "query"
	if words := strings.Fields(data.SQL); len(words) > 0 {
		op = strings.ToUpper(words[0])
	}
	ctx, _ = otel.Tracer("bozor/postgres").Start(ctx, "postgres."+op, trace.WithSpanKind(trace.SpanKindClient))
	return ctx
}
func (QueryHook) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	span := trace.SpanFromContext(ctx)
	if data.Err != nil {
		span.SetStatus(codes.Error, "Postgres soʻrovi xato")
	}
	span.End()
}

// Carrier biznes transaction bilan birga outbox'ga yoziladi.
func Carrier(ctx context.Context) propagation.MapCarrier {
	c := propagation.MapCarrier{}
	W3C.Inject(ctx, c)
	return c
}
func WorkerContext(ctx context.Context, parent, state string) context.Context {
	return W3C.Extract(ctx, propagation.MapCarrier{"traceparent": parent, "tracestate": state})
}

// Attach — TASK.md: consumer kontekstini chiquvchi HTTP sarlavhasiga yozing.
func Attach(ctx context.Context, header http.Header) {
	// TODO: W3C.Inject va propagation.HeaderCarrier ishlating.
}
