// Package realtime reads retained order.status events; sent_at belongs to the webhook relay.
package realtime

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	ID   int64
	Data []byte
}

var ErrCursor = errors.New("event ID shu buyurtmaga tegishli emas")

type Source interface {
	Authorize(context.Context, int64, int64) error
	After(context.Context, int64, int64) ([]Event, error)
	ValidCursor(context.Context, int64, int64) error
}
type Postgres struct{ Pool *pgxpool.Pool }

func (p Postgres) Authorize(ctx context.Context, orderID, userID int64) error {
	_, err := store.New(p.Pool).Order(ctx, orderID, userID)
	return err
}
func (p Postgres) ValidCursor(ctx context.Context, orderID, id int64) error {
	if id == 0 {
		return nil
	}
	var found bool
	err := p.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM outbox
 WHERE order_id=$1 AND id=$2 AND type='order.status')`, orderID, id).Scan(&found)
	if err != nil {
		return err
	}
	if !found {
		return ErrCursor
	}
	return nil
}
func (p Postgres) After(ctx context.Context, orderID, after int64) ([]Event, error) {
	rows, err := p.Pool.Query(ctx, `SELECT id, payload FROM outbox
 WHERE order_id=$1 AND type='order.status' AND id > $2
 ORDER BY id LIMIT 64`, orderID, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Data); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// Feed polls once for one order, regardless of the number of idle HTTP clients.
// Changed is acquired BEFORE After: a commit between the query and wait cannot be missed.
// A dropped notification only delays delivery; the outbox remains the replay source.
type Feed struct {
	mu      sync.Mutex
	changed chan struct{}
}

func NewFeed() *Feed                     { return &Feed{changed: make(chan struct{})} }
func (f *Feed) Changed() <-chan struct{} { f.mu.Lock(); defer f.mu.Unlock(); return f.changed }
func (f *Feed) wake() {
	f.mu.Lock()
	defer f.mu.Unlock()
	close(f.changed)
	f.changed = make(chan struct{})
}
func (f *Feed) Run(ctx context.Context, source Source, orderID int64) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	var after int64
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		batch, err := source.After(ctx, orderID, after)
		if err != nil {
			continue
		} // retry on next tick; handlers surface read errors by closing
		if len(batch) > 0 {
			after = batch[len(batch)-1].ID
			f.wake()
		}
	}
}
