// worker — bozor'ning fon ishlarini bajaradi (GB-9.01). jobs jadvalidan job oladi (jobs.Claim), bajaradi va
// natijasini yozadi (jobs.Done yoki jobs.Fail). GB-9.02: chek SMS provayderiga HTTP bilan ketadi (-sms), vaqtinchalik
// xatoda retry.Policy bilan bir necha marta qayta urinadi; baribir boʻlmasa, job xato sababi bilan Fail boʻladi. API (cmd/api) job'ni faqat yozadi; ishni shu alohida jarayon qiladi.
// Bir nechta worker parallel ishlashi mumkin (bitta yoki bir nechta serverda): FOR UPDATE SKIP LOCKED har job'ni
// bittasiga beradi. Worker oʻlsa, uning job'i lease tugagach boshqasiga oʻtadi.
//
//	set -a; . ./.env; set +a          (DATABASE_URL muhitdan, GB-8.01)
//	go build ./cmd/worker && ./worker -nom A
//	./worker -nom B -lease 10s        (lease: job shu vaqtda bajarilmasa, boshqa worker uni qayta oladi)
//	go run ./cmd/sms &  ./worker -nom A -sms http://127.0.0.1:8793   (GB-9.02: soxta SMS provayderi orqali)
//	Ctrl+C / SIGTERM → boshlangan job oxirigacha bajariladi, keyin worker chiqadi (GB-8.03)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abdurahmon27/bozor/internal/idem"
	"github.com/abdurahmon27/bozor/internal/jobs"
	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/sms"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pollEvery — navbat boʻsh boʻlsa, keyingi Claim'gacha kutish.
const pollEvery = time.Second

// cleanupEvery — muddati oʻtgan idempotency kalitlarini oʻchirish oraligʻi (GB-9.03, idem.Cleanup).
const cleanupEvery = time.Minute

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
	work  time.Duration // bitta chek qancha vaqt oladi (simulyatsiya, sms nil boʻlsa)
	log   *slog.Logger

	sms    *sms.Client  // GB-9.02: nil — simulyatsiya (GB-9.01), aks holda chek SMS provayderiga ketadi
	policy retry.Policy // bitta job ichidagi qisqa qayta urinishlar; budget butun worker'ga umumiy
}

func run(args []string) error {
	host, _ := os.Hostname()
	fs := flag.NewFlagSet("worker", flag.ContinueOnError)
	name := fs.String("nom", fmt.Sprintf("%s-%d", host, os.Getpid()), "worker nomi (log va jobs.locked_by)")
	lease := fs.Duration("lease", 30*time.Second, "job shu muddatda bajarilmasa, boshqa worker uni qayta oladi")
	work := fs.Duration("ish", 2*time.Second, "bitta chek qancha vaqt oladi (email servisi simulyatsiyasi)")
	smsURL := fs.String("sms", "", "SMS provayderi manzili (boʻsh — simulyatsiya), masalan http://127.0.0.1:8793")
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
	w := &worker{pool: pool, name: *name, lease: *lease, work: *work, log: logger, policy: smsPolicy()}
	if *smsURL != "" {
		w.sms = &sms.Client{URL: *smsURL, HTTP: &http.Client{Timeout: 2 * time.Second}}
	}
	logger.Info("worker ishga tushdi", "lease", w.lease.String())
	w.loop(ctx)
	logger.Info("worker toʻxtadi")
	return nil
}

// loop — job olish, bajarish, natijani yozish; ctx bekor boʻlguncha. GB-9.03: daqiqada bir marta muddati oʻtgan
// idempotency kalitlarini ham tozalaydi (bir nechta worker boʻlsa, har biri: DELETE takrorlansa zarari yoʻq).
func (w *worker) loop(ctx context.Context) {
	var cleaned time.Time
	for ctx.Err() == nil {
		if time.Since(cleaned) >= cleanupEvery {
			w.cleanup(ctx)
			cleaned = time.Now()
		}
		j, err := jobs.Claim(ctx, w.pool, w.name, w.lease)
		if err != nil {
			w.idle(ctx, err) // ErrEmpty: tayyor job yoʻq; boshqa xato — log'ga
			continue
		}
		w.process(j)
	}
}

// cleanup — muddati oʻtgan Idempotency-Key qatorlari (idem.TTL — 24 soat, «jarayonda» qolganlar idem.Lease) va
// GB-9.05: eski webhook ID'lari (webhookKeep).
func (w *worker) cleanup(ctx context.Context) {
	n, err := idem.Cleanup(ctx, w.pool)
	if err != nil {
		if ctx.Err() == nil {
			w.log.Error("kalitlar tozalanmadi", "err", err)
		}
		return
	}
	if n > 0 {
		w.log.Info("eski kalitlar oʻchirildi", "soni", n)
	}
	// GB-9.05: webhook ID'lari — provayder qayta yuborishi mumkin boʻlgan muddatdan uzoqroq saqlanadi.
	n, err = store.New(w.pool).CleanupWebhooks(ctx, webhookKeep)
	if err != nil {
		if ctx.Err() == nil {
			w.log.Error("webhook ID'lari tozalanmadi", "err", err)
		}
		return
	}
	if n > 0 {
		w.log.Info("eski webhook ID'lari oʻchirildi", "soni", n)
	}
}

// webhookKeep — processed_webhooks qatori shuncha saqlanadi (GB-9.05). Provayder bitta xabarni bir necha kun
// qayta yuborishi mumkin (Stripe: 3 kungacha): ID undan uzoq eslab qolinsin.
const webhookKeep = 7 * 24 * time.Hour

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

// smsPolicy — chek SMS'i uchun qayta urinish: 3 urinish, kutish oynasi 200 ms dan 2 s gacha, retry budget
// (10 token, har muvaffaqiyat 0.1): provayder yiqilsa, worker uni retry'lar bilan bosmaydi — job navbatga qaytadi.
func smsPolicy() retry.Policy {
	return retry.Policy{MaxAttempts: 3, Base: 200 * time.Millisecond, Max: 2 * time.Second, Budget: retry.NewBudget(10, 0.1)}
}

// process — bitta job: bajaradi va natijani yozadi. Natija signal kelgan boʻlsa ham yozilsin: context loop'niki
// emas, oʻzining 5 soniyalik muddati bilan.
func (w *worker) process(j jobs.Job) {
	w.log.Info("job olindi", "job", j.ID, "kind", j.Kind, "attempts", j.Attempts)
	// Ish qayta urinishlari bilan birga lease'ning yarmida tugasin: aks holda job boshqa worker'ga oʻtadi (GB-9.01).
	ctx, cancel := context.WithTimeout(context.Background(), w.lease/2)
	err := w.handle(ctx, j) // chek: w.policy.Do(ctx, … w.sms.Send …)
	cancel()
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err != nil {
		w.log.Error("job xato", "job", j.ID, "err", err, "qayta", retry.Retryable(err))
		// GB-9.02: sabab ham: doimiy xato qayta urinilmaydi
		err = jobs.Fail(ctx, w.pool, j, err)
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
func (w *worker) handle(ctx context.Context, j jobs.Job) (err error) {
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
		return w.sendReceipt(ctx, j, r)
	case "tolov": // GB-9.05: webhook'dan kelgan toʻlov (cmd/api/webhooks.go)
		var p jobs.Payment
		if err := json.Unmarshal(j.Payload, &p); err != nil {
			return fmt.Errorf("tolov payload: %w", err)
		}
		// Summa mos emas, buyurtma yoʻq yoki holati boshqa — doimiy xato: job «xato»da qoladi (qoʻlda koʻriladi).
		// Qolgani (baza, muddat) — vaqtinchalik: job backoff bilan qaytadi. Aks holda toʻlov jim yoʻqolardi:
		// webhook ID allaqachon yozilgan, provayderning qayta urinishi takror deb tashlanadi.
		err := store.New(w.pool).MarkPaid(ctx, p.OrderID, p.Amount)
		if err != nil && !errors.Is(err, store.ErrAmountMismatch) && !errors.Is(err, store.ErrOrderNotFound) &&
			!errors.Is(err, store.ErrNotPayable) {
			return &retry.TransientError{Err: err}
		}
		if err != nil {
			return err
		}
		w.log.Info("toʻlov qabul qilindi", "job", j.ID, "order_id", p.OrderID, "webhook_id", p.WebhookID)
		return nil
	}
	return fmt.Errorf("nomaʼlum job turi %q", j.Kind)
}

// sendReceipt — chekni yuborish. sms nil boʻlsa simulyatsiya (GB-8.03'dagi kabi): kutadi va log'ga yozadi.
// Aks holda SMS provayderiga (GB-9.02): vaqtinchalik xatoda policy bilan qayta urinadi, ctx muddatigacha.
func (w *worker) sendReceipt(ctx context.Context, j jobs.Job, r jobs.Receipt) error {
	if w.sms == nil {
		time.Sleep(w.work)
	} else {
		msg := sms.Message{OrderID: r.OrderID, Text: fmt.Sprintf("bozor: buyurtma %d qabul qilindi", r.OrderID)}
		err := w.policy.Do(ctx, func(ctx context.Context) error { return w.sms.Send(ctx, msg) })
		if err != nil {
			return fmt.Errorf("chek SMS: %w", err)
		}
	}
	w.log.Info("chek yuborildi", "job", j.ID, "order_id", r.OrderID, "attempts", j.Attempts)
	return nil
}
