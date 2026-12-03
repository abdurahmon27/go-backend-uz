// GB-9.05: POST /webhooks/payments — imzo, vaqt oynasi, takror va jobs'ga yozish. Haqiqiy Postgres (pgtest).
package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/abdurahmon27/bozor/internal/webhook"
)

// Laboratoriya secret'lari (haqiqiy emas).
var (
	tolovNew = []byte("LAB-ONLY-fake-tolov-secret-new-02")
	tolovOld = []byte("LAB-ONLY-fake-tolov-secret-old-01")
)

const payBody = "{\n  \"type\": \"payment.succeeded\",\n  \"data\": {\"order_id\": 42, \"amount\": 6000000}\n}\n"

func payReq(body, id string, secrets [][]byte, at time.Time) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/webhooks/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	webhook.SetHeaders(req.Header, secrets, id, at, []byte(body))
	return req
}

func TestPaymentWebhook(t *testing.T) {
	pool := pgtest.New(t)
	// Rotatsiya: bozor ikkala secret'ni biladi (yangisi va eskisi).
	h := newHandler(store.New(pool), quiet, tolovNew, tolovOld)
	ctx := context.Background()
	jobsFor := func() int {
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM jobs WHERE kind = 'tolov'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	do := func(req *http.Request) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	now := time.Now()

	if c := do(payReq(payBody, "tolov_1", [][]byte{tolovNew}, now)); c != http.StatusAccepted {
		t.Fatalf("toʻgʻri imzo: %d, kutilgan 202", c)
	}
	if c := do(payReq(payBody, "tolov_1", [][]byte{tolovNew}, now)); c != http.StatusOK {
		t.Errorf("oʻsha webhook-id qayta: %d, kutilgan 200 (takror)", c)
	}
	if c := do(payReq(payBody, "tolov_2", [][]byte{tolovOld}, now)); c != http.StatusAccepted {
		t.Errorf("eski secret bilan (rotatsiya paytida): %d, kutilgan 202", c)
	}
	if n := jobsFor(); n != 2 {
		t.Errorf("tolov job'lari %d, kutilgan 2 (takror job yozmaydi)", n)
	}

	bad := map[string]*http.Request{
		"imzosiz":       httptest.NewRequest(http.MethodPost, "/webhooks/payments", strings.NewReader(payBody)),
		"begona secret": payReq(payBody, "tolov_3", [][]byte{[]byte("LAB-ONLY-fake-attacker-secret-09")}, now),
		"6 daqiqa eski": payReq(payBody, "tolov_4", [][]byte{tolovNew}, now.Add(-6*time.Minute)),
		"summa oʻzgargan": func() *http.Request {
			r := payReq(payBody, "tolov_5", [][]byte{tolovNew}, now)
			r.Body = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Replace(payBody, "6000000", "100", 1))).Body
			return r
		}(),
	}
	for name, req := range bad {
		if c := do(req); c != http.StatusBadRequest {
			t.Errorf("%s: %d, kutilgan 400", name, c)
		}
	}
	if n := jobsFor(); n != 2 {
		t.Errorf("rad etilgan soʻrovlardan keyin tolov job'lari %d, kutilgan 2", n)
	}
	var ids int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM processed_webhooks").Scan(&ids); err != nil || ids != 2 {
		t.Errorf("processed_webhooks: %d qator (%v), kutilgan 2", ids, err)
	}
}

// Secret qoʻyilmagan boʻlsa endpoint yopiq: imzoni hech narsa tasdiqlay olmaydi.
func TestPaymentWebhookNoSecret(t *testing.T) {
	h := newHandler(store.New(pgtest.New(t)), quiet)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, payReq(payBody, "tolov_1", [][]byte{tolovNew}, time.Now()))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("secret'siz server: %d, kutilgan 400", rec.Code)
	}
}
