// GB-9.01: jobs navbatining testlari — haqiqiy Postgres'da (internal/pgtest: har test oʻz sxemasida).
// Avval shu papkada: docker compose up -d --wait db
//
// Vazifa tekshiruvi (TASK.md) — TestDoneLeaseLost. Qolganlari videodagi kod (boshidan oʻtadi). Bu faylni oʻzgartirmang.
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
	o, err := st.PlaceOrder(ctx, 2, "", []store.OrderItem{{ProductID: 1, Quantity: 1}})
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
	if _, err := st.PlaceOrder(ctx, 2, "", []store.OrderItem{{ProductID: 1, Quantity: 1_000_000}}); err == nil {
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

// Fail: job navbatga qaytadi (kutmoqda, vaqti keyinroq); eski olish natijasini yoza olmaydi.
func TestFail(t *testing.T) {
	pool := pgtest.New(t)
	enqueue(t, pool, 1)
	ctx := context.Background()
	j, err := jobs.Claim(ctx, pool, "A", lease)
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.Fail(ctx, pool, j); err != nil {
		t.Fatalf("Fail: %v", err)
	}
	if r := get(t, pool, j.ID); r.status != "kutmoqda" {
		t.Errorf("Fail'dan keyin status %q; kutilgan kutmoqda", r.status)
	}
	if _, err := jobs.Claim(ctx, pool, "B", lease); !errors.Is(err, jobs.ErrEmpty) {
		t.Errorf("Fail'dan keyin job darhol emas, retryDelay'dan keyin olinishi kerak: Claim = %v", err)
	}
	if err := jobs.Fail(ctx, pool, j); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Errorf("ikkinchi Fail = %v; kutilgan ErrLeaseLost (job endi bu olishniki emas)", err)
	}
}

// VAZIFA (TASK.md): A job'ni oldi va osilib qoldi, lease tugadi, job B'ga oʻtdi. Endi A uygʻonib Done chaqiradi:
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
