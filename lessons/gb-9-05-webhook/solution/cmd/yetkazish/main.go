// yetkazish — soxta yetkazish servisi (GB-9.04): bozor'dan event oladi (POST /events) va kuryer uchun yetkazish
// yozuvini yaratadi (deliveries). Bu boshqa jamoaning servisi oʻrnida: bozor uning bazasini koʻrmaydi, faqat event
// yuboradi. Laboratoriyada u oʻsha Postgres'da oʻz jadvallarini ishlatadi; ishda bazasi alohida boʻladi.
//
// Event bir necha marta kelishi mumkin (relay at-least-once, internal/outbox). -dedup (standart) bilan har event ID
// processed_events'ga yetkazish yozuvi bilan bitta transaction'da yoziladi: takror ID — tashlab yuboriladi.
// -dedup=false — takrorni tanimaydigan sodda qabul qiluvchi (videoda: takror ikki yetkazish yozuvi boʻladi).
//
//	set -a; . ./.env; set +a          (DATABASE_URL muhitdan, GB-8.01)
//	go run ./cmd/yetkazish            (127.0.0.1:8797; compose'dagi relay uchun: -addr 0.0.0.0:8797)
//	go run ./cmd/yetkazish -dedup=false
//
// GB-9.05: POST /events — webhook. Har soʻrov YETKAZISH_WEBHOOK_SECRET bilan tekshiriladi (internal/webhook):
// imzosiz, oʻzgartirilgan yoki eski soʻrov — 400, hech narsa yozilmaydi. Secret yoʻq boʻlsa servis ishga tushmaydi.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/webhook"
	"github.com/jackc/pgx/v5"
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
	fs := flag.NewFlagSet("yetkazish", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8797", "manzil (standart: faqat shu kompyuter; konteynerdagi relay uchun 0.0.0.0:8797)")
	dedup := fs.Bool("dedup", true, "takror event'ni ID boʻyicha tashlab yuborish (processed_events)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	secrets, err := webhook.ParseSecrets(os.Getenv("YETKAZISH_WEBHOOK_SECRET"))
	if err != nil {
		return fmt.Errorf("YETKAZISH_WEBHOOK_SECRET: %w", err)
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL qoʻyilmagan: .env.example'ga qarang")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := createTables(ctx, pool); err != nil {
		return err
	}
	c := &consumer{pool: pool, dedup: *dedup, out: os.Stdout, secrets: secrets}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", c.serveEvent)
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shCtx)
	}()
	fmt.Printf("yetkazish: %s tinglayapti · dedup=%v · secrets=%d\n", srv.Addr, *dedup, len(secrets))
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// createTables — yetkazish servisining oʻz jadvallari. deliveries: kuryer uchun yozuv, buyurtmaga bittadan boʻlishi
// kerak. processed_events: qayta ishlangan event ID'lari; PRIMARY KEY — bir ID ikkinchi marta yozilmaydi.
// Ataylab deliveries.order_id UNIQUE emas: koʻp event'ning tabiiy kaliti boʻlmaydi, takrorni event ID ushlaydi.
func createTables(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS deliveries (
			id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			order_id bigint NOT NULL,
			address  text   NOT NULL
		);
		CREATE TABLE IF NOT EXISTS processed_events (
			event_id     bigint      PRIMARY KEY,
			processed_at timestamptz NOT NULL DEFAULT now()
		)`)
	return err
}

// consumer — POST /events handler'i.
type consumer struct {
	pool  *pgxpool.Pool
	dedup bool
	out   io.Writer // har event uchun bitta qator

	secrets [][]byte // GB-9.05: bozor'ning imzosini tekshirish uchun (rotatsiyada ikkitasi)
}

// serveEvent bitta event'ni qabul qiladi. 200 — qabul qilindi (yoki takror, allaqachon qilingan). Xato — 4xx/5xx:
// relay uni qayta yuboradi.
func (c *consumer) serveEvent(w http.ResponseWriter, r *http.Request) {
	// GB-9.05: avval xom baytlar va imzo, JSON — keyin. Imzo aynan kelgan baytlar ustida.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "body oʻqilmadi", http.StatusBadRequest)
		return
	}
	if err := webhook.Verify(c.secrets, r.Header, body, time.Now()); err != nil {
		fmt.Fprintf(c.out, "rad: %v\n", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var e events.Event
	if err := json.Unmarshal(body, &e); err != nil {
		http.Error(w, "event JSON emas", http.StatusBadRequest)
		return
	}
	// webhook-id (imzolangan) body'dagi ID bilan bir xil boʻlsin: dedup body'dagi ID boʻyicha.
	if r.Header.Get(webhook.HeaderID) != "evt_"+strconv.FormatInt(e.ID, 10) {
		http.Error(w, "webhook-id body'dagi id bilan mos emas", http.StatusBadRequest)
		return
	}
	if c.dedup && e.ID == 0 { // ID'siz event'ni takrordan ajratib boʻlmaydi (faqat cmd/dualwrite'ning outbox'siz yoʻli yuboradi)
		http.Error(w, "event ID yoʻq: dedup uchun kerak", http.StatusUnprocessableEntity)
		return
	}
	dup, err := c.handle(r.Context(), e)
	if err != nil {
		fmt.Fprintf(c.out, "xato: %s · buyurtma %d: %v\n", e.Type, e.OrderID, err)
		http.Error(w, "qayta ishlanmadi", http.StatusInternalServerError)
		return
	}
	if dup {
		fmt.Fprintf(c.out, "takror: event %d · oʻtkazib yuborildi\n", e.ID)
	} else if e.ID == 0 {
		fmt.Fprintf(c.out, "qabul: %s · buyurtma %d\n", e.Type, e.OrderID)
	} else {
		fmt.Fprintf(c.out, "qabul: event %d · %s · buyurtma %d\n", e.ID, e.Type, e.OrderID)
	}
	w.WriteHeader(http.StatusOK)
}

// handle event'ni qayta ishlaydi. dedup boʻlsa: event ID processed_events'ga yetkazish yozuvi bilan BITTA
// transaction'da yoziladi. ON CONFLICT DO NOTHING: ID bor boʻlsa, hech narsa yozilmaydi va RowsAffected 0 — takror.
// Ikkalasi bitta transaction'da: «ID yozildi-yu, yetkazish yozilmadi» (yoki aksincha) holat boʻlmaydi.
func (c *consumer) handle(ctx context.Context, e events.Event) (dup bool, err error) {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if c.dedup {
		tag, err := tx.Exec(ctx,
			"INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING", e.ID)
		if err != nil {
			return false, err
		}
		if tag.RowsAffected() == 0 {
			return true, nil // bu event allaqachon qayta ishlangan
		}
	}
	if err := apply(ctx, tx, e); err != nil {
		return false, err
	}
	return false, tx.Commit(ctx)
}

// apply — event'ning oʻzi: order.created → yangi yetkazish yozuvi; order.note_changed → manzil yangilanadi.
// note_changed order.created'dan oldin kelsa, UPDATE hech qatorni topmaydi va yangi manzil yoʻqoladi: bu servis
// tartibni bozor'ning relay'iga ishonadi (GB-9.04 vazifasi: outbox.Claim). Ikki note_changed'ning tartibini bu yerda
// tekshirish uchun event'da buyurtma versiyasi kerak boʻlardi — bu darsda yoʻq.
func apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	switch e.Type {
	case events.OrderCreated:
		var p events.Created
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "INSERT INTO deliveries (order_id, address) VALUES ($1, $2)", e.OrderID, p.Note)
		return err
	case events.OrderNoteChanged:
		var p events.NoteChanged
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE deliveries SET address = $2 WHERE order_id = $1", e.OrderID, p.Note)
		return err
	}
	return nil // nomaʼlum tur: bu servisga kerak emas
}
