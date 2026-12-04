// metrikalab: faqat loopback, bazasiz. Bozor middleware va GB-9.08 admission shu yerda oʻlchanadi.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/abdurahmon27/bozor/internal/admission"
	"github.com/abdurahmon27/bozor/internal/metrics"
	"github.com/abdurahmon27/bozor/internal/notice"
)

func main() {
	mode := flag.String("usul", "yaxshi", "yaxshi, yomon yoki xom")
	flag.Parse()
	if *mode != "yaxshi" && *mode != "yomon" && *mode != "xom" {
		panic("usul notoʻgʻri")
	}
	buckets := metrics.GoodBuckets
	if *mode == "yomon" {
		buckets = []float64{.001, 1}
	}
	m := metrics.New(buckets)
	mux := http.NewServeMux()
	var n atomic.Uint64
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	mux.HandleFunc("GET /delay", func(w http.ResponseWriter, r *http.Request) {
		d := 20 * time.Millisecond
		if n.Add(1)%10 == 0 {
			d = 80 * time.Millisecond
		}
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-timer.C:
			w.WriteHeader(204)
		case <-r.Context().Done():
			return
		}
	})
	mux.Handle("GET /notification-preview", admission.New(8, 250*time.Millisecond).Wrap(notice.New(8, 80*time.Millisecond).Handler()))
	h := m.Wrap(mux, mux)
	if *mode == "xom" {
		h = m.WrapRoute(func(r *http.Request) string { return r.URL.Path }, mux)
	}
	internal := http.NewServeMux()
	internal.Handle("GET /metrics", m.Handler())
	apiLn, err := net.Listen("tcp", "127.0.0.1:18874")
	if err != nil {
		panic(err)
	}
	monLn, err := net.Listen("tcp", "127.0.0.1:19074")
	if err != nil {
		apiLn.Close()
		panic(err)
	}
	api := &http.Server{Handler: h, ReadHeaderTimeout: time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: time.Second}
	mon := &http.Server{Handler: internal, ReadHeaderTimeout: time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: time.Second}
	defer api.Close()
	defer mon.Close()
	errc := make(chan error, 2)
	go func() { errc <- api.Serve(apiLn) }()
	go func() { errc <- mon.Serve(monLn) }()
	fmt.Println("api=127.0.0.1:18874 metrics=127.0.0.1:19074")
	done := make(chan struct{})
	go func() { bufio.NewScanner(os.Stdin).Scan(); close(done) }()
	select {
	case err := <-errc:
		panic(err)
	case <-done:
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	api.Shutdown(ctx)
	mon.Shutdown(ctx)
}
