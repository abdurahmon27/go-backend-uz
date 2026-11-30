// worker — bozor'ning fon ishlarini bajaradi (GB-9.01). jobs jadvalidan job oladi (jobs.Claim), bajaradi va
// natijasini yozadi (jobs.Done yoki jobs.Fail). API (cmd/api) job'ni faqat yozadi; ishni shu alohida jarayon qiladi.
// Bir nechta worker parallel ishlashi mumkin (bitta yoki bir nechta serverda): FOR UPDATE SKIP LOCKED har job'ni
// bittasiga beradi. Worker oʻlsa, uning job'i lease tugagach boshqasiga oʻtadi.
//
//	set -a; . ./.env; set +a          (DATABASE_URL muhitdan, GB-8.01)
//	go build ./cmd/worker && ./worker -nom A
//	./worker -nom B -lease 10s        (lease: job shu vaqtda bajarilmasa, boshqa worker uni qayta oladi)
//	Ctrl+C / SIGTERM → boshlangan job oxirigacha bajariladi, keyin worker chiqadi (GB-8.03)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abdurahmon27/bozor/internal/jobs"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pollEvery — navbat boʻsh boʻlsa, keyingi Claim'gacha kutish.
const pollEvery = time.Second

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

// worker — bitta worker jarayoni: nomi, lease muddati va chek yuborish vaqti (email servisi simulyatsiyasi).
type worker struct {
	pool  *pgxpool.Pool
	name  string        // jobs.locked_by'ga yoziladi: qaysi worker oldi
	lease time.Duration // job shu muddatda Done/Fail boʻlmasa, boshqa worker uni qayta oladi
	work  time.Duration // bitta chek qancha vaqt oladi (simulyatsiya)
	log   *slog.Logger
}

func run(args []string) error {
	host, _ := os.Hostname()
	fs := flag.NewFlagSet("worker", flag.ContinueOnError)
	name := fs.String("nom", fmt.Sprintf("%s-%d", host, os.Getpid()), "worker nomi (log va jobs.locked_by)")
	lease := fs.Duration("lease", 30*time.Second, "job shu muddatda bajarilmasa, boshqa worker uni qayta oladi")
	work := fs.Duration("ish", 2*time.Second, "bitta chek qancha vaqt oladi (email servisi simulyatsiyasi)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL qoʻyilmagan: .env.example'ga qarang")
	}
	if *lease <= *work {
		// lease ishdan qisqa boʻlsa, sog' worker ishlayotgan job'ni ham boshqasi olib ketadi: chek ikki marta.
		return fmt.Errorf("lease (%v) ish vaqtidan (%v) uzun boʻlishi kerak", *lease, *work)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("worker", *name)

	// SIGINT/SIGTERM → ctx bekor: yangi job olinmaydi, boshlangani tugaydi (GB-8.03).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Birinchi signaldan keyin kuzatuv oʻchadi (GB-8.03): uzun job paytida ikkinchi Ctrl+C worker'ni darhol toʻxtatadi.
	context.AfterFunc(ctx, stop)
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}
	w := &worker{pool: pool, name: *name, lease: *lease, work: *work, log: logger}
	logger.Info("worker ishga tushdi", "lease", w.lease.String())
	w.loop(ctx)
	logger.Info("worker toʻxtadi")
	return nil
}

// loop — job olish, bajarish, natijani yozish; ctx bekor boʻlguncha.
func (w *worker) loop(ctx context.Context) {
	for ctx.Err() == nil {
		j, err := jobs.Claim(ctx, w.pool, w.name, w.lease)
		if err != nil {
			w.idle(ctx, err) // ErrEmpty: tayyor job yoʻq; boshqa xato — log'ga
			continue
		}
		w.process(j)
	}
}

// idle — Claim job bermadi: navbat boʻsh (ErrEmpty) yoki baza xatosi (log'ga yoziladi, worker yiqilmaydi:
// Postgres qayta ishga tushsa, worker davom etadi). Keyin pollEvery kutadi yoki ctx bekor boʻlguncha.
func (w *worker) idle(ctx context.Context, err error) {
	if !errors.Is(err, jobs.ErrEmpty) && ctx.Err() == nil {
		w.log.Error("job olinmadi", "err", err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(pollEvery):
	}
}

// process — bitta job: bajaradi va natijani yozadi. Natija signal kelgan boʻlsa ham yozilsin: context loop'niki
// emas, oʻzining 5 soniyalik muddati bilan.
func (w *worker) process(j jobs.Job) {
	w.log.Info("job olindi", "job", j.ID, "kind", j.Kind, "attempts", j.Attempts)
	err := w.handle(j)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err != nil {
		w.log.Error("job xato", "job", j.ID, "err", err)
		err = jobs.Fail(ctx, w.pool, j)
	} else {
		err = jobs.Done(ctx, w.pool, j)
	}
	if err != nil {
		// ErrLeaseLost: job allaqachon boshqa worker'da. Boshqa xato (baza): job «ishlanmoqda»da qoladi va lease
		// tugagach qaytadi — at-least-once.
		w.log.Error("job natijasi yozilmadi", "job", j.ID, "err", err)
	}
}

// handle — job turiga qarab ishni bajaradi. Ish ichidagi panic worker'ni yiqitmaydi: xatoga aylanadi va job Fail
// boʻladi (GB-8.03'dagi sendReceipt kabi). Yiqilsa, job lease orqali qaytaverardi, MaxAttempts'gacha.
func (w *worker) handle(j jobs.Job) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("panic: %v", v)
		}
	}()
	switch j.Kind {
	case "chek":
		var r jobs.Receipt
		if err := json.Unmarshal(j.Payload, &r); err != nil {
			return fmt.Errorf("chek payload: %w", err)
		}
		return w.sendReceipt(j, r)
	}
	return fmt.Errorf("nomaʼlum job turi %q", j.Kind)
}

// sendReceipt — chekni yuborish (simulyatsiya, GB-8.03'dagi kabi): kutadi va log'ga yozadi.
func (w *worker) sendReceipt(j jobs.Job, r jobs.Receipt) error {
	time.Sleep(w.work)
	w.log.Info("chek yuborildi", "job", j.ID, "order_id", r.OrderID, "attempts", j.Attempts)
	return nil
}
