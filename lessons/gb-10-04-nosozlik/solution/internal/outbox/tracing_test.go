package outbox

import (
	"context"
	"testing"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/tracing"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

type parentPublisher struct{ seen trace.SpanContext }

func (p *parentPublisher) Publish(ctx context.Context, e events.Event) error {
	p.seen = trace.SpanContextFromContext(ctx)
	return nil
}
func TestTraceStoredAndExtracted(t *testing.T) {
	pool := pgtest.New(t)
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	old := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	defer otel.SetTracerProvider(old)
	defer tp.Shutdown(context.Background())
	ctx := tracing.W3C.Extract(context.Background(), propagation.MapCarrier{"traceparent": "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"})
	ctx, sp := tp.Tracer("test").Start(ctx, "API")
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := Add(ctx, tx, 41, events.OrderCreated, events.Created{UserID: 1}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	sp.End()
	var wire string
	if err := pool.QueryRow(context.Background(), "SELECT traceparent FROM outbox WHERE order_id=41").Scan(&wire); err != nil {
		t.Fatal(err)
	}
	if wire != tracing.Carrier(ctx)["traceparent"] {
		t.Fatal("traceparent transaction ichida saqlansin", wire)
	}
	pub := &parentPublisher{}
	r := Relay{Pool: pool, Pub: pub, Batch: 1}
	if n, err := r.Once(context.Background()); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	spans := rec.Ended()
	found := false
	for _, s := range spans {
		if s.Name() == "outbox.deliver" {
			found = true
			if s.Parent().SpanID() != sp.SpanContext().SpanID() || s.SpanContext().TraceID() != sp.SpanContext().TraceID() {
				t.Fatal("worker API parent bilan bir trace'da boʻlsin")
			}
		}
	}
	if !found || pub.seen.TraceID() != sp.SpanContext().TraceID() {
		t.Fatal("Publish consumer span context'ini olsin")
	}
}
