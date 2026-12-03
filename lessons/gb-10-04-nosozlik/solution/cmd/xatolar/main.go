// xatolar — haqiqiy xatolarni yasab, retry.Retryable ularni qanday ajratishini koʻrsatadi (GB-9.02).
// Har qator: Retryable natijasi va xatoning oʻzi. Hammasi shu kompyuterda, localhost'da.
//
//	go run ./cmd/xatolar
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/sms"
	"github.com/abdurahmon27/bozor/internal/smsfake"
)

func main() {
	ctx := context.Background()
	msg := sms.Message{OrderID: 44, Text: "buyurtma qabul qilindi"}
	client := func(url string) *sms.Client {
		return &sms.Client{URL: url, HTTP: &http.Client{Timeout: 200 * time.Millisecond}}
	}
	show := func(err error) { fmt.Printf("%-5v  %v\n", retry.Retryable(err), err) }

	// 1. Hech kim tinglamayotgan port: ulanish rad etiladi (provayder ishga tushmagan yoki qayta ishga tushmoqda).
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	closed := "http://" + ln.Addr().String()
	ln.Close()
	show(client(closed).Send(ctx, msg))

	// 2. Provayder javob bermayapti: Client.Timeout tugaydi.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Second)
	}))
	defer slow.Close()
	show(client(slow.URL).Send(ctx, msg))

	// 3. Provayder yiqilgan: 503.
	fake := smsfake.New(10, 0)
	fake.SetDown(true)
	down := httptest.NewServer(fake)
	defer down.Close()
	show(client(down.URL).Send(ctx, msg))

	// 4. Provayderning rate limit'i: 429 va Retry-After (GB-6.07'dagi kabi).
	limited := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "2")
		http.Error(w, "juda koʻp soʻrov", http.StatusTooManyRequests)
	}))
	defer limited.Close()
	show(client(limited.URL).Send(ctx, msg))

	// 5. Soʻrovning oʻzi notoʻgʻri (matn boʻsh): 422. Qayta yuborish xuddi shu javobni oladi.
	up := httptest.NewServer(smsfake.New(10, 0))
	defer up.Close()
	show(client(up.URL).Send(ctx, sms.Message{OrderID: 44}))
}
