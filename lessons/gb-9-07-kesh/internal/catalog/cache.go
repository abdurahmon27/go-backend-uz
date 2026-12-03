// Package catalog: faqat ommaviy katalog kartasi uchun cache-aside.
package catalog

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/redis/go-redis/v9"
)

const MaxAge = 5 * time.Second
const Capacity = 128

// AllowedAge — biznes shartnomasi: boshqa oʻqishlar umuman keshga tushmaydi.
func AllowedAge(read string) time.Duration {
	if read == "catalog" {
		return MaxAge
	}
	return 0
}

// Backend: deadline yuklash BOSHLANGAN vaqtdan hisoblangan, SET vaqtidan emas.
type Backend interface {
	Get(context.Context, string) (store.Card, bool)
	Put(context.Context, string, store.Card, time.Time)
	Del(context.Context, string) error
}
type entry struct {
	card  store.Card
	until time.Time
}
type Memory struct {
	mu    sync.Mutex
	items map[string]entry
	now   func() time.Time
}

func NewMemory() *Memory { return &Memory{items: make(map[string]entry), now: time.Now} }
func (m *Memory) Get(_ context.Context, key string) (store.Card, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.items[key]
	if !ok || !m.now().Before(e.until) {
		delete(m.items, key)
		return store.Card{}, false
	}
	return e.card, true
}
func (m *Memory) Put(_ context.Context, key string, card store.Card, until time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.now().Before(until) {
		return
	}
	if _, exists := m.items[key]; !exists && len(m.items) >= Capacity {
		// Kichik namuna: birini chiqaramiz; LRU va fon goroutine kerak emas.
		for k := range m.items {
			delete(m.items, k)
			break
		}
	}
	m.items[key] = entry{card: card, until: until}
}
func (m *Memory) Del(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, key)
	return nil
}

// Redis — Memory'ning oʻrniga ishlaydi; ikkita qatlamni birga qoʻymaymiz.
// Prefix faqat ushbu xizmatga tegishli. Foydalanuvchi maʼlumoti bu turga sigʻmaydi.
type Redis struct {
	Client *redis.Client
	Prefix string
}

func (r Redis) Get(ctx context.Context, key string) (store.Card, bool) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	raw, err := r.Client.Get(ctx, r.Prefix+key).Bytes()
	var card store.Card
	if err != nil || json.Unmarshal(raw, &card) != nil {
		return store.Card{}, false
	}
	return card, true
}
func (r Redis) Put(ctx context.Context, key string, card store.Card, until time.Time) {
	raw, err := json.Marshal(card)
	if err != nil {
		return
	}
	// EX butun soniya oladi. Pastga yaxlitlash stale chegarani uzaytirmaydi.
	seconds := int64(time.Until(until) / time.Second)
	if seconds < 1 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	// Do: aniq SET ... EX. Kutubxonaning Duration yaxlitlashiga bogʻlanmaymiz.
	_ = r.Client.Do(ctx, "SET", r.Prefix+key, raw, "EX", seconds).Err()
}
func (r Redis) Del(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	return r.Client.Del(ctx, r.Prefix+key).Err()
}
