// Package notice — bildirishnoma matnini tayyorlashning boshqariladigan simulyatsiyasi.
// Haqiqiy xabar yubormaydi, buyurtma yaratmaydi, tashqi xizmatga ulanmaydi.
package notice

import (
	"context"
	"net/http"
	"runtime"
	"time"
)

type Client struct {
	slots chan struct{}
	delay time.Duration
}

func New(capacity int, delay time.Duration) *Client {
	if capacity < 1 || delay <= 0 {
		panic("sigʻim va kechikish musbat boʻlsin")
	}
	return &Client{slots: make(chan struct{}, capacity), delay: delay}
}

func (c *Client) Preview(ctx context.Context) error {
	// Ataylab real ish hajmi: admission'dan keyin ajratiladigan 128 KiB payload.
	payload := make([]byte, 128*1024)
	for i := range payload {
		payload[i] = byte(i)
	}
	defer func() { runtime.KeepAlive(payload) }()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	timer := time.NewTimer(c.delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Client) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := c.Preview(r.Context()); err != nil {
			// Vaqtinchalik dependency xatosi: mijoz qayta urinishdan oldin kutsin.
			w.Header().Set("Retry-After", "1")
			http.Error(w, "dependency muddati tugadi", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
