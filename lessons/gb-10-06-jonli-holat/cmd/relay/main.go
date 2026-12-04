// relay — outbox'dagi event'larni yetkazish servisiga yuboradi (GB-9.04). API (cmd/api) event'ni faqat outbox
// jadvaliga yozadi (buyurtma bilan bitta transaction'da); tashqariga yuborish — shu alohida jarayonning ishi.
//
// Tsikl (outbox.Relay.Once): transaction → yuborilmagan event'larni FOR UPDATE SKIP LOCKED bilan olish → har birini
// POST qilish → sent_at → COMMIT. POST va COMMIT orasida relay oʻlsa, event yana yuboriladi (at-least-once):
// qabul qiluvchi takrorni event ID boʻyicha tashlab yuboradi. Bir nechta relay parallel ishlashi mumkin.
//
// Kechikish: navbat boʻsh boʻlsa relay -har (1 s) kutadi. -listen (standart) bilan LISTEN outbox: outbox.Add'dagi
// NOTIFY COMMIT'dan keyin relay'ni uygʻotadi. NOTIFY — faqat ishora: relay oʻchiq paytdagi xabar saqlanmaydi,
// shuning uchun davriy tekshiruv qoladi (PostgreSQL docs: NOTIFY).
//
//	set -a; . ./.env; set +a
//	go run ./cmd/relay                 (yetkazish: http://127.0.0.1:8807/events)
//	go run ./cmd/relay -oldir          (sinov: birinchi POST'dan keyin, COMMIT'dan oldin SIGKILL)
//
// GB-9.05: event — chiquvchi webhook. Har soʻrov YETKAZISH_WEBHOOK_SECRET bilan imzolanadi (events.Publisher,
// internal/webhook). Rotatsiyada u ikki secret: yangisi va eskisi, boʻshliq bilan — soʻrovda ikki imzo.
// Yuborish xato bersa, relay keyingi urinishgacha kutadi: exponential backoff + full jitter (GB-9.02, retry.Backoff),
// qabul qiluvchi Retry-After yuborsa — undan kam emas. Har muvaffaqiyatdan keyin kutish yana kichikdan boshlanadi.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/outbox"
	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/tracing"
	"github.com/abdurahmon27/bozor/internal/webhook"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("relay", flag.ContinueOnError)
	url := fs.String("url", "http://127.0.0.1:8807/events", "yetkazish servisi (POST)")
	every := fs.Duration("har", time.Second, "navbat boʻsh boʻlsa, keyingi tekshiruvgacha kutish")
	listen := fs.Bool("listen", true, "LISTEN outbox: yangi event'da darhol uygʻonish")
	batch := fs.Int("batch", 10, "bitta transaction'da koʻpi bilan shuncha event")
	keep := fs.Duration("saqlash", 7*24*time.Hour, "yuborilgan event outbox'da shuncha turadi, keyin oʻchiriladi")
	kill := fs.Bool("oldir", false, "sinov: birinchi POST'dan keyin, COMMIT'dan oldin SIGKILL")
	base := fs.Duration("backoff", 500*time.Millisecond, "xatodan keyingi kutish oynasining boshi (GB-9.02)")
	most := fs.Duration("backoff-max", time.Minute, "kutish oynasi bundan oshmaydi")
	if err := fs.Parse(args); err != nil {
		return err
	}
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		return errors.New("DATABASE_URL qoʻyilmagan: .env.example'ga qarang")
	}
	// GB-9.05: endpoint'ning secret'i — faqat muhitdan (GB-8.01: buyruq qatori hammaga koʻrinadi).
	secrets, err := webhook.ParseSecrets(os.Getenv("YETKAZISH_WEBHOOK_SECRET"))
	if err != nil {
		return fmt.Errorf("YETKAZISH_WEBHOOK_SECRET: %w", err)
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ratio, err := tracing.Ratio(os.Getenv("BOZOR_TRACE_RATIO"))
	if err != nil {
		return err
	}
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://127.0.0.1:14383"
	}
	tp, err := tracing.New(ctx, "bozor-relay", endpoint, ratio)
	if err != nil {
		return err
	}
	defer func() {
		if err := tracing.Stop(tp); err != nil {
			slog.Error("trace shutdown", "err", err)
		}
	}()
	poolCfg, err := pgxpool.ParseConfig(db)
	if err != nil {
		return err
	}
	poolCfg.ConnConfig.Tracer = tracing.QueryHook{}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}
	r := &outbox.Relay{
		Pool:  pool,
		Pub:   &events.Publisher{URL: *url, HTTP: &http.Client{Timeout: 2 * time.Second}, Secrets: secrets},
		Batch: *batch,
		Sent: func(c outbox.Claimed) {
			log.Info("event yuborildi", "event", c.ID, "type", c.Type, "order_id", c.OrderID,
				"kechikish", time.Since(c.CreatedAt).Round(time.Millisecond).String())
		},
	}
	if *kill {
		r.AfterPublish = func(events.Event) { // sinov: POST'dan keyin, sent_at va COMMIT'dan oldin SIGKILL
			if p, err := os.FindProcess(os.Getpid()); err == nil {
				_ = p.Kill()
			}
			select {}
		}
	}
	w := &waiter{pool: pool, every: *every, listen: *listen, log: log}
	defer w.close()
	log.Info("relay ishga tushdi", "url", *url, "listen", *listen, "secrets", len(secrets))

	var lastCleanup time.Time
	fails := 0 // ketma-ket xatolar: kutish oynasi shunga qarab oʻsadi
	for ctx.Err() == nil {
		// Once signal kelsa ham oxirigacha ishlaydi (GB-8.03): boshlangan batch POST qilingan boʻlsa, sent_at yozilsin.
		// HTTP kutishi har POST uchun 2 s; bu butun batch yoki server ishining vaqt chegarasi emas.
		n, err := r.Once(context.WithoutCancel(ctx))
		if err != nil && ctx.Err() == nil {
			// Event outbox'da qoladi. Darhol qayta urinmaymiz: qabul qiluvchi yiqilgan boʻlsa, uni bosib qolamiz.
			fails++
			d := max(retry.Backoff(fails-1, *base, *most), retry.RetryAfter(err))
			log.Error("event yuborilmadi", "err", err, "urinish", fails, "kutish", d.Round(time.Millisecond).String())
			select {
			case <-ctx.Done():
			case <-time.After(d):
			}
			continue
		}
		if err == nil {
			fails = 0
		}
		if time.Since(lastCleanup) > time.Hour {
			if del, err := outbox.Cleanup(ctx, pool, *keep); err != nil {
				log.Error("tozalash", "err", err)
			} else if del > 0 {
				log.Info("tozalandi", "rows", del)
			}
			lastCleanup = time.Now()
		}
		if n == *batch && err == nil {
			continue // navbatda yana bor boʻlishi mumkin
		}
		w.wait(ctx)
	}
	log.Info("relay toʻxtadi")
	return nil
}

// waiter — navbat boʻsh boʻlganda kutish: NOTIFY kelguncha yoki -har tugaguncha (qaysi biri oldin).
type waiter struct {
	pool   *pgxpool.Pool
	every  time.Duration
	listen bool
	log    *slog.Logger
	conn   *pgxpool.Conn // LISTEN qilingan ulanish; nil — hali yoʻq yoki uzilgan
}

func (w *waiter) wait(ctx context.Context) {
	if w.listen && w.conn == nil {
		conn, err := w.pool.Acquire(ctx)
		if err == nil {
			if _, err = conn.Exec(ctx, "LISTEN "+outbox.Channel); err != nil {
				conn.Release()
			} else {
				w.conn = conn
			}
		}
		if err != nil && ctx.Err() == nil {
			w.log.Error("LISTEN", "err", err) // davriy tekshiruv baribir ishlaydi
		}
	}
	if w.conn == nil {
		select {
		case <-ctx.Done():
		case <-time.After(w.every):
		}
		return
	}
	waitCtx, cancel := context.WithTimeout(ctx, w.every)
	defer cancel()
	_, err := w.conn.Conn().WaitForNotification(waitCtx)
	if err != nil && waitCtx.Err() == nil {
		// Ulanish uzildi (masalan, Postgres qayta ishga tushdi): keyingi safar yangisi olinadi.
		w.close()
	}
}

func (w *waiter) close() {
	if w.conn != nil {
		w.conn.Conn().Close(context.Background()) // LISTEN'li ulanish pool'ga qaytmasin
		w.conn.Release()
		w.conn = nil
	}
}
