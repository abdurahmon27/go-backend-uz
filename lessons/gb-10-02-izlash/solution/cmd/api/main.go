// api — bozor API'si (GB-6.08'dagi himoyalangan bozor), sozlamasi tashqaridan (GB-8.01), log'lari slog bilan (GB-8.02),
// endi signal kelganda yumshoq toʻxtaydi (GB-8.03, graceful shutdown):
// GB-8.04: Docker image'da ishlaydi (Dockerfile: multi-stage, distroless, root emas; compose.yaml: API + Postgres);
// «api health» — konteyner ichidagi tekshiruv (health.go).
//
//	SIGINT (Ctrl+C) yoki SIGTERM (kill, docker stop, systemctl stop) → yangi ulanish qabul qilinmaydi,
//	ishlayotgan soʻrovlar oxirigacha bajariladi, keyin Postgres pool'i yopiladi. GB-9.01: chek endi API'da emas —
//	buyurtma bilan birga jobs jadvaliga yoziladi, uni alohida jarayon cmd/worker bajaradi.
//	HTTP drain shutdownTimeout ichida; keyin trace flush uchun alohida 5 soniya bor.
//
//	docker compose up -d --wait
//	goose up                     (GOOSE_DRIVER, GOOSE_DBSTRING, GOOSE_MIGRATION_DIR: GB-5.06)
//	docker compose exec db psql -f /lab/seed.sql
//	cp .env.example .env         (bir marta; .env gitga tushmaydi)
//	set -a; . ./.env; set +a     (.env'dagi qatorlarni muhitga eksport qiladi)
//	go build ./cmd/api && ./api  → JSON log qatorlari stdout'ga (GB-8.02); Ctrl+C → "toʻxtash boshlandi", "toʻxtadi"
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abdurahmon27/bozor/internal/metrics"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/abdurahmon27/bozor/internal/tracing"
	"github.com/jackc/pgx/v5/pgxpool"
)

// shutdownTimeout — signaldan keyin toʻxtashga beriladigan eng koʻp vaqt (Shutdown).
// Compose API stop_grace_period 20 s: HTTP drain 8 s + keyingi trace flush 5 s uchun yetadi.
const shutdownTimeout = 8 * time.Second

// newServer — bozor API serveri (GB-4.04). Handler — newHandler: middleware zanjiri, ichida newMux (GB-6.01).
// logger — asosiy logger (GB-8.02).
// Toʻrt timeout (GB-8.03): har biri bitta ulanish serverni qancha band qila olishini cheklaydi.
func newServer(addr string, st *store.Store, logger *slog.Logger, tolov ...[]byte) *http.Server {
	return serverWithHandler(addr, newHandler(st, logger, tolov...))
}

func serverWithHandler(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,  // soʻrov qatori va sarlavhalar
		ReadTimeout:       10 * time.Second, // butun soʻrov, body bilan
		WriteTimeout:      30 * time.Second, // sarlavhalar oʻqilgandan javob yozilib boʻlguncha
		IdleTimeout:       time.Minute,      // keep-alive ulanish keyingi soʻrovni kutishi
	}
}

func main() {
	// GB-8.04: «api health» — konteyner ichidagi tekshiruv (compose healthcheck). Distroless image'da shell ham,
	// curl ham yoʻq, shuning uchun /health'ni binary'ning oʻzi soʻraydi: javob 200 boʻlsa 0, boʻlmasa 1 kodi.
	if len(os.Args) > 1 && os.Args[1] == "health" {
		if err := healthCheck(healthURL(os.Args[2:])); err != nil {
			fmt.Fprintln(os.Stderr, "health:", err)
			os.Exit(1)
		}
		return
	}
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return // -h: flag yordam matnini chiqardi, bu xato emas
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

// run — dasturning hammasi shu yerda (GB-5.10): xato qaytaradi, defer'lar ishlaydi, chiqish kodini main hal qiladi.
// Toʻxtash tartibi defer'lar bilan: run Shutdown tugagandagina qaytadi, keyin defer pool.Close() —
// Postgres'ni ishlatayotgan soʻrov qolmaganda.
func run(args []string) error {
	cfg, err := loadConfig(args)
	if err != nil {
		return err
	}
	// GB-8.02: log — JSON qatorlar, stdout'ga (Twelve-Factor App, XI. Logs). nil — standart sozlama: daraja Info.
	handler := slog.NewJSONHandler(os.Stdout, nil)
	logger := slog.New(handler)
	// slog.Default() ham shu logger: loggerFrom'ning zaxirasi va log paketi ham JSON yozadi, stdout'ga.
	slog.SetDefault(logger)
	logger.Info("config", "config", cfg) // cfg.LogValue() chaqiriladi: parol chiqmaydi

	// GB-8.03: SIGINT (Ctrl+C) yoki SIGTERM kelganda sigCtx bekor boʻladi. Signal endi dasturni oʻldirmaydi.
	// Eng boshida: Postgres'ga ulanish paytida kelgan signal ham ulanishni bekor qiladi (ctx sigCtx'dan).
	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(sigCtx, 5*time.Second)
	defer cancel()
	ratio, err := tracing.Ratio(os.Getenv("BOZOR_TRACE_RATIO"))
	if err != nil {
		return err
	}
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://127.0.0.1:14385"
	}
	tp, err := tracing.New(sigCtx, "bozor-api", endpoint, ratio)
	if err != nil {
		return err
	}
	defer func() {
		if err := tracing.Stop(tp); err != nil {
			slog.Error("trace shutdown", "err", err)
		}
	}()
	poolCfg, err := pgxpool.ParseConfig(cfg.databaseURL)
	if err != nil {
		return err
	}
	poolCfg.ConnConfig.Tracer = tracing.QueryHook{}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return err
	}
	// Server tugagach pool yopiladi; undan keyin tracing.Stop pending spanlarni chiqaradi.
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil { // baza ishlamasa server ishga tushmaydi
		return err
	}
	logger.Debug("Postgres ulandi") // Debug < Info: standart sozlamada yozilmaydi

	m := metrics.New(metrics.GoodBuckets)
	srv := serverWithHandler(cfg.addr(), measuredHandler(store.New(pool), logger, m, cfg.tolovSecrets...))
	metricsAddr := os.Getenv("BOZOR_METRICS_ADDR")
	if metricsAddr == "" {
		metricsAddr = "127.0.0.1:19076"
	}
	host, _, err := net.SplitHostPort(metricsAddr)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return fmt.Errorf("BOZOR_METRICS_ADDR loopback IP boʻlishi kerak")
	}
	ln, err := net.Listen("tcp", metricsAddr)
	if err != nil {
		return err
	}
	monitor := &http.Server{Handler: metricsMux(m), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: time.Minute}
	defer monitor.Close()
	defer srv.Close()
	srv.Handler = realIP(cfg.trustedProxy, srv.Handler) // GB-8.08: mijoz IP'si Caddy ortida (realip.go)
	errc := make(chan error, 2)
	go func() { errc <- srv.ListenAndServe() }()
	go func() { errc <- monitor.Serve(ln) }()
	logger.Info("bozor API ishga tushdi", "addr", cfg.addr())

	select {
	case err := <-errc:
		return err // server signalsiz toʻxtadi: masalan, port band
	case <-sigCtx.Done():
	}
	stop() // signal kuzatuvi oʻchdi: ikkinchi Ctrl+C dasturni darhol toʻxtatadi
	logger.Info("toʻxtash boshlandi")

	shCtx, shCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shCancel()
	if err := srv.Shutdown(shCtx); err != nil {
		// Muddat tugadi: qolgan ulanishlarni uzamiz. Ularning r.Context()'i bekor boʻladi, r.Context() bilan ketgan
		// SQL soʻrovlar qaytib, pool ulanishlarini qaytaradi — shunda defer pool.Close() osilib qolmaydi.
		srv.Close()
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := monitor.Shutdown(shCtx); err != nil {
		return err
	}
	logger.Info("toʻxtadi")
	return nil
}

func metricsMux(m *metrics.Metrics) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", m.Handler())
	return mux
}
