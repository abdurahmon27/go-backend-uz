// GB-9.04: yetkazish servisi — takror event (bir xil ID) ikkinchi yetkazish yozuvini yaratmaydi (processed_events).
// GB-9.05: imzosiz yoki begona secret bilan imzolangan event — 400.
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
	"time"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/webhook"
)

// Laboratoriya secret'i (haqiqiy emas).
var labSecret = []byte("LAB-ONLY-fake-yetkazish-test-01")

// signedReq — bozor relay'i yuboradigandek imzolangan POST /events.
func signedReq(body, id string, secrets [][]byte, at time.Time) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	webhook.SetHeaders(req.Header, secrets, id, at, []byte(body))
	return req
}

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
	c := &consumer{dedup: true, out: io.Discard, secrets: [][]byte{labSecret}}
	rec := httptest.NewRecorder()
	req := signedReq(`{"id":0,"type":"order.created","order_id":44,"payload":{}}`, "evt_0", [][]byte{labSecret}, time.Now())
	c.serveEvent(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("ID 0, dedup: status %d, kutilgan 422", rec.Code)
	}
}

// GB-9.05: imzo tekshiruvi bazagacha yetmaydi — pool kerak emas (nil): rad etilgan soʻrov hech narsa yozmaydi.
func TestSignatureRequired(t *testing.T) {
	c := &consumer{dedup: true, out: io.Discard, secrets: [][]byte{labSecret}}
	body := `{"id":5,"type":"order.created","order_id":44,"payload":{"note":"soxta manzil"}}`
	for name, req := range map[string]*http.Request{
		"imzosiz":           httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body)),
		"begona secret":     signedReq(body, "evt_5", [][]byte{[]byte("LAB-ONLY-fake-other-secret-0099")}, time.Now()),
		"10 daqiqa eski":    signedReq(body, "evt_5", [][]byte{labSecret}, time.Now().Add(-10*time.Minute)),
		"boshqa webhook-id": signedReq(body, "evt_6", [][]byte{labSecret}, time.Now()),
	} {
		rec := httptest.NewRecorder()
		c.serveEvent(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, kutilgan 400", name, rec.Code)
		}
	}
}
