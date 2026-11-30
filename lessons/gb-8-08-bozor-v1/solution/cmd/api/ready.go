package main

// GET /health (GB-8.06). Deploy'da yangi versiya saqlanadimi yoki rollback — shu javobga qarab hal boʻladi:
// compose healthcheck «/api health»ni ishga tushiradi, u esa shu konteynerdagi /health'ni soʻraydi (GB-8.04).
//
//	liveness   jarayon tirikmi? — javob bera olsa, ha (healthHandler: har doim «ok»)
//	readiness  soʻrovlarni bajara oladimi? — bazasiz bozor hech narsa bajarolmaydi: Postgres ham javob berishi kerak

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// pinger — bazaga ulanish bormi? *store.Store (va *pgxpool.Pool) shu metodga ega. Testlar oʻz pinger'ini beradi.
type pinger interface {
	Ping(ctx context.Context) error
}

// readyTimeout — /health bazani eng koʻp shuncha kutadi. Testlar uni qisqartiradi.
var readyTimeout = time.Second

// readyHandler — GET /health: readiness. Baza readyTimeout ichida javob bermasa — 503 Service Unavailable:
// compose healthcheck uni «sogʻlom emas» deb biladi, deploy esa rollback qiladi. Xatoning oʻzi log'ga, mijozga —
// umumiy matn (GB-6.02): ulanish xatosida foydalanuvchi nomi, host va port boʻladi.
func readyHandler(db pinger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			loggerFrom(r.Context()).Error("health: baza javob bermadi", "err", err)
			http.Error(w, "baza javob bermayapti", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok", version)
	})
}
