// bosimlab — faqat loopback'da ishlaydigan, bazasiz backpressure laboratoriyasi.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/abdurahmon27/bozor/internal/admission"
	"github.com/abdurahmon27/bozor/internal/notice"
)

func main() {
	mode := flag.String("usul", "chegara", "cheksiz, kutish yoki chegara")
	flag.Parse()
	h := notice.New(8, 80*time.Millisecond).Handler()
	switch *mode {
	case "chegara":
		h = admission.New(8, 250*time.Millisecond).Wrap(h)
	case "cheksiz":
		h = admission.New(100000, 12*time.Second).Wrap(h)
	case "kutish":
		next := h
		slots := make(chan struct{}, 8)
		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			slots <- struct{}{} // XATO: admission cheksiz kutadi, deadline undan KEYIN.
			defer func() { <-slots }()
			ctx, cancel := context.WithTimeout(r.Context(), 250*time.Millisecond)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	default:
		fmt.Fprintln(os.Stderr, "usul notoʻgʻri")
		os.Exit(1)
	}
	var peakG, peakRSS atomic.Int64
	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				g, rss := int64(runtime.NumGoroutine()), readRSS()
				if g > peakG.Load() {
					peakG.Store(g)
				}
				if rss > peakRSS.Load() {
					peakRSS.Store(rss)
				}
			}
		}
	}()
	defer close(stop)
	mux := http.NewServeMux()
	mux.Handle("GET /notification-preview", h)
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]int64{"goroutine": peakG.Load(), "rss": peakRSS.Load()})
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: time.Second}
	fmt.Println("http://" + ln.Addr().String())
	// Parent stdin yopilganda graceful cleanup; tashqarida ochiq monitoring route yoʻq.
	go func() {
		bufio.NewScanner(os.Stdin).Scan()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		panic(err)
	}
}
func readRSS() int64 {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			v, _ := strconv.ParseInt(strings.Fields(line)[1], 10, 64)
			return v * 1024
		}
	}
	panic("VmRSS topilmadi")
}
