// bosim — retry storm'ni oʻlchash (GB-9.02). Bitta jarayonda soxta SMS provayderi (internal/smsfake, haqiqiy
// HTTP server, localhost) va n ta mijoz: hammasi bir lahzada bittadan SMS yuboradi (masalan, uzilishdan keyin
// navbatda yigʻilgan cheklar) va xato boʻlsa retry.Policy bilan qayta urinadi. Provayder har 100 ms ichida
// nechta soʻrov kelganini sanaydi.
//
//	go run ./cmd/bosim -jitter=false -budget=false     # exponential backoff, jitter'siz: toʻlqinlar
//	go run ./cmd/bosim                                 # full jitter + retry budget
//	go run ./cmd/bosim -yiqilgan -budget=false         # provayder butunlay yiqilgan: retry'lar foydasiz yuk
//	go run ./cmd/bosim -gist                           # qoʻshimcha: har 100 ms dagi soʻrovlar («ms son» qatorlari)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/sms"
	"github.com/abdurahmon27/bozor/internal/smsfake"
)

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("bosim", flag.ContinueOnError)
	n := fs.Int("n", 200, "mijozlar soni: har biri bitta SMS yuboradi, hammasi bir lahzada")
	capacity := fs.Int("sigim", 10, "provayder bir vaqtda nechta soʻrovni bajaradi (qolganiga darhol 503)")
	work := fs.Duration("ish", 50*time.Millisecond, "provayderda bitta SMS qancha vaqt oladi")
	jitter := fs.Bool("jitter", true, "full jitter (false: jitter'siz exponential backoff)")
	budget := fs.Bool("budget", true, "retry budget: 10 token, har muvaffaqiyat 0.1 qaytaradi")
	down := fs.Bool("yiqilgan", false, "provayder butunlay yiqilgan: hamma soʻrovga 503")
	gist := fs.Bool("gist", false, "har 100 ms dagi soʻrovlar sonini ham chiqarish («ms son»)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	fake := smsfake.New(*capacity, *work)
	fake.SetDown(*down)
	srv := httptest.NewServer(fake)
	defer srv.Close()

	transport := &http.Transport{MaxIdleConnsPerHost: *n} // har mijozga oʻz ulanishi: TCP ochish oʻlchovga aralashmasin
	defer transport.CloseIdleConnections()
	client := &sms.Client{
		URL: srv.URL,
		HTTP: &http.Client{
			Timeout:   2 * time.Second,
			Transport: transport,
		},
	}
	policy := retry.Policy{MaxAttempts: 5, Base: 500 * time.Millisecond, Max: 4 * time.Second}
	if !*jitter { // xato yondashuv, faqat oʻlchov uchun: oynaning oʻzi kutiladi, hamma mijoz bir xil
		policy.Wait = func(attempt int) time.Duration { return retry.Window(attempt, policy.Base, policy.Max) }
	}
	if *budget {
		policy.Budget = retry.NewBudget(10, 0.1)
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		ok, gave int
		last     time.Duration
	)
	begin := make(chan struct{})
	fake.Reset()
	start := time.Now()
	for i := range *n {
		wg.Go(func() {
			<-begin // hamma mijoz bir lahzada boshlaydi
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			err := policy.Do(ctx, func(ctx context.Context) error {
				return client.Send(ctx, sms.Message{OrderID: int64(i + 1), Text: "buyurtma qabul qilindi"})
			})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ok++
			} else {
				gave++
			}
			last = max(last, time.Since(start))
		})
	}
	close(begin)
	wg.Wait()

	hits := append(fake.Hits(), 0, 0) // kamida ikki oraliq: boshi va keyingisi
	total := 0
	for _, h := range hits {
		total += h
	}
	fmt.Printf("soʻrovlar: %d · yetkazildi: %d · voz kechdi: %d · oxirgisi: %.1f s\n", total, ok, gave, last.Seconds())
	fmt.Printf("100 ms ichida: boshida %d, keyin eng koʻp %d\n", hits[0], slices.Max(hits[1:]))
	hits = hits[:len(hits)-2]
	if *gist {
		for i, h := range hits {
			fmt.Println(i*int(smsfake.Bucket/time.Millisecond), h)
		}
	}
	return nil
}
