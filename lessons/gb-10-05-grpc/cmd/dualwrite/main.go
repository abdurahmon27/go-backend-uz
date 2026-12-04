// dualwrite — «dual write» muammosining namoyishi (GB-9.04). Bitta buyurtma (Jasur, 1 ta olma) va uning
// order.created event'i yetkazish servisiga (cmd/yetkazish). -yol qaysi yoʻlni tanlaydi:
//
//	commit-publish  sodda yoʻl: avval COMMIT, keyin POST. Orasida oʻlsa — buyurtma bor, event yoʻq.
//	publish-commit  teskarisi: avval POST, keyin COMMIT. Orasida oʻlsa — event bor, buyurtma yoʻq.
//	outbox          store.PlaceOrder: event outbox jadvaliga, buyurtma bilan bitta transaction'da (relay yuboradi).
//
// -oldir: ikki yozuv orasida jarayon oʻziga SIGKILL yuboradi (kill -9 bilan bir xil: defer'lar ham ishlamaydi).
// Sinov uchun; ishda bu oraliqda deploy, OOM yoki server oʻchishi uchraydi.
//
//	set -a; . ./.env; set +a
//	go run ./cmd/dualwrite -yol commit-publish -oldir
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/abdurahmon27/bozor/internal/webhook"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	jasur = 2 // seed.sql: jasur@bozor.test
	note  = "Chilonzor 9-kvartal, 12-uy"
)

var items = []store.OrderItem{{ProductID: 1, Quantity: 1}} // 1 ta olma

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

// demo — bitta yugurish: baza, yetkazish servisi va -oldir.
type demo struct {
	pool *pgxpool.Pool
	pub  *events.Publisher
	kill bool
}

// crash — -oldir boʻlsa, jarayon shu yerda oʻladi: os.Process.Kill Linux va macOS'da SIGKILL yuboradi, uni ushlab
// boʻlmaydi (GB-9.01); defer'lar ham ishlamaydi.
func (d *demo) crash() {
	if d.kill {
		killSelf()
	}
}

// killSelf — jarayon oʻziga SIGKILL yuboradi (Windows'da TerminateProcess) va signal yetib kelguncha kutadi.
func killSelf() {
	if p, err := os.FindProcess(os.Getpid()); err == nil {
		_ = p.Kill()
	}
	select {}
}

func run(args []string) error {
	fs := flag.NewFlagSet("dualwrite", flag.ContinueOnError)
	yol := fs.String("yol", "commit-publish", "commit-publish | publish-commit | outbox")
	kill := fs.Bool("oldir", false, "ikki yozuv orasida jarayonni SIGKILL bilan oʻldirish")
	url := fs.String("url", "http://127.0.0.1:8807/events", "yetkazish servisi")
	if err := fs.Parse(args); err != nil {
		return err
	}
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		return errors.New("DATABASE_URL qoʻyilmagan: .env.example'ga qarang")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, db)
	if err != nil {
		return err
	}
	defer pool.Close()
	secrets, err := webhook.ParseSecrets(os.Getenv("YETKAZISH_WEBHOOK_SECRET")) // GB-9.05: yetkazish imzosiz event'ni rad etadi
	if err != nil {
		return fmt.Errorf("YETKAZISH_WEBHOOK_SECRET: %w", err)
	}
	d := &demo{pool: pool, pub: &events.Publisher{URL: *url, HTTP: &http.Client{Timeout: 2 * time.Second}, Secrets: secrets}, kill: *kill}
	switch *yol {
	case "commit-publish":
		return d.commitThenPublish(ctx)
	case "publish-commit":
		return d.publishThenCommit(ctx)
	case "outbox":
		return d.withOutbox(ctx)
	}
	return fmt.Errorf("-yol %q: commit-publish, publish-commit yoki outbox", *yol)
}

// commitThenPublish — sodda yoʻl: 1) buyurtma COMMIT, 2) event POST. Ikkita alohida yozuv, umumiy transaction yoʻq.
func (d *demo) commitThenPublish(ctx context.Context) error {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	o, err := store.WriteOrder(ctx, tx, jasur, note, items)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil { // 1-yozuv: Postgres
		return err
	}
	fmt.Printf("buyurtma %d: COMMIT\n", o.ID)
	d.crash()                                              // -oldir: shu yerda
	if err := d.pub.Publish(ctx, created(o)); err != nil { // 2-yozuv: yetkazish
		return err
	}
	fmt.Println("event yuborildi")
	return nil
}

// publishThenCommit — teskari tartib: 1) event POST, 2) buyurtma COMMIT.
func (d *demo) publishThenCommit(ctx context.Context) error {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	o, err := store.WriteOrder(ctx, tx, jasur, note, items)
	if err != nil {
		return err
	}
	if err := d.pub.Publish(ctx, created(o)); err != nil { // 1-yozuv: yetkazish servisi
		return err
	}
	fmt.Printf("buyurtma %d: event yuborildi\n", o.ID)
	d.crash()                              // -oldir: shu yerda, COMMIT'dan oldin
	if err := tx.Commit(ctx); err != nil { // 2-yozuv: Postgres
		return err
	}
	fmt.Println("COMMIT")
	return nil
}

// withOutbox — store.PlaceOrder: buyurtma va event bitta COMMIT'da. Yetkazish servisiga bu yerda hech narsa ketmaydi.
func (d *demo) withOutbox(ctx context.Context) error {
	o, err := store.New(d.pool).PlaceOrder(ctx, jasur, nil, note, items)
	if err != nil {
		return err
	}
	fmt.Printf("buyurtma %d: COMMIT (event outbox'da)\n", o.ID)
	d.crash() // -oldir: COMMIT'dan keyin — event baribir bazada
	return nil
}

// created — outbox'siz yoʻldagi event: ID'si yoʻq (0), chunki uni beradigan outbox qatori yoʻq.
func created(o store.Order) events.Event {
	payload, _ := json.Marshal(events.Created{UserID: o.UserID, Total: o.Total, Note: o.Note})
	return events.Event{Type: events.OrderCreated, OrderID: o.ID, Payload: payload}
}
