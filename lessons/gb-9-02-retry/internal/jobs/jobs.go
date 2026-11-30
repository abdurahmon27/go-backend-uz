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

// retryDelay — xato bergan job qancha vaqtdan keyin yana olinadi (GB-9.01). Hammasi bir xil: bir lahzada yiqilgan
// job'lar bir lahzada qaytadi. GB-9.02 vazifasi (TASK.md): uning oʻrniga retry.Backoff(…, RetryBase, RetryMax).
const retryDelay = time.Minute

// GB-9.02: job darajasidagi backoff oynasi: birinchi xatodan keyin [0, 10 s), keyin 20 s, 40 s …, 10 daqiqadan oshmaydi.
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

// Fail — ish xato bilan tugadi; cause — xato sababi (GB-9.02). Hozir sabab hisobga olinmaydi: job retryDelay'dan
// keyin yana olinadi, MaxAttempts'dan keyin «xato» boʻlib qoladi.
// GB-9.02 vazifasi (TASK.md): doimiy xato (retry.Retryable = false) → darhol «xato»; vaqtinchalik → run_at =
// hozir + retry.Backoff(…), Retry-After'dan kam emas.
// Faqat job hali shu olishniki boʻlsa (status «ishlanmoqda», attempts oʻsha): aks holda ErrLeaseLost.
func Fail(ctx context.Context, pool *pgxpool.Pool, j Job, cause error) error {
	tag, err := pool.Exec(ctx, `
		UPDATE jobs
		SET status = CASE WHEN attempts >= $3 THEN 'xato' ELSE 'kutmoqda' END,
		    run_at = now() + $4::interval, locked_at = NULL
		WHERE id = $1 AND status = 'ishlanmoqda' AND attempts = $2`,
		j.ID, j.Attempts, MaxAttempts, retryDelay)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}
