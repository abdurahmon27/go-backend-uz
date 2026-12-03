// GB-9.01: jobs navbatining testlari — haqiqiy Postgres'da (internal/pgtest: har test oʻz sxemasida).
// Avval shu papkada: docker compose up -d --wait db
//
// GB-9.02 vazifasining tekshiruvi (TASK.md) — TestFailBackoff. Qolganlari videodagi va oldingi darslardagi kod
// (boshidan oʻtadi; TestDoneLeaseLost — GB-9.01'ning vazifasi). Bu faylni oʻzgartirmang.
//
//	go test ./internal/jobs
package jobs_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/jobs"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

const lease = time.Hour // testlarda lease oʻz-oʻzidan tugamaydi: tugashini locked_at'ni surib yasaymiz

// enqueue n ta «chek» job'ini yozadi (har biri oʻz transaction'ida, Enqueue tx oladi).
func enqueue(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	ctx := context.Background()
	for i := range n {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := jobs.Enqueue(ctx, tx, "chek", jobs.Receipt{OrderID: int64(i + 1)}); err != nil {
			t.Fatalf("Enqueue: %v", err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
}

// expire — worker oʻldi va lease tugadi: job'ning locked_at'ini lease'dan ham oldinga suramiz.
func expire(t *testing.T, pool *pgxpool.Pool, id int64) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		"UPDATE jobs SET locked_at = now() - interval '2 hours' WHERE id = $1", id)
	if err != nil {
		t.Fatal(err)
	}
}

type row struct {
	status, lockedBy string
	attempts         int
}

func get(t *testing.T, pool *pgxpool.Pool, id int64) row {
	t.Helper()
	var r row
	err := pool.QueryRow(context.Background(),
		"SELECT status, coalesce(locked_by, ''), attempts FROM jobs WHERE id = $1", id).
		Scan(&r.status, &r.lockedBy, &r.attempts)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Buyurtma va chek job'i bitta transaction'da: buyurtma yozilsa job bor, buyurtma bekor boʻlsa job ham yoʻq.
func TestPlaceOrderEnqueuesReceipt(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	st := store.New(pool)
	o, err := st.PlaceOrder(ctx, 2, nil, "", []store.OrderItem{{ProductID: 1, Quantity: 1}})
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	var kind, status string
	var orderID int64
	err = pool.QueryRow(ctx, "SELECT kind, status, (payload->>'order_id')::bigint FROM jobs").Scan(&kind, &status, &orderID)
	if err != nil {
		t.Fatalf("buyurtmadan keyin jobs'da bitta qator kutilgan: %v", err)
	}
	if kind != "chek" || status != "kutmoqda" || orderID != o.ID {
		t.Errorf("job = (%s, %s, order_id %d); kutilgan (chek, kutmoqda, order_id %d)", kind, status, orderID, o.ID)
	}
	// Qoldiqdan koʻp soʻraldi: buyurtma bekor → job ham yozilmasligi kerak.
	if _, err := st.PlaceOrder(ctx, 2, nil, "", []store.OrderItem{{ProductID: 1, Quantity: 1_000_000}}); err == nil {
		t.Fatal("qoldiqdan koʻp buyurtma xato bermadi")
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM jobs").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("bekor boʻlgan buyurtmadan keyin jobs'da %d qator; kutilgan 1 (job buyurtma bilan birga bekor boʻladi)", n)
	}
}

// SKIP LOCKED: birinchi job boshqa transaction'da qulflangan — Claim uni kutmaydi, ikkinchisini oladi.
func TestClaimSkipsLocked(t *testing.T) {
	pool := pgtest.New(t)
	enqueue(t, pool, 2)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx) // «A worker»: 1-job'ni qulflab turibdi
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SELECT id FROM jobs WHERE id = 1 FOR UPDATE"); err != nil {
		t.Fatal(err)
	}
	j, err := jobs.Claim(ctx, pool, "B", lease)
	if err != nil {
		t.Fatalf("Claim: %v (qulflangan qatorni kutmasligi kerak: SKIP LOCKED)", err)
	}
	if j.ID != 2 || j.Attempts != 1 {
		t.Errorf("Claim = job %d, attempts %d; kutilgan job 2, attempts 1", j.ID, j.Attempts)
	}
}

// Ikki yuz job, toʻrt parallel worker: har job aynan bir marta olinadi (attempts = 1), hammasi bajariladi.
func TestClaimParallel(t *testing.T) {
	pool := pgtest.New(t)
	const n = 200
	enqueue(t, pool, n)
	ctx := context.Background()

	var wg sync.WaitGroup
	for _, name := range []string{"A", "B", "C", "D"} {
		wg.Go(func() {
			for {
				j, err := jobs.Claim(ctx, pool, name, lease)
				if errors.Is(err, jobs.ErrEmpty) {
					return
				}
				if err != nil {
					t.Errorf("%s: Claim: %v", name, err)
					return
				}
				if err := jobs.Done(ctx, pool, j); err != nil {
					t.Errorf("%s: Done: %v", name, err)
					return
				}
			}
		})
	}
	wg.Wait()
	var done, once int
	err := pool.QueryRow(ctx,
		"SELECT count(*) FILTER (WHERE status = 'bajarildi'), count(*) FILTER (WHERE attempts = 1) FROM jobs").
		Scan(&done, &once)
	if err != nil {
		t.Fatal(err)
	}
	if done != n || once != n {
		t.Errorf("bajarildi %d, bir marta olingan %d; kutilgan %d va %d", done, once, n, n)
	}
}

// Lease: olingan job boshqa worker'ga berilmaydi; lease tugagach (worker oʻldi) — beriladi, attempts 2.
func TestLeaseReclaim(t *testing.T) {
	pool := pgtest.New(t)
	enqueue(t, pool, 1)
	ctx := context.Background()

	a, err := jobs.Claim(ctx, pool, "A", lease)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jobs.Claim(ctx, pool, "B", lease); !errors.Is(err, jobs.ErrEmpty) {
		t.Fatalf("lease tugamagan job B'ga berilmasligi kerak: Claim = %v, kutilgan ErrEmpty", err)
	}
	expire(t, pool, a.ID)
	b, err := jobs.Claim(ctx, pool, "B", lease)
	if err != nil {
		t.Fatalf("lease tugagan job B'ga berilishi kerak: %v", err)
	}
	if b.ID != a.ID || b.Attempts != 2 {
		t.Errorf("B: job %d, attempts %d; kutilgan job %d, attempts 2", b.ID, b.Attempts, a.ID)
	}
}

// Fail: vaqtinchalik xato (503, Retry-After bir soat) — job navbatga qaytadi (kutmoqda, vaqti keyinroq);
// eski olish natijasini yoza olmaydi.
func TestFail(t *testing.T) {
	pool := pgtest.New(t)
	enqueue(t, pool, 1)
	ctx := context.Background()
	j, err := jobs.Claim(ctx, pool, "A", lease)
	if err != nil {
		t.Fatal(err)
	}
	unavailable := &retry.StatusError{Code: 503, RetryAfter: time.Hour}
	if err := jobs.Fail(ctx, pool, j, unavailable); err != nil {
		t.Fatalf("Fail: %v", err)
	}
	if r := get(t, pool, j.ID); r.status != "kutmoqda" {
		t.Errorf("Fail'dan keyin status %q; kutilgan kutmoqda", r.status)
	}
	if _, err := jobs.Claim(ctx, pool, "B", lease); !errors.Is(err, jobs.ErrEmpty) {
		t.Errorf("Fail'dan keyin job darhol emas, keyinroq olinishi kerak: Claim = %v", err)
	}
	if err := jobs.Fail(ctx, pool, j, unavailable); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Errorf("ikkinchi Fail = %v; kutilgan ErrLeaseLost (job endi bu olishniki emas)", err)
	}
}

// GB-9.01 vazifasi: A job'ni oldi va osilib qoldi, lease tugadi, job B'ga oʻtdi. Endi A uygʻonib Done chaqiradi:
// u B'ning job'ini «bajarildi» deb yozmasligi kerak — ErrLeaseLost qaytarsin. B'ning Done'i esa ishlaydi.
func TestDoneLeaseLost(t *testing.T) {
	pool := pgtest.New(t)
	enqueue(t, pool, 1)
	ctx := context.Background()

	a, err := jobs.Claim(ctx, pool, "A", lease)
	if err != nil {
		t.Fatal(err)
	}
	expire(t, pool, a.ID)
	b, err := jobs.Claim(ctx, pool, "B", lease)
	if err != nil {
		t.Fatal(err)
	}

	err = jobs.Done(ctx, pool, a)
	if !errors.Is(err, jobs.ErrLeaseLost) {
		t.Errorf("A'ning lease'i tugagan, job B'da: Done(A) = %v; kutilgan jobs.ErrLeaseLost.\n"+
			"Done faqat job hali shu olishniki boʻlsa yozsin: WHERE'ga status = 'ishlanmoqda' va attempts = $2 (TASK.md)", err)
	}
	if r := get(t, pool, a.ID); r.status != "ishlanmoqda" || r.lockedBy != "B" {
		t.Errorf("Done(A)'dan keyin job: status %q, locked_by %q; kutilgan «ishlanmoqda», «B» — B hali ishlayapti", r.status, r.lockedBy)
	}
	if err := jobs.Done(ctx, pool, b); err != nil {
		t.Fatalf("Done(B) = %v; B job'ning hozirgi egasi, nil kutilgan", err)
	}
	if r := get(t, pool, b.ID); r.status != "bajarildi" {
		t.Errorf("Done(B)'dan keyin status %q; kutilgan bajarildi", r.status)
	}
	if err := jobs.Done(ctx, pool, b); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Errorf("ikkinchi Done(B) = %v; kutilgan ErrLeaseLost: bajarilgan job'ni qayta belgilab boʻlmaydi", err)
	}
}

// Worker'ni har safar yiqitadigan job: lease'dan MaxAttempts marta qaytgach, keyingi Claim uni «xato» qiladi.
func TestClaimGivesUp(t *testing.T) {
	pool := pgtest.New(t)
	enqueue(t, pool, 1)
	ctx := context.Background()
	for i := 1; i <= jobs.MaxAttempts; i++ {
		j, err := jobs.Claim(ctx, pool, "A", lease)
		if err != nil {
			t.Fatalf("%d-olish: %v", i, err)
		}
		expire(t, pool, j.ID) // worker oʻldi
	}
	if _, err := jobs.Claim(ctx, pool, "A", lease); !errors.Is(err, jobs.ErrGaveUp) {
		t.Fatalf("%d marta olingan job: Claim = %v; kutilgan ErrGaveUp", jobs.MaxAttempts, err)
	}
	if r := get(t, pool, 1); r.status != "xato" {
		t.Errorf("status %q; kutilgan xato", r.status)
	}
	if _, err := jobs.Claim(ctx, pool, "A", lease); !errors.Is(err, jobs.ErrEmpty) {
		t.Errorf("«xato» job qayta olinmasligi kerak: Claim = %v", err)
	}
}

// claimN — n ta job'ni A nomidan oladi.
func claimN(t *testing.T, pool *pgxpool.Pool, n int) []jobs.Job {
	t.Helper()
	var js []jobs.Job
	for range n {
		j, err := jobs.Claim(context.Background(), pool, "A", lease)
		if err != nil {
			t.Fatalf("Claim: %v", err)
		}
		js = append(js, j)
	}
	return js
}

// delay — Fail'dan keyin job qancha vaqtdan keyin yana olinadi: run_at − before (before — Fail'dan oldingi bazadagi vaqt).
func delay(t *testing.T, pool *pgxpool.Pool, id int64, before time.Time) (string, time.Duration) {
	t.Helper()
	var status string
	var runAt time.Time
	err := pool.QueryRow(context.Background(), "SELECT status, run_at FROM jobs WHERE id = $1", id).Scan(&status, &runAt)
	if err != nil {
		t.Fatal(err)
	}
	return status, runAt.Sub(before)
}

func dbNow(t *testing.T, pool *pgxpool.Pool) time.Time {
	t.Helper()
	var now time.Time
	if err := pool.QueryRow(context.Background(), "SELECT clock_timestamp()").Scan(&now); err != nil {
		t.Fatal(err)
	}
	return now
}

// VAZIFA (TASK.md): Fail xato sababiga qaraydi.
//   - doimiy xato (422, notoʻgʻri payload) → darhol «xato»: qayta urinish xuddi shu javobni oladi;
//   - vaqtinchalik xato (503) → «kutmoqda», run_at = hozir + retry.Backoff(j.Attempts−1, RetryBase, RetryMax):
//     birinchi olishdan keyin [0, 10 s) oraligʻidan, har job uchun boshqa (full jitter);
//   - Retry-After boʻlsa, kutish undan kam emas;
//   - MaxAttempts'chi olishdan keyin vaqtinchalik xato ham → «xato».
func TestFailBackoff(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	const n = 20
	enqueue(t, pool, n+4)
	js := claimN(t, pool, n+4)
	const slack = 2 * time.Second // Go, pgx va Postgres orasidagi millisekundlar uchun zaxira

	// 1. Doimiy xato.
	before := dbNow(t, pool)
	if err := jobs.Fail(ctx, pool, js[0], &retry.StatusError{Code: 422}); err != nil {
		t.Fatalf("Fail(422): %v", err)
	}
	if st, _ := delay(t, pool, js[0].ID, before); st != "xato" {
		t.Errorf("HTTP 422 bilan Fail'dan keyin status %q; kutilgan «xato»: doimiy xatoni qayta urinish foydasiz "+
			"(retry.Retryable(cause) == false → darhol «xato»)", st)
	}

	// 2. Vaqtinchalik xato, bir lahzada yiqilgan n ta job: hammasi [0, RetryBase) ichida, har xil.
	before = dbNow(t, pool)
	var lo, hi time.Duration = time.Hour, -time.Hour
	for _, j := range js[1 : n+1] {
		if err := jobs.Fail(ctx, pool, j, &retry.StatusError{Code: 503}); err != nil {
			t.Fatalf("Fail(503): %v", err)
		}
	}
	for _, j := range js[1 : n+1] {
		st, d := delay(t, pool, j.ID, before)
		if st != "kutmoqda" {
			t.Fatalf("HTTP 503 bilan Fail'dan keyin status %q; kutilgan «kutmoqda»: vaqtinchalik xato qayta urinadi", st)
		}
		lo, hi = min(lo, d), max(hi, d)
	}
	if lo < -slack || hi > jobs.RetryBase+slack {
		t.Errorf("birinchi olishdan keyingi Fail: run_at hozir + %v … %v; kutilgan [0, %v) oraligʻida "+
			"(retry.Backoff(j.Attempts-1, RetryBase, RetryMax))", lo.Round(time.Second), hi.Round(time.Second), jobs.RetryBase)
	} else if hi-lo < jobs.RetryBase/5 {
		t.Errorf("bir lahzada yiqilgan %d job'ning run_at'lari bir-biriga juda yaqin (%v … %v): jitter yoʻq — "+
			"hammasi bir lahzada qaytib, provayderni yana bosadi", n, lo.Round(time.Millisecond), hi.Round(time.Millisecond))
	}

	// 3. Retry-After: kutish undan kam emas.
	j := js[n+1]
	before = dbNow(t, pool)
	if err := jobs.Fail(ctx, pool, j, &retry.StatusError{Code: 429, RetryAfter: 30 * time.Minute}); err != nil {
		t.Fatalf("Fail(429): %v", err)
	}
	if _, d := delay(t, pool, j.ID, before); d < 30*time.Minute-slack {
		t.Errorf("429, Retry-After 30 daqiqa: run_at hozir + %v; kutilgan kamida 30m0s (server aytgan vaqt)", d.Round(time.Second))
	}

	// 4. Oxirgi urinish: vaqtinchalik xato ham → «xato».
	j = js[n+2]
	if _, err := pool.Exec(ctx, "UPDATE jobs SET attempts = $2 WHERE id = $1", j.ID, jobs.MaxAttempts); err != nil {
		t.Fatal(err)
	}
	j.Attempts = jobs.MaxAttempts
	before = dbNow(t, pool)
	if err := jobs.Fail(ctx, pool, j, &retry.StatusError{Code: 503}); err != nil {
		t.Fatalf("Fail(503, oxirgi urinish): %v", err)
	}
	if st, _ := delay(t, pool, j.ID, before); st != "xato" {
		t.Errorf("attempts = MaxAttempts (%d) va 503: status %q; kutilgan «xato»: urinishlar tugadi", jobs.MaxAttempts, st)
	}

	// 5. Oyna oʻsadi: uchinchi olishdan keyin [0, 4·RetryBase) — birinchisidagidek [0, RetryBase) emas, 1 daqiqa ham emas.
	j = js[n+3]
	if _, err := pool.Exec(ctx, "UPDATE jobs SET attempts = 3 WHERE id = $1", j.ID); err != nil {
		t.Fatal(err)
	}
	j.Attempts = 3
	before = dbNow(t, pool)
	if err := jobs.Fail(ctx, pool, j, &retry.StatusError{Code: 503}); err != nil {
		t.Fatalf("Fail(503, 3-olish): %v", err)
	}
	if st, d := delay(t, pool, j.ID, before); st != "kutmoqda" || d < -slack || d > 4*jobs.RetryBase+slack {
		t.Errorf("3-olishdan keyin 503: status %q, run_at hozir + %v; kutilgan «kutmoqda» va [0, %v) "+
			"(retry.Backoff(2, RetryBase, RetryMax))", st, d.Round(time.Second), 4*jobs.RetryBase)
	}
}
