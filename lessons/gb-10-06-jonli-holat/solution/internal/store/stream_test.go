package store_test

import (
	"context"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/store"
	"testing"
)

func TestPaymentStatusOutbox(t *testing.T) {
	p := pgtest.New(t)
	ctx := context.Background()
	s := store.New(p)
	// Outbox write failure must roll back the order update too.
	if _, err := p.Exec(ctx, `ALTER TABLE outbox ADD CONSTRAINT stream_fail CHECK (type <> 'order.status')`); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkPaid(ctx, 41, 3600000); err == nil {
		t.Fatal("outbox xatosi qaytishi kerak")
	}
	var status string
	if err := p.QueryRow(ctx, `SELECT status FROM orders WHERE id=41`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "yangi" {
		t.Fatalf("rollback: yangi kerak, hozir %s", status)
	}
	if _, err := p.Exec(ctx, `ALTER TABLE outbox DROP CONSTRAINT stream_fail`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := s.MarkPaid(ctx, 41, 3600000); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := p.QueryRow(ctx, `SELECT count(*) FROM outbox WHERE order_id=41 AND type='order.status' AND payload->>'status'='tolandi'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("idempotent to'lov bitta status event yozishi kerak, hozir %d", n)
	}
}
