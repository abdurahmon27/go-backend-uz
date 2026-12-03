// Vazifa tekshiruvi (TASK.md): compare — Postgres kerak emas.
//
//	go test ./cmd/tekshir -run Compare
//
// TestSnapshot esa haqiqiy Postgres'da (pgtest, GB-5.10): avval docker compose up -d --wait db.
package main

import (
	"context"
	"slices"
	"testing"

	"github.com/abdurahmon27/bozor/internal/pgtest"
)

// full — asl baza: laboratoriyadagi sonlar (seed.sql + kop.sql), migratsiya 7.
func full() snapshot {
	return snapshot{
		Rows:    map[string]int64{"users": 3, "products": 4, "orders": 200002, "order_items": 400004, "sessions": 0},
		Version: 7,
	}
}

func TestCompareSame(t *testing.T) {
	if d := compare(full(), full()); len(d) != 0 {
		t.Errorf("bir xil bazalar: farq boʻlmasligi kerak, compare %q qaytardi", d)
	}
}

func TestCompareRows(t *testing.T) {
	dst := full()
	dst.Rows["orders"] = 41
	want := []string{"orders: asl 200002, tiklangan 41"}
	if d := compare(full(), dst); !slices.Equal(d, want) {
		t.Errorf("orders 200002 → 41: kutilgan %q, compare %q qaytardi", want, d)
	}
}

func TestCompareMissingTable(t *testing.T) {
	dst := full()
	delete(dst.Rows, "orders") // tiklangan bazada orders jadvali umuman yoʻq
	want := []string{"orders: tiklangan bazada yoʻq"}
	if d := compare(full(), dst); !slices.Equal(d, want) {
		t.Errorf("tiklangan bazada orders jadvali yoʻq: kutilgan %q, compare %q qaytardi.\n"+
			"Yoʻq jadval «0 qator» emas: dst.Rows'da kalit borligini tekshiring (v, ok := m[k], GB-2.02)", want, d)
	}
}

func TestCompareVersion(t *testing.T) {
	dst := full()
	dst.Version = 6
	want := []string{"migratsiya: asl 7, tiklangan 6"}
	if d := compare(full(), dst); !slices.Equal(d, want) {
		t.Errorf("migratsiya 7 → 6: kutilgan %q, compare %q qaytardi.\n"+
			"Qatorlar soni bir xil boʻlsa ham sxema boshqa — bu ham farq (TASK.md)", want, d)
	}
}

func TestCompareOrder(t *testing.T) {
	dst := full()
	delete(dst.Rows, "users")
	dst.Rows["orders"] = 0
	dst.Version = 5
	want := []string{
		"users: tiklangan bazada yoʻq",
		"orders: asl 200002, tiklangan 0",
		"migratsiya: asl 7, tiklangan 5",
	}
	if d := compare(full(), dst); !slices.Equal(d, want) {
		t.Errorf("uch farq: kutilgan %q (tables tartibida, migratsiya oxirida), compare %q qaytardi", want, d)
	}
}

// TestSnapshot — takeSnapshot haqiqiy bazada: seed.sql'dagi sonlar va kamida 12-migratsiya (GB-9.06 vazifasi 13-ni qoʻshadi).
func TestSnapshot(t *testing.T) {
	pool := pgtest.New(t)
	s, err := takeSnapshot(context.Background(), pool)
	if err != nil {
		t.Fatalf("takeSnapshot: %v", err)
	}
	want := map[string]int64{"users": 3, "products": 4, "orders": 2, "order_items": 4, "sessions": 0, "jobs": 0, "outbox": 0, "processed_webhooks": 0}
	for k, v := range want {
		if s.Rows[k] != v {
			t.Errorf("%s: %d qator, kutilgan %d (seed.sql)", k, s.Rows[k], v)
		}
	}
	if s.Version < 12 {
		t.Errorf("migratsiya %d, kutilgan kamida 12 (migrations/00012_orders_created_at.sql)", s.Version)
	}
}

// TestSnapshotMissingTable — bazada yoʻq jadval Rows'ga umuman tushmaydi (0 emas): compare uni «yoʻq» deb ajratadi.
func TestSnapshotMissingTable(t *testing.T) {
	pool := pgtest.New(t)
	if _, err := pool.Exec(context.Background(), "DROP TABLE sessions"); err != nil {
		t.Fatalf("DROP TABLE sessions: %v", err)
	}
	s, err := takeSnapshot(context.Background(), pool)
	if err != nil {
		t.Fatalf("takeSnapshot: %v", err)
	}
	if n, ok := s.Rows["sessions"]; ok {
		t.Errorf("sessions jadvali yoʻq, lekin Rows[\"sessions\"] = %d; kalit boʻlmasligi kerak", n)
	}
	if s.Rows["orders"] != 2 {
		t.Errorf("orders: %d qator, kutilgan 2", s.Rows["orders"])
	}
}
