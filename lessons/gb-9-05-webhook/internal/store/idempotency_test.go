package store

import (
	"context"
	"errors"
	"testing"

	"github.com/abdurahmon27/bozor/internal/idem"
	"github.com/abdurahmon27/bozor/internal/pgtest"
)

// Kalit javobi, buyurtma, chek job'i va outbox event'i birga yoziladi yoki birga bekor boʻladi.
func TestPlaceOrderIdempotencyAtomic(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	st := New(pool)
	type state struct{ orders, jobs, events, stock int }
	read := func() state {
		t.Helper()
		var s state
		if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM orders),
			(SELECT count(*) FROM jobs), (SELECT count(*) FROM outbox),
			(SELECT stock FROM products WHERE id = 3)`).Scan(&s.orders, &s.jobs, &s.events, &s.stock); err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := read()
	c, saved, err := idem.Begin(ctx, pool, 2, "bir-buyurtma", idem.Hash([]byte("choy")))
	if err != nil || saved != nil {
		t.Fatalf("Begin: saved=%v, err=%v", saved, err)
	}
	o, err := st.PlaceOrder(ctx, 2, &c, "Chilonzor", []OrderItem{{ProductID: 3, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}
	_, saved, err = idem.Begin(ctx, pool, 2, "bir-buyurtma", idem.Hash([]byte("choy")))
	want, encodeErr := idem.Created(o)
	if encodeErr != nil || err != nil || saved == nil || saved.Code != want.Code || string(saved.Body) != string(want.Body) {
		t.Fatalf("saqlangan javob: %+v, err=%v, encode=%v; kutilgan %+v", saved, err, encodeErr, want)
	}
	after := read()
	if after != (state{before.orders + 1, before.jobs + 1, before.events + 1, before.stock - 1}) {
		t.Fatalf("bitta buyurtma, job, event va qoldiq −1: oldin %+v, keyin %+v", before, after)
	}

	// Kalit egasi yoʻqolsa, Finish xatosi undan oldin yozilgan buyurtma, job va event'ni ham bekor qiladi.
	lost, _, err := idem.Begin(ctx, pool, 2, "yoqolgan", idem.Hash(nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := lost.Release(ctx, pool); err != nil {
		t.Fatal(err)
	}
	_, err = st.PlaceOrder(ctx, 2, &lost, "", []OrderItem{{ProductID: 3, Quantity: 1}})
	if !errors.Is(err, idem.ErrLost) {
		t.Fatalf("yoʻqolgan kalit: %v; kutilgan ErrLost", err)
	}
	if got := read(); got != after {
		t.Fatalf("Finish xatosidan keyin hammasi bekor boʻlsin: oldin %+v, keyin %+v", after, got)
	}
}
