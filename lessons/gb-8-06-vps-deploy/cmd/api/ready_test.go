// GB-8.06 vazifasining tekshiruvi (TASK.md): GET /health — readiness (baza ham javob beryaptimi).
// Postgres va Docker kerak emas:
//
//	go test ./cmd/api -run Ready
//
// Bu faylni oʻzgartirmang.
package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pingFunc — testdagi soxta baza: Ping shu funksiyani chaqiradi.
type pingFunc func(ctx context.Context) error

func (f pingFunc) Ping(ctx context.Context) error { return f(ctx) }

func getHealth(t *testing.T, h http.Handler) (*httptest.ResponseRecorder, time.Duration) {
	t.Helper()
	rec := httptest.NewRecorder()
	start := time.Now()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	return rec, time.Since(start)
}

// 1-qadam: baza javob beradi → 200 va «ok <versiya>», avvalgidek.
func TestReadyOK(t *testing.T) {
	rec, _ := getHealth(t, readyHandler(pingFunc(func(context.Context) error { return nil })))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "ok "+version {
		t.Fatalf("baza ishlayapti: kutilgan 200 «ok %s», hozir %d «%s» (TASK.md, 1-qadam)",
			version, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}

// 1-qadam: baza xato beradi → 503, «ok» emas. Xatoning matni mijozga chiqmaydi.
func TestReadyDBDown(t *testing.T) {
	secret := errors.New(`failed to connect to user=bozor_app: parol-123`)
	rec, _ := getHealth(t, readyHandler(pingFunc(func(context.Context) error { return secret })))
	body := rec.Body.String()
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("baza ishlamayapti, /health esa %d «%s» qaytardi: kutilgan 503 Service Unavailable — "+
			"deploy buzuq versiyani sogʻlom deb oʻylamasin (TASK.md, 1-qadam)", rec.Code, strings.TrimSpace(body))
	}
	if strings.Contains(body, "ok") || strings.Contains(body, "parol-123") {
		t.Fatalf("503 javobda «%s»: unda «ok» ham, baza xatosining matni ham boʻlmasin (TASK.md, 1-qadam)", strings.TrimSpace(body))
	}
}

// 2-qadam: osilib qolgan baza /health'ni ham osiltirmasin: readyTimeout'dan keyin 503.
func TestReadyTimeout(t *testing.T) {
	old := readyTimeout
	readyTimeout = 200 * time.Millisecond
	defer func() { readyTimeout = old }()
	hang := pingFunc(func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
			return nil
		}
	})
	rec, took := getHealth(t, readyHandler(hang))
	if took > time.Second || rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("baza javob bermayapti: /health %v kutdi va %d qaytardi; kutilgan readyTimeout (200ms) atrofida 503 — "+
			"Ping'ga context.WithTimeout(r.Context(), readyTimeout) bering (TASK.md, 2-qadam)", took.Round(time.Millisecond), rec.Code)
	}
}

// newMux'dagi GET /health haqiqiy bazaga qaraydi. Pool hech qayerga ulanmaydi (port 1 yopiq): 503.
func TestReadyMux(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://bozor_app:x@127.0.0.1:1/bozor?connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var bg sync.WaitGroup
	rec, _ := getHealth(t, newMux(store.New(pool), &bg))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("newMux: baza yoʻq, GET /health esa %d «%s»: kutilgan 503 (newMux readyHandler(st)ni ishlatadi; TASK.md, 1-qadam)",
			rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
