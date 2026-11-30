// GB-9.04: outbox va relay testlari — haqiqiy Postgres'da (internal/pgtest: har test oʻz sxemasida).
// Avval shu papkada: docker compose up -d --wait db
//
// Vazifaning tekshiruvi (TASK.md) — TestClaimOrder: bitta buyurtmaning event'lari tartib bilan ketsin. Qolganlari
// videodagi kod (boshidan oʻtadi). Bu faylni oʻzgartirmang.
//
//	go test ./internal/outbox
package outbox_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/outbox"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// add — bitta event, oʻz transaction'ida (Add tx oladi).
func add(t *testing.T, pool *pgxpool.Pool, orderID int64, typ string) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := outbox.Add(ctx, tx, orderID, typ, events.NoteChanged{Note: "test"}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

// claim — yangi transaction ochib, Claim'ni chaqiradi; tx ochiq qoladi (qulflar turadi), test oxirida bekor boʻladi.
func claim(t *testing.T, pool *pgxpool.Pool, n int) (pgx.Tx, []int64) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tx.Rollback(context.Background()) })
	evs, err := outbox.Claim(ctx, tx, n)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	ids := []int64{}
	for _, e := range evs {
		ids = append(ids, e.ID)
	}
	return tx, ids
}

func unsent(t *testing.T, pool *pgxpool.Pool) []int64 {
	t.Helper()
	rows, err := pool.Query(context.Background(), "SELECT id FROM outbox WHERE sent_at IS NULL ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func TestAddRollback(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := outbox.Add(ctx, tx, 41, events.OrderCreated, events.Created{UserID: 1}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	tx.Rollback(ctx)
	if got := unsent(t, pool); len(got) != 0 {
		t.Fatalf("ROLLBACK'dan keyin outbox'da %v: event transaction bilan birga bekor boʻlishi kerak", got)
	}
}

// Ikki relay bir vaqtda: SKIP LOCKED — B qulflangan event'ni kutmaydi, keyingisini oladi (GB-9.01).
func TestClaimSkipLocked(t *testing.T) {
	pool := pgtest.New(t)
	add(t, pool, 41, events.OrderCreated)
	add(t, pool, 42, events.OrderCreated)
	_, a := claim(t, pool, 1)
	_, b := claim(t, pool, 10)
	if !slices.Equal(a, []int64{1}) || !slices.Equal(b, []int64{2}) {
		t.Fatalf("A oldi %v, B oldi %v; kutilgan A [1], B [2]", a, b)
	}
}

// VAZIFA (TASK.md): bitta buyurtmaning keyingi event'i oldingisi yuborilmaguncha olinmaydi.
func TestClaimOrder(t *testing.T) {
	pool := pgtest.New(t)
	add(t, pool, 41, events.OrderCreated)     // 1
	add(t, pool, 41, events.OrderNoteChanged) // 2: oʻsha buyurtma, keyingi event
	add(t, pool, 42, events.OrderCreated)     // 3: boshqa buyurtma

	txA, all := claim(t, pool, 10)
	if !slices.Equal(all, []int64{1, 3}) {
		t.Fatalf("bitta relay: Claim %v qaytardi, kutilgan [1 3]: event 2 (buyurtma 41) event 1 yuborilmaguncha "+
			"olinmasligi kerak — aks holda tartib buziladi (TASK.md)", all)
	}
	txA.Rollback(context.Background())

	_, a := claim(t, pool, 1)  // relay A: event 1 qulflangan, hali yuborilmagan
	_, b := claim(t, pool, 10) // relay B
	if !slices.Equal(a, []int64{1}) || !slices.Equal(b, []int64{3}) {
		t.Fatalf("ikki relay: A %v, B %v; kutilgan A [1], B [3]: B event 2'ni olmasligi kerak — event 1 A'da "+
			"qulflangan va hali yuborilmagan, B uni oʻtkazib, 2'ni oldinroq yuborib qoʻyadi (TASK.md)", a, b)
	}
}

// Event 1 yuborilgach (sent_at), event 2 navbatga chiqadi.
func TestClaimAfterSent(t *testing.T) {
	pool := pgtest.New(t)
	add(t, pool, 41, events.OrderCreated)
	add(t, pool, 41, events.OrderNoteChanged)
	if _, err := pool.Exec(context.Background(), "UPDATE outbox SET sent_at = now() WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	if _, ids := claim(t, pool, 10); !slices.Equal(ids, []int64{2}) {
		t.Fatalf("event 1 yuborilgan: Claim %v, kutilgan [2]", ids)
	}
}

// fakePub — yuborilgan event ID'larini yozib boradi; fail'dagi ID uchun xato qaytaradi.
type fakePub struct {
	mu   sync.Mutex
	got  []int64
	fail int64
}

var errDown = errors.New("yetkazish javob bermadi")

func (p *fakePub) Publish(_ context.Context, e events.Event) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e.ID == p.fail {
		return errDown
	}
	p.got = append(p.got, e.ID)
	return nil
}

// Yuborish va sent_at orasida relay oʻlsa (bu yerda: panic, transaction bekor), event yana yuboriladi: at-least-once.
func TestRelayAtLeastOnce(t *testing.T) {
	pool := pgtest.New(t)
	add(t, pool, 41, events.OrderCreated)
	pub := &fakePub{}
	crash := &outbox.Relay{Pool: pool, Pub: pub, Batch: 10, AfterPublish: func(events.Event) { panic("relay oʻldi") }}
	func() {
		defer func() { _ = recover() }()
		_, _ = crash.Once(context.Background())
	}()
	if got := unsent(t, pool); !slices.Equal(got, []int64{1}) {
		t.Fatalf("relay COMMIT'gacha oʻldi: yuborilmaganlar %v, kutilgan [1]", got)
	}
	r := &outbox.Relay{Pool: pool, Pub: pub, Batch: 10}
	if n, err := r.Once(context.Background()); n != 1 || err != nil {
		t.Fatalf("Once = %d, %v; kutilgan 1, nil", n, err)
	}
	if !slices.Equal(pub.got, []int64{1, 1}) {
		t.Fatalf("yuborilgan %v, kutilgan [1 1]: event ikki marta ketadi (at-least-once)", pub.got)
	}
	if got := unsent(t, pool); len(got) != 0 {
		t.Fatalf("yuborilmaganlar %v, kutilgan []", got)
	}
}

// Yuborish xato bersa: oldingilari belgilanadi, xato bergan va keyingilari outbox'da qoladi.
func TestRelayPublishError(t *testing.T) {
	pool := pgtest.New(t)
	for _, id := range []int64{41, 42, 43} {
		add(t, pool, id, events.OrderCreated)
	}
	pub := &fakePub{fail: 2}
	r := &outbox.Relay{Pool: pool, Pub: pub, Batch: 10}
	n, err := r.Once(context.Background())
	if n != 1 || !errors.Is(err, errDown) {
		t.Fatalf("Once = %d, %v; kutilgan 1, errDown", n, err)
	}
	if got := unsent(t, pool); !slices.Equal(got, []int64{2, 3}) {
		t.Fatalf("yuborilmaganlar %v, kutilgan [2 3]", got)
	}
}

func TestCleanup(t *testing.T) {
	pool := pgtest.New(t)
	for _, id := range []int64{41, 42, 43} {
		add(t, pool, id, events.OrderCreated)
	}
	ctx := context.Background()
	// 1: 8 kun oldin yuborilgan, 2: hozir yuborilgan, 3: yuborilmagan.
	if _, err := pool.Exec(ctx, `UPDATE outbox SET sent_at = CASE id WHEN 1 THEN now() - interval '8 days' ELSE now() END
		WHERE id IN (1, 2)`); err != nil {
		t.Fatal(err)
	}
	n, err := outbox.Cleanup(ctx, pool, 7*24*time.Hour)
	if err != nil || n != 1 {
		t.Fatalf("Cleanup = %d, %v; kutilgan 1, nil", n, err)
	}
	var left []int64
	rows, _ := pool.Query(ctx, "SELECT id FROM outbox ORDER BY id")
	left, err = pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil || !slices.Equal(left, []int64{2, 3}) {
		t.Fatalf("qolgan %v (%v), kutilgan [2 3]: yuborilmagan event hech qachon oʻchmaydi", left, err)
	}
}

// PlaceOrder: buyurtma va order.created bitta COMMIT'da; buyurtma bekor boʻlsa — event ham yoʻq.
func TestPlaceOrderEvent(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	st := store.New(pool)
	o, err := st.PlaceOrder(ctx, 2, nil, "Chilonzor", []store.OrderItem{{ProductID: 1, Quantity: 1}})
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	_, err = st.PlaceOrder(ctx, 2, nil, "", []store.OrderItem{{ProductID: 2, Quantity: 1000}}) // non: qoldiq 3
	var se *store.StockError
	if !errors.As(err, &se) {
		t.Fatalf("PlaceOrder(1000 non) = %v, kutilgan *StockError", err)
	}
	if err := st.UpdateNote(ctx, o.ID, 2, "Yunusobod"); err != nil {
		t.Fatalf("UpdateNote: %v", err)
	}
	rows, err := pool.Query(ctx, "SELECT order_id, type, payload FROM outbox ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	type ev struct {
		OrderID int64
		Type    string
		Payload map[string]any
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ev, error) {
		var e ev
		var p []byte
		err := r.Scan(&e.OrderID, &e.Type, &p)
		if err == nil {
			err = json.Unmarshal(p, &e.Payload)
		}
		return e, err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Type != events.OrderCreated || got[1].Type != events.OrderNoteChanged ||
		got[0].OrderID != o.ID || got[0].Payload["total"] != float64(o.Total) || got[1].Payload["note"] != "Yunusobod" {
		t.Fatalf("outbox: %+v; kutilgan: order.created (buyurtma %d, total %d), order.note_changed (Yunusobod); "+
			"bekor boʻlgan buyurtmaning event'i boʻlmasligi kerak", got, o.ID, o.Total)
	}
}
