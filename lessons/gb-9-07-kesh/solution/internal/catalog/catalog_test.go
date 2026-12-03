package catalog

import (
	"context"
	"fmt"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/redis/go-redis/v9"
	"sync"
	"testing"
	"time"
)

func TestStalePolicy(t *testing.T) {
	for read, want := range map[string]time.Duration{"catalog": 5 * time.Second, "stock": 0, "order": 0, "user": 0} {
		if got := AllowedAge(read); got != want {
			t.Errorf("%s oʻqishi uchun eskilik chegarasi %v boʻlishi kerak, hozir %v", read, want, got)
		}
	}
}
func TestMemoryBoundAndExpiry(t *testing.T) {
	m := NewMemory()
	now := time.Now()
	m.now = func() time.Time { return now }
	ctx := context.Background()
	for i := 0; i < Capacity+20; i++ {
		m.Put(ctx, fmt.Sprint(i), store.Card{ID: int64(i)}, now.Add(MaxAge))
	}
	if len(m.items) > Capacity {
		t.Fatal("kesh 128 yozuvdan oshmasligi kerak")
	}
	m.Put(ctx, "expiry", store.Card{ID: 1}, now.Add(MaxAge))
	now = now.Add(MaxAge)
	if _, ok := m.Get(ctx, "expiry"); ok {
		t.Fatal("besh soniyadan keyin eski karta qaytmasligi kerak")
	}
}
func TestChangePriceInvalidates(t *testing.T) {
	ctx := context.Background()
	st := store.New(pgtest.New(t))
	m := NewMemory()
	s := &Service{Repo: st, Cache: m}
	card, err := s.Get(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	price := card.Price + 100
	if err := s.ChangePrice(ctx, 1, price); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Price != price {
		t.Errorf("narx commit boʻlgach kesh oʻchirilsin: %d tiyin kutilgan, hozir %d; ChangePrice ichida Invalidate chaqiring", price, got.Price)
	}
}
func TestRedisBackend(t *testing.T) {
	ctx := context.Background()
	c := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6397", ContextTimeoutEnabled: true, MaxRetries: -1})
	defer c.Close()
	if err := c.Ping(ctx).Err(); err != nil {
		t.Fatalf("Redis yoʻq: avval docker compose up -d --wait db redis: %v", err)
	}
	r := Redis{Client: c, Prefix: fmt.Sprintf("gb907:test:%d:", time.Now().UnixNano())}
	defer r.Del(ctx, "one")
	r.Put(ctx, "one", store.Card{ID: 1, Name: "oʻrik", Price: 1200000}, time.Now().Add(MaxAge))
	card, ok := r.Get(ctx, "one")
	if !ok || card.Name != "oʻrik" {
		t.Fatal("Redis kartani UTF-8 bilan qaytarishi kerak")
	}
	ttl, err := c.TTL(ctx, r.Prefix+"one").Result()
	if err != nil || ttl <= 0 || ttl > MaxAge {
		t.Fatalf("Redis TTL musbat va besh soniyadan oshmasin: %v %v", ttl, err)
	}
	if err := r.Del(ctx, "one"); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Get(ctx, "one"); ok {
		t.Fatal("DEL dan keyin karta boʻlmasin")
	}
}

// Deterministik jadval: SELECT eski → UPDATE + DEL → eski PUT.
func TestLateFillIsStillPossible(t *testing.T) {
	ctx := context.Background()
	st := store.New(pgtest.New(t))
	m := NewMemory()
	s := &Service{Repo: st, Cache: m}
	old, err := st.Card(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	until := time.Now().Add(MaxAge)
	if err := s.ChangePrice(ctx, 1, old.Price+100); err != nil {
		t.Fatal(err)
	}
	m.Put(ctx, Key(1), old, until)
	got, _ := s.Get(ctx, 1)
	if got.Price != old.Price {
		t.Fatal("tajriba eski PUT poygasini aynan takrorlashi kerak")
	}
	m.now = func() time.Time { return until }
	got, err = s.Get(ctx, 1)
	if err != nil || got.Price != old.Price+100 {
		t.Fatalf("TTL eski kartani cheklashi kerak: %v %v", got, err)
	}
}

// Bitta kalit bir xil vaqtda yuklanganda yagona DB ishi: bekor boʻlgan kutuvchi boshqalarni toʻxtatmaydi.
type blockingRepo struct {
	Repository
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (r *blockingRepo) Card(ctx context.Context, id int64) (store.Card, error) {
	r.once.Do(func() { close(r.started) })
	select {
	case <-r.release:
		return store.Card{ID: id}, nil
	case <-ctx.Done():
		return store.Card{}, ctx.Err()
	}
}
func TestCanceledWaiter(t *testing.T) {
	r := &blockingRepo{started: make(chan struct{}), release: make(chan struct{})}
	s := &Service{Repo: r, Cache: NewMemory()}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := s.Get(ctx, 1); done <- err }()
	<-r.started
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatalf("bekor boʻlgan kutuvchi qaytsin: %v", err)
	}
	close(r.release)
	if _, err := s.Get(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}
