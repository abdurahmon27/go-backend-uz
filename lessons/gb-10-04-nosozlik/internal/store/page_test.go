package store

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/abdurahmon27/bozor/internal/cursor"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/jackc/pgx/v5/pgxpool"
)

// addOrders sinov buyurtmalarini qoʻshadi: har vaqtda bir nechta (tie) va ikki egasi aralash.
// seed.sql'dagi 41 (Dilnoza) va 42 (Jasur) ham bor: ularning created_at'i bir xil (bitta INSERT'dagi now()).
func addOrders(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO orders (user_id, status, created_at)
		SELECT 1 + i % 2, 'yetkazildi', timestamptz '2026-10-01 00:00:00+00' + (i / 3) * interval '1 second'
		FROM generate_series(1, 30) AS i`) // har soniyada 3 ta buyurtma: sahifa chegarasi tie ichiga tushadi
	if err != nil {
		t.Fatalf("sinov buyurtmalari: %v", err)
	}
}

// want — kutilgan tartib: SQL'ning oʻzi (created_at DESC, id DESC), ixtiyoriy egasi bilan.
func want(t *testing.T, pool *pgxpool.Pool, where string) []int64 {
	t.Helper()
	rows, err := pool.Query(context.Background(), "SELECT id FROM orders "+where+" ORDER BY created_at DESC, id DESC")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids
}

func ids(rows []OrderRow) []int64 {
	out := make([]int64, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

type pageFunc func(c cursor.Cursor, limit int) ([]OrderRow, bool, error)

// walk birinchi sahifadan oxirigacha next boʻyicha yuradi; har sahifa ≤ limit, oxirgisida more = false.
func walk(t *testing.T, name string, page pageFunc, limit int) []int64 {
	t.Helper()
	var all []int64
	var c cursor.Cursor
	for i := 0; ; i++ {
		rows, more, err := page(c, limit)
		if err != nil {
			t.Fatalf("%s, %d-sahifa: %v", name, i+1, err)
		}
		if len(rows) > limit {
			t.Fatalf("%s, %d-sahifa: %d qator, limit %d", name, i+1, len(rows), limit)
		}
		all = append(all, ids(rows)...)
		if !more || i > 100 {
			return all
		}
		last := rows[len(rows)-1]
		c = cursor.Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
}

// TestOrdersPage — videodagi admin sahifasi: hamma buyurtmalar, takrorsiz va tushib qolmasdan, tie'lar ichida ham.
func TestOrdersPage(t *testing.T) {
	pool := pgtest.New(t)
	addOrders(t, pool)
	st := New(pool)
	ctx := context.Background()
	exp := want(t, pool, "")
	for _, limit := range []int{1, 2, 4, 7, 100} {
		got := walk(t, "OrdersPage", func(c cursor.Cursor, n int) ([]OrderRow, bool, error) { return st.OrdersPage(ctx, c, n) }, limit)
		if !slices.Equal(got, exp) {
			t.Errorf("limit %d: sahifalar ketma-ket %v\n  kutilgan %v", limit, got, exp)
		}
	}
	// prev: 2-sahifaning birinchi qatoridan orqaga — aynan 1-sahifa.
	p1, _, _ := st.OrdersPage(ctx, cursor.Cursor{}, 4)
	last := p1[len(p1)-1]
	p2, _, _ := st.OrdersPage(ctx, cursor.Cursor{CreatedAt: last.CreatedAt, ID: last.ID}, 4)
	back, more, err := st.OrdersPage(ctx, cursor.Cursor{Prev: true, CreatedAt: p2[0].CreatedAt, ID: p2[0].ID}, 4)
	if err != nil || !slices.Equal(ids(back), ids(p1)) || more {
		t.Errorf("prev: %v more=%v err=%v, kutilgan %v more=false", ids(back), more, err, ids(p1))
	}
}

// TestUserOrdersPage — VAZIFA (TASK.md, 1-qadam): faqat oʻz buyurtmalari, oʻsha tartibda, sahifalar orasida
// yangi buyurtma qoʻshilsa ham takror yoʻq.
func TestUserOrdersPage(t *testing.T) {
	pool := pgtest.New(t)
	addOrders(t, pool)
	st := New(pool)
	ctx := context.Background()
	if _, _, err := st.UserOrdersPage(ctx, 1, cursor.Cursor{}, 2); err != nil {
		t.Fatalf("UserOrdersPage(Dilnoza, birinchi sahifa): %v — TASK.md, 1-qadam", err)
	}
	for _, u := range []int64{1, 2} {
		exp := want(t, pool, fmt.Sprintf("WHERE user_id = %d", u))
		for _, limit := range []int{1, 2, 3, 50} {
			got := walk(t, "UserOrdersPage", func(c cursor.Cursor, n int) ([]OrderRow, bool, error) {
				return st.UserOrdersPage(ctx, u, c, n)
			}, limit)
			if !slices.Equal(got, exp) {
				t.Errorf("foydalanuvchi %d, limit %d: sahifalar ketma-ket %v\n  kutilgan %v (faqat user_id = %d, created_at DESC, id DESC; tie'da id) — TASK.md, 1-qadam",
					u, limit, got, exp, u)
			}
		}
	}
	// 1-sahifa → yangi buyurtma → 2-sahifa: 1-sahifadagi qator qaytmaydi (OFFSET'da qaytardi).
	p1, _, err := st.UserOrdersPage(ctx, 1, cursor.Cursor{}, 3)
	if err != nil || len(p1) != 3 {
		t.Fatalf("1-sahifa: %v, %v", ids(p1), err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO orders (user_id) VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	last := p1[len(p1)-1]
	p2, _, err := st.UserOrdersPage(ctx, 1, cursor.Cursor{CreatedAt: last.CreatedAt, ID: last.ID}, 3)
	if err != nil {
		t.Fatal(err)
	}
	exp := want(t, pool, "WHERE user_id = 1 AND id <> (SELECT max(id) FROM orders)")
	if got := append(ids(p1), ids(p2)...); !slices.Equal(got, exp[:len(got)]) {
		t.Errorf("orada yangi buyurtma: 1+2-sahifa %v, kutilgan %v (takrorsiz) — TASK.md, 1-qadam", got, exp[:len(got)])
	}
	// prev: 2-sahifadan orqaga — 1-sahifa (yangi buyurtma chegaradan uzoqda, u limit'dan tashqarida).
	back, _, err := st.UserOrdersPage(ctx, 1, cursor.Cursor{Prev: true, CreatedAt: p2[0].CreatedAt, ID: p2[0].ID}, 3)
	if err != nil || !slices.Equal(ids(back), ids(p1)) {
		t.Errorf("prev: %v (%v), kutilgan %v (yangisi birinchi) — TASK.md, 1-qadam", ids(back), err, ids(p1))
	}
}

// TestUserOrdersIndex — VAZIFA (TASK.md, 3-qadam): (user_id, created_at, id) index bor, faqat user_id'li eskisi yoʻq.
func TestUserOrdersIndex(t *testing.T) {
	pool := pgtest.New(t)
	rows, err := pool.Query(context.Background(), "SELECT indexdef FROM pg_indexes WHERE tablename = 'orders' AND schemaname = current_schema()")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var defs []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			t.Fatal(err)
		}
		defs = append(defs, d)
	}
	has := func(cols string) bool {
		return slices.ContainsFunc(defs, func(d string) bool { return strings.HasSuffix(d, "USING btree ("+cols+")") })
	}
	if !has("user_id, created_at, id") {
		t.Errorf("orders'da (user_id, created_at, id) index yoʻq — TASK.md, 3-qadam: migrations/00013_….sql\n  hozirgi index'lar: %s",
			strings.Join(defs, "\n    "))
	}
	if has("user_id") {
		t.Errorf("faqat (user_id) index hamon bor: yangi index'ning boshi aynan u, eskisi ortiqcha — TASK.md, 3-qadam (DROP INDEX)")
	}
}
