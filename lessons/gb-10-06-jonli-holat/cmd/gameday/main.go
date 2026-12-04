// gameday — bozor Store.List ustidagi lokal, faqat oʻqiydigan tajriba adapteri.
// Toʻliq cmd/api snapshoti saqlangan. Admission va retry bu adapterda aniq ulanadi;
// asosiy API /products route'ida ular ilgari avtomatik yoqilmagan.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/abdurahmon27/bozor"
	"github.com/abdurahmon27/bozor/internal/admission"
	"github.com/abdurahmon27/bozor/internal/metrics"
	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/abdurahmon27/bozor/internal/tracing"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", "127.0.0.1:19063", "lokal HTTP listener")
	retryOn := flag.Bool("retry", false, "GB-9.02 budgetli retry")
	flag.Parse()
	host, _, err := net.SplitHostPort(*addr)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return fmt.Errorf("addr loopback boʻlsin")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	tp, err := tracing.New(ctx, "bozor-gameday", os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"), 1)
	if err != nil {
		return err
	}
	defer tracing.Stop(tp)
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	cfg.MinConns, cfg.MaxConns = 8, 16
	cfg.ConnConfig.Tracer = tracing.QueryHook{}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(initCtx); err != nil {
		return err
	}
	db := stdlib.OpenDBFromPool(pool)
	provider, err := bozor.NewProvider(db)
	if err == nil {
		_, err = provider.Up(initCtx)
	}
	db.Close()
	if err != nil {
		return err
	}
	if _, err := pool.Exec(initCtx, bozor.SeedSQL, pgx.QueryExecModeSimpleProtocol); err != nil {
		return err
	}
	// Har fault oldidan sakkiz haqiqiy ulanish tayyor: connection setup latency bilan query latency aralashmasin.
	var warm []*pgxpool.Conn
	for range 8 {
		c, err := pool.Acquire(initCtx)
		if err != nil {
			for _, c := range warm {
				c.Release()
			}
			return err
		}
		rows, err := c.Query(initCtx, "SELECT id, name, price, stock FROM products ORDER BY id")
		if err != nil {
			c.Release()
			for _, c := range warm {
				c.Release()
			}
			return err
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			c.Release()
			for _, c := range warm {
				c.Release()
			}
			return err
		}
		warm = append(warm, c)
	}
	for _, c := range warm {
		c.Release()
	}
	st := store.New(pool)
	var attempts, admitted, deadlines atomic.Int64
	policy := retry.Policy{MaxAttempts: 1, Base: 20 * time.Millisecond, Max: 40 * time.Millisecond, Budget: retry.NewBudget(16, 0.1)}
	if *retryOn {
		policy.MaxAttempts = 2
	}
	work := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		admitted.Add(1)
		start := time.Now()
		var products []store.Product
		err := policy.Do(r.Context(), func(ctx context.Context) error {
			attempts.Add(1)
			attemptCtx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
			defer cancel()
			var err error
			products, err = st.List(attemptCtx)
			if errors.Is(err, context.DeadlineExceeded) {
				deadlines.Add(1)
			}
			return err
		})
		status := http.StatusOK
		if err != nil {
			status = http.StatusGatewayTimeout
		}
		sc := trace.SpanContextFromContext(r.Context())
		slog.Info("katalog", "trace_id", sc.TraceID().String(), "status", status, "dur_ms", time.Since(start).Milliseconds(), "err", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err == nil {
			_ = json.NewEncoder(w).Encode(products)
		}
	})
	mux := http.NewServeMux()
	mux.Handle("GET /products", admission.New(8, 700*time.Millisecond).Wrap(work))
	m := metrics.New(metrics.GoodBuckets)
	handler := tracing.HTTP(mux, m.Wrap(mux, mux))
	control := http.NewServeMux()
	control.Handle("GET /metrics", m.Handler())
	control.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]int64{"attempts": attempts.Load(), "admitted": admitted.Load(), "deadlines": deadlines.Load()})
	})
	server := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: time.Second, WriteTimeout: 2 * time.Second}
	monitor := &http.Server{Addr: "127.0.0.1:19142", Handler: control, ReadHeaderTimeout: time.Second, WriteTimeout: 2 * time.Second}
	errs := make(chan error, 2)
	go func() { errs <- server.ListenAndServe() }()
	go func() { errs <- monitor.ListenAndServe() }()
	defer server.Close()
	defer monitor.Close()
	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
	}
	shut, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return errors.Join(server.Shutdown(shut), monitor.Shutdown(shut))
}
