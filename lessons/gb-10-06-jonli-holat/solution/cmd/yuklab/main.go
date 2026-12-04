// yuklab — bozorning mavjud notice + admission + metrics paketlari, ataylab toʻxtash bilan.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/abdurahmon27/bozor/internal/admission"
	"github.com/abdurahmon27/bozor/internal/metrics"
	"github.com/abdurahmon27/bozor/internal/notice"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	shed := flag.Bool("shed", false, "GB-9.08: sigʻim toʻlganda 503")
	flag.Parse()
	var mu sync.Mutex
	var from, until time.Time
	preview := notice.New(8, 5*time.Millisecond).Handler()
	stalled := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		end := until
		begin := from
		mu.Unlock()
		now := time.Now()
		if !begin.IsZero() && !now.Before(begin) && now.Before(end) {
			timer := time.NewTimer(time.Until(end))
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-r.Context().Done():
				return
			}
		}
		preview.ServeHTTP(w, r)
	})
	var handler http.Handler = stalled
	if *shed {
		handler = admission.New(4, 6*time.Second).Wrap(handler)
	}
	m := metrics.New(metrics.GoodBuckets)
	mux := http.NewServeMux()
	mux.Handle("GET /notification-preview", handler)
	measured := http.NewServeMux()
	measured.Handle("GET /notification-preview", m.Wrap(mux, mux))
	measured.HandleFunc("POST /arm", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		from = time.Now().Add(2 * time.Second)
		until = from.Add(1500 * time.Millisecond)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	measured.Handle("GET /metrics", m.Handler())
	measured.HandleFunc("GET /buckets", func(w http.ResponseWriter, r *http.Request) {
		family, err := m.Registry.Gather()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		// Aynan ushbu yugurish: process yangi, warmup metrics reset qilingan.
		counts := map[string]any{}
		for _, f := range family {
			if f.GetName() == "bozor_http_request_duration_seconds" {
				counts["histogram"] = f.Metric
			}
		}
		json.NewEncoder(w).Encode(counts)
	})
	measured.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		m.Duration.Reset()
		m.Requests.Reset()
		m.Errors.Reset()
		w.WriteHeader(204)
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	server := &http.Server{Handler: measured, ReadHeaderTimeout: time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: time.Second}
	fmt.Println("http://" + ln.Addr().String())
	shutdownDone := make(chan error, 1)
	go func() {
		bufio.NewScanner(os.Stdin).Scan()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		shutdownDone <- server.Shutdown(ctx)
	}()
	if err := server.Serve(ln); err != http.ErrServerClosed {
		panic(err)
	}
	if err := <-shutdownDone; err != nil {
		server.Close()
		panic(err)
	}
}
