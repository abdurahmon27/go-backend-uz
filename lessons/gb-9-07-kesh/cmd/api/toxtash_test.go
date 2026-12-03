// GB-8.03: server timeout'lari. GB-8.03'ning vazifasi (waitBG) va TestReceiptOwned GB-9.01'da olib tashlandi:
// API endi chekni goroutine'da yubormaydi, chek — jobs jadvalidagi job (internal/jobs, cmd/worker).
package main

import (
	"testing"
	"time"
)

// Videodagi toʻrt timeout: hech biri nol emas (nol — cheksiz kutish).
func TestServerTimeouts(t *testing.T) {
	srv := newServer(":0", nil, quiet)
	for name, d := range map[string]time.Duration{
		"ReadHeaderTimeout": srv.ReadHeaderTimeout,
		"ReadTimeout":       srv.ReadTimeout,
		"WriteTimeout":      srv.WriteTimeout,
		"IdleTimeout":       srv.IdleTimeout,
	} {
		if d <= 0 {
			t.Errorf("%s = %v: nol — cheksiz kutish, musbat muddat kerak", name, d)
		}
	}
}
