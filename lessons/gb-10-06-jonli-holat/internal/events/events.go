// Package events — bozor boshqa servislarga yuboradigan xabarlar (event) va ularni HTTP bilan yuboruvchi (GB-9.04).
//
// Event — «nima boʻldi» degan fakt: buyurtma yaratildi, manzili oʻzgardi. Uni qabul qiluvchi (bu kursda yetkazish
// servisi, cmd/yetkazish) bozorning bazasini koʻrmaydi: faqat shu xabarni oladi.
//
// Yetkazish kafolati at-least-once (relay, internal/outbox): bitta event ikki marta kelishi mumkin. Shuning uchun har
// event'ning ID'si bor (outbox.id) — qabul qiluvchi takrorni shu ID bilan taniydi (processed_events, cmd/yetkazish).
//
// GB-9.05: event — chiquvchi webhook. Publisher har soʻrovni shu endpoint'ning secret'i bilan imzolaydi
// (internal/webhook, Standard Webhooks): qabul qiluvchi xabar bozor'dan kelganini va oʻzgarmaganini tekshiradi.
package events

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/tracing"
	"github.com/abdurahmon27/bozor/internal/webhook"
)

// Event turlari.
const (
	OrderStatusChanged = "order.status"       // SSE: buyurtma holati almashdi (GB-10.06)
	OrderCreated       = "order.created"      // buyurtma yaratildi (store.PlaceOrder)
	OrderNoteChanged   = "order.note_changed" // yetkazish manzili oʻzgardi (store.UpdateNote)
)

// Event — bitta xabar. ID — outbox jadvalidagi id: bozor ichida takrorlanmaydi, qabul qiluvchi uni takrorni
// tanish uchun ishlatadi. 0 — ID yoʻq (faqat cmd/dualwrite'dagi outbox'siz sodda yoʻl).
type Event struct {
	ID      int64           `json:"id"`
	Type    string          `json:"type"`
	OrderID int64           `json:"order_id"`
	Payload json.RawMessage `json:"payload"` // turga qarab: Created yoki NoteChanged
}

// Created — order.created payload'i.
type Created struct {
	UserID int64  `json:"user_id"`
	Total  int64  `json:"total"` // tiyin
	Note   string `json:"note"`  // yetkazish manzili
}

// NoteChanged — order.note_changed payload'i.
type NoteChanged struct {
	Note string `json:"note"`
}

// ErrNoSecret — Publisher'da secret yoʻq: event imzosiz yuborilmaydi (GB-9.05).
var ErrNoSecret = errors.New("events: webhook secret yoʻq")

// Publisher — event'ni yetkazish servisiga POST bilan yuboradi. HTTP'da Timeout boʻlsin (GB-4.02, GB-9.02):
// javob bermayotgan qabul qiluvchi relay'ni cheksiz ushlab turmasin.
//
// GB-9.05: har endpoint'ning oʻz secret'i (Secrets): bitta qabul qiluvchidan secret sizsa, boshqalariga bozor nomidan
// xabar soxtalashtirib boʻlmaydi. Rotatsiya paytida ikkitasi — yangisi va eskisi: soʻrovda ikkala imzo boradi.
type Publisher struct {
	URL     string // masalan, http://127.0.0.1:8807/events
	HTTP    *http.Client
	Secrets [][]byte         // webhook.ParseSecrets; boʻsh — Publish ErrNoSecret qaytaradi
	Now     func() time.Time // nil — time.Now; testlar uchun
}

// Publish bitta event'ni yuboradi. 2xx — qabul qilindi; boshqa javob — *retry.StatusError (GB-9.02), tarmoq xatosi
// oʻzgarmay qaytadi. Xato qaytgani «yetib bormadi» degani emas: timeout'da qabul qiluvchi uni yozib ulgurgan
// boʻlishi mumkin (GB-9.02). Shuning uchun qayta yuborish — takror.
func (p *Publisher) Publish(ctx context.Context, e Event) error {
	if len(p.Secrets) == 0 {
		return ErrNoSecret // imzosiz event yuborilmaydi: qabul qiluvchi uni rad etadi (fail closed)
	}
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	req.Header.Set("Content-Type", "application/json")
	tracing.Attach(ctx, req.Header)
	// Imzo HAR urinishda yangidan: webhook-timestamp — shu urinishning vaqti (Standard Webhooks). webhook-id —
	// event ID: qayta urinishda oʻzgarmaydi, qabul qiluvchi takrorni shu bilan taniydi.
	webhook.SetHeaders(req.Header, p.Secrets,
		"evt_"+strconv.FormatInt(e.ID, 10), // webhook-id
		now(), body)                        // shu urinish vaqti
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16)) // tanani oxirigacha oʻqish: ulanish qayta ishlatiladi
	if resp.StatusCode/100 != 2 {
		return &retry.StatusError{Code: resp.StatusCode, RetryAfter: retry.ParseRetryAfter(resp.Header.Get("Retry-After"), now())}
	}
	return nil
}
