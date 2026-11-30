// GB-9.04: yetkazish servisi — takror event (bir xil ID) ikkinchi yetkazish yozuvini yaratmaydi (processed_events).
// Avval shu papkada: docker compose up -d --wait db. Bu faylni oʻzgartirmang.
package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/pgtest"
)

func TestDedup(t *testing.T) {
	for _, tc := range []struct {
		dedup bool
		want  int
	}{{true, 1}, {false, 2}} {
		pool := pgtest.New(t)
		ctx := context.Background()
		if err := createTables(ctx, pool); err != nil {
			t.Fatal(err)
		}
		c := &consumer{pool: pool, dedup: tc.dedup, out: io.Discard}
		payload, _ := json.Marshal(events.Created{UserID: 2, Note: "Chilonzor"})
		e := events.Event{ID: 7, Type: events.OrderCreated, OrderID: 43, Payload: payload}
		for range 2 {
			if _, err := c.handle(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM deliveries WHERE order_id = 43").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != tc.want {
			t.Errorf("dedup=%v: event 7 ikki marta keldi → %d yetkazish yozuvi, kutilgan %d", tc.dedup, n, tc.want)
		}
	}
}

// ID'siz event dedup yoqiq boʻlsa rad etiladi (422): uni takrordan ajratib boʻlmaydi.
func TestDedupNoID(t *testing.T) {
	c := &consumer{dedup: true, out: io.Discard}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(`{"id":0,"type":"order.created","order_id":44,"payload":{}}`))
	c.serveEvent(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("ID 0, dedup: status %d, kutilgan 422", rec.Code)
	}
}
