// Package jobs — bozor'ning fon ishlari navbati Postgres'da (GB-9.01).
//
// Javobdan keyin bajarilishi kerak boʻlgan ish (masalan, buyurtma cheki) goroutine'da emas, jobs jadvalida
// yoziladi: buyurtma bilan bitta transaction'da (Enqueue). Jarayon oʻlsa ham qator qoladi. Uni alohida jarayon —
// worker (cmd/worker) — oladi (Claim), bajaradi va natijasini yozadi (Done yoki Fail).
//
// At-least-once modeli: worker ishni qilib, Done'ga ulgurmay oʻlsa, job qayta bajarilishi mumkin.
// MaxAttempts muvaffaqiyatni kafolatlamaydi: job «xato»da qolishi mumkin. Shuning uchun ish idempotent boʻlsin
// (GB-9.03); boshqa tizimga xabar yuborish — transactional outbox (GB-9.04). Qachon qayta urinish — GB-9.02 (Fail).
package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Job — jobs jadvalidagi bitta ish, worker olgan paytdagi holatda.
type Job struct {
	ID       int64
	Kind     string // ish turi: "chek"
	Payload  []byte // jsonb ustuni, xom JSON: ish uchun maʼlumot
	Attempts int    // nechanchi olish (shu olish ham kiradi): birinchi olishda 1
}

// Receipt — «chek» job'ining payload'i.
type Receipt struct {
	OrderID int64 `json:"order_id"`
}

// Payment — «tolov» job'ining payload'i (GB-9.05): toʻlov provayderi webhook'i «buyurtma toʻlandi» dedi.
// API uni faqat tekshirib, shu job'ga yozadi (tez 2xx); buyurtmani worker belgilaydi (store.MarkPaid).
type Payment struct {
	OrderID   int64  `json:"order_id"`
	Amount    int64  `json:"amount"`     // tiyin, provayder aytgani
	WebhookID string `json:"webhook_id"` // qaysi xabardan (log uchun)
}

// ErrEmpty — hozir tayyor job yoʻq (hammasi bajarilgan, vaqti kelmagan yoki boshqa worker'larda).
var ErrEmpty = errors.New("tayyor job yoʻq")

// ErrGaveUp — job MaxAttempts martadan koʻp olindi va hech qachon Done/Fail boʻlmadi (masalan, har safar worker'ni
// yiqitadi: panic, xotira tugashi). Claim uni «xato» holatiga oʻtkazadi: lease orqali cheksiz aylanmasin.
var ErrGaveUp = errors.New("job MaxAttempts'dan oshdi: «xato» holatiga oʻtkazildi")

// ErrLeaseLost — lease tugagan va job boshqa worker'ga oʻtgan (yoki allaqachon belgilangan):
// bu worker'ning natijasi yozilmaydi.
var ErrLeaseLost = errors.New("job endi bu worker'niki emas: lease tugagan")

// MaxAttempts — job koʻpi bilan shuncha marta bajariladi: Fail'dan keyin yoki lease'dan qaytgan job
// (Claim) shundan oshsa, «xato» holatida qoladi (qoʻlda koʻriladi).
const MaxAttempts = 5

// Job darajasidagi backoff oynasi (GB-9.02): birinchi xatodan keyin [0, 10 s), keyin 20 s, 40 s …, 10 daqiqadan
// oshmaydi. Bir lahzada yiqilgan job'lar full jitter tufayli har xil vaqtda qaytadi.
const (
	RetryBase = 10 * time.Second
	RetryMax  = 10 * time.Minute
)

// Enqueue tx ichida yangi job yozadi: status «kutmoqda», run_at — hozir (jadvaldagi DEFAULT'lar).
// tx oladi, pool emas: job uni yaratgan yozuv (buyurtma) bilan birga COMMIT boʻladi yoki birga bekor boʻladi.
// payload JSON'ga aylantiriladi (pgx jsonb ustuni uchun json.Marshal qiladi).
func Enqueue(ctx context.Context, tx pgx.Tx, kind string, payload any) error {
	_, err := tx.Exec(ctx, "INSERT INTO jobs (kind, payload) VALUES ($1, $2)", kind, payload)
	return err
}

// Claim bitta tayyor job'ni oladi va uni worker nomiga lease bilan belgilaydi.
//
// Tayyor: «kutmoqda» va vaqti kelgan, yoki «ishlanmoqda», lekin lease tugagan (uni olgan worker oʻlgan yoki
// osilib qolgan). FOR UPDATE SKIP LOCKED qatorni shu transaction'ga qulflaydi; boshqasi uni kutmay, oʻtkazadi:
// bir xil job'ni shu paytda olmaydi. COMMIT qulfni yechadi; qayta olayotgan worker oʻz lease qiymatini tekshiradi.
// Muhlat oʻtsa, job hali bajarilayotgan boʻlsa ham qayta olinishi mumkin.
func Claim(ctx context.Context, pool *pgxpool.Pool, worker string, lease time.Duration) (Job, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Job{}, err
	}
	defer tx.Rollback(ctx)

	var j Job
	err = tx.QueryRow(ctx, `
		SELECT id, kind, payload FROM jobs
		WHERE (status = 'kutmoqda' AND run_at <= now())
		   OR (status = 'ishlanmoqda' AND locked_at < now() - $1::interval)
		ORDER BY id LIMIT 1
		FOR UPDATE SKIP LOCKED`, lease).Scan(&j.ID, &j.Kind, &j.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return Job{}, ErrEmpty
	}
	if err != nil {
		return Job{}, err
	}
	err = tx.QueryRow(ctx, `
		UPDATE jobs
		SET status = 'ishlanmoqda', locked_at = now(), locked_by = $2, attempts = attempts + 1
		WHERE id = $1
		RETURNING attempts`, j.ID, worker).Scan(&j.Attempts)
	if err != nil {
		return Job{}, err
	}
	if j.Attempts > MaxAttempts {
		// Lease'dan qayta-qayta qaytgan job: oldingi olishlar Done ham, Fail ham qilmagan (worker oʻlgan).
		if _, err := tx.Exec(ctx, "UPDATE jobs SET status = 'xato', locked_at = NULL WHERE id = $1", j.ID); err != nil {
			return Job{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return Job{}, err
		}
		return Job{}, fmt.Errorf("job %d: %w", j.ID, ErrGaveUp)
	}
	return j, tx.Commit(ctx)
}

// Done job'ni «bajarildi» deb belgilaydi — faqat job hali shu olishniki boʻlsa: status «ishlanmoqda» va attempts
// oʻsha (har Claim attempts'ni oshiradi, demak (id, attempts) — bitta olishning belgisi). Lease tugab, job boshqa
// worker'ga oʻtgan yoki allaqachon belgilangan boʻlsa — ErrLeaseLost: eski egasi yangi egasining ishini yozmaydi.
func Done(ctx context.Context, pool *pgxpool.Pool, j Job) error {
	tag, err := pool.Exec(ctx, `
		UPDATE jobs SET status = 'bajarildi'
		WHERE id = $1 AND status = 'ishlanmoqda' AND attempts = $2`, j.ID, j.Attempts)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}

// Fail — ish xato bilan tugadi; cause — xato sababi (GB-9.02).
//   - doimiy xato (retry.Retryable = false: 422, notoʻgʻri payload …) yoki oxirgi urinish (MaxAttempts) → «xato»:
//     qayta urinish xuddi shu javobni oladi yoki urinishlar tugadi;
//   - vaqtinchalik xato → «kutmoqda», run_at = hozir + retry.Backoff(j.Attempts−1, RetryBase, RetryMax), server
//     Retry-After yuborgan boʻlsa — undan kam emas.
//
// Faqat job hali shu olishniki boʻlsa (status «ishlanmoqda», attempts oʻsha): aks holda ErrLeaseLost.
func Fail(ctx context.Context, pool *pgxpool.Pool, j Job, cause error) error {
	status := "kutmoqda"
	delay := max(retry.Backoff(max(j.Attempts-1, 0), RetryBase, RetryMax), retry.RetryAfter(cause))
	if !retry.Retryable(cause) || j.Attempts >= MaxAttempts {
		status, delay = "xato", 0
	}
	tag, err := pool.Exec(ctx, `
		UPDATE jobs
		SET status = $3, run_at = now() + $4::interval, locked_at = NULL
		WHERE id = $1 AND status = 'ishlanmoqda' AND attempts = $2`,
		j.ID, j.Attempts, status, delay)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}
