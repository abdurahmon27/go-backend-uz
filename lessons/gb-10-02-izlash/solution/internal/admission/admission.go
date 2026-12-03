// Package admission cheklangan parallel ish: joy yoʻq boʻlsa kutmasdan 503.
package admission

import (
	"context"
	"net/http"
	"time"
)

type Gate struct {
	slots   chan struct{}
	timeout time.Duration
	reject  http.Handler
}

// reject — ixtiyoriy API format adapteri; konstruktor faqat bitta handler oladi.
func New(limit int, timeout time.Duration, reject ...http.Handler) *Gate {
	if limit < 1 || timeout <= 0 {
		panic("sigʻim va muddat musbat boʻlsin")
	}
	if len(reject) > 1 {
		panic("bitta rad handler kerak")
	}
	g := &Gate{slots: make(chan struct{}, limit), timeout: timeout}
	if len(reject) == 1 {
		g.reject = reject[0]
	}
	return g
}

// Wrap ichida goroutine ochilmaydi. next context bekor boʻlishini hurmat qilishi shart.
// Bu limit — bitta jarayondagi expensive ishlar; TCP ulanishlari sonining limiti emas.
func (g *Gate) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case g.slots <- struct{}{}:
			defer func() { <-g.slots }()
		default:
			if g.reject != nil {
				g.reject.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Retry-After", "1")
			http.Error(w, "sigʻim toʻldi", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), g.timeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
