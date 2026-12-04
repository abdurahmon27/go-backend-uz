package realtime

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/store"
)

func TestReplayFromActualOutbox(t *testing.T) {
	p := pgtest.New(t)
	s := store.New(p)
	source := Postgres{p}
	feed := NewFeed()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go feed.Run(ctx, source, 41)
	server := httptest.NewServer(Handler{Source: source, Feed: feed, OrderID: 41, UserID: 1})
	defer server.Close()
	if err := s.MarkPaid(ctx, 41, 3600000); err != nil {
		t.Fatal(err)
	}
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	var got []string
	consume := func(id, data string) error { got = append(got, id+":"+data); return nil }
	reqctx, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	last, err := ReadOne(reqctx, c, server.URL, "", consume)
	if err != nil {
		t.Fatal(err)
	}
	// ReadOne closes the actual HTTP/TCP body. The next event is committed OFFLINE.
	if err := s.DispatchOrder(ctx, 41, 1); err != nil {
		t.Fatal(err)
	}
	next, err := ReadOne(reqctx, c, server.URL, last, consume)
	if err != nil {
		t.Fatal(err)
	}
	if next == last || len(got) != 2 || !strings.Contains(got[0], "tolandi") || !strings.Contains(got[1], "yuborildi") {
		t.Fatalf("ikki holat ketma-ket kerak: %v", got)
	}
	// sent_at is relay delivery state, not the SSE cursor.
	if _, err := p.Exec(ctx, `UPDATE outbox SET sent_at=now()`); err != nil {
		t.Fatal(err)
	}
	replay, err := source.After(ctx, 41, 0)
	if err != nil || len(replay) != 2 {
		t.Fatalf("sent_atdan qat'i nazar replay kerak: %v %v", replay, err)
	}
	if err := source.Authorize(ctx, 41, 2); !errors.Is(err, store.ErrOrderNotFound) {
		t.Fatalf("begona buyurtma rad etilishi kerak: %v", err)
	}
	if err := source.ValidCursor(ctx, 42, replay[0].ID); !errors.Is(err, ErrCursor) {
		t.Fatalf("begona cursor rad etilishi kerak: %v", err)
	}
	if err := source.ValidCursor(ctx, 41, 999999); !errors.Is(err, ErrCursor) {
		t.Fatalf("noma'lum cursor rad etilishi kerak: %v", err)
	}
}

type observed struct {
	mu      sync.Mutex
	calls   int
	pending chan struct{}
}

func (o *observed) Authorize(context.Context, int64, int64) error   { return nil }
func (o *observed) ValidCursor(context.Context, int64, int64) error { return nil }
func (o *observed) After(ctx context.Context, _ int64, _ int64) ([]Event, error) {
	o.mu.Lock()
	o.calls++
	o.mu.Unlock()
	return nil, nil
}
func TestDisconnectEndsHandler(t *testing.T) {
	source := &observed{}
	done := make(chan struct{})
	h := Handler{Source: source, Feed: NewFeed(), OrderID: 41, UserID: 1}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { defer close(done); h.ServeHTTP(w, r) }))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", server.URL, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	res.Body.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("mijoz uzilganda handler tugashi kerak")
	}
}
func TestEchoAndOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(Echo))
	defer server.Close()
	// Actual WebSocket handshake, read/write and close are covered in ws_test.go.
	req, _ := http.NewRequest("GET", server.URL, nil)
	req.Header.Set("Origin", "https://begona.test")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusSwitchingProtocols {
		t.Fatal("begona Origin qabul qilinmasin")
	}
}
func TestFraming(t *testing.T) {
	rec := httptest.NewRecorder()
	if err := WriteEvent(rec, Event{ID: 3, Data: []byte(`{"status":"tolandi"}`)}); err != nil {
		t.Fatal(err)
	}
	want := "id: 3\nevent: order.status\ndata: {\"status\":\"tolandi\"}\n\n"
	if rec.Body.String() != want {
		t.Fatalf("SSE bo'sh qator bilan tugasin: %q", rec.Body.String())
	}
}
func TestHTTPRejectsBadCursor(t *testing.T) {
	server := httptest.NewServer(Handler{Source: EmptySource{}, Feed: NewFeed()})
	defer server.Close()
	for _, tc := range []struct {
		s    string
		want int
	}{{"-1", 400}, {"42", 409}} {
		req, _ := http.NewRequest("GET", server.URL, nil)
		req.Header.Set("Last-Event-ID", tc.s)
		client := &http.Client{Timeout: time.Second}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.want {
			t.Errorf("cursor %q: HTTP %d kerak, hozir %d", tc.s, tc.want, res.StatusCode)
		}
	}
}
func TestClientValidatesMIME(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "data: x\n\n") }))
	defer server.Close()
	_, err := ReadOne(context.Background(), http.DefaultClient, server.URL, "", func(string, string) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "Content-Type SSE emas") {
		t.Fatalf("noto'g'ri MIME rad etilsin: %v", err)
	}
}

// Observe the initial empty query before committing, so the notification path must wake an active waiter.
type queryObserved struct {
	Postgres
	once  sync.Once
	ready chan struct{}
}

func (s *queryObserved) After(ctx context.Context, orderID, after int64) ([]Event, error) {
	batch, err := s.Postgres.After(ctx, orderID, after)
	s.once.Do(func() { close(s.ready) })
	return batch, err
}
func TestActiveWaitAndMultipleBatches(t *testing.T) {
	p := pgtest.New(t)
	source := &queryObserved{Postgres: Postgres{p}, ready: make(chan struct{})}
	feed := NewFeed()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	go feed.Run(ctx, source, 41)
	server := httptest.NewServer(Handler{Source: source, Feed: feed, OrderID: 41, UserID: 1})
	defer server.Close()
	received := make(chan error, 1)
	go func() {
		_, err := ReadOne(ctx, http.DefaultClient, server.URL, "", func(_ string, data string) error {
			if !strings.Contains(data, "tolandi") {
				return fmt.Errorf("tolandi kutilgan: %s", data)
			}
			return nil
		})
		received <- err
	}()
	select {
	case <-source.ready:
	case <-ctx.Done():
		t.Fatal("boshlang'ich tarix so'rovi kelmadi")
	}
	if err := store.New(p).MarkPaid(ctx, 41, 3600000); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-received:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("kutayotgan klient yangi eventni olmadi")
	}
	// One response must continue after the 64-row page; no second client is needed.
	if _, err := p.Exec(ctx, `INSERT INTO outbox(order_id,type,payload)
 SELECT 41,'order.status','{"status":"test"}'::jsonb FROM generate_series(1,70)`); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", server.URL, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	scan := bufio.NewScanner(res.Body)
	n := 0
	for scan.Scan() {
		if strings.HasPrefix(scan.Text(), "id: ") {
			n++
		}
		if n == 71 {
			break
		}
	}
	if n != 71 {
		t.Fatalf("bitta javobda 71 event kelishi kerak, hozir %d; xato=%v", n, scan.Err())
	}
}
