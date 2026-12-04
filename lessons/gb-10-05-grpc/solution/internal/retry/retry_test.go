// GB-9.02: retry paketining testlari (Postgres kerak emas): go test ./internal/retry
package retry_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/retry"
)

// Haqiqiy tarmoq xatolari: yopiq port va javob bermayotgan server.
func realErrors(t *testing.T) (refused, timeout error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	_, refused = http.Get("http://" + addr)

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	t.Cleanup(slow.Close)
	_, timeout = (&http.Client{Timeout: 50 * time.Millisecond}).Get(slow.URL)
	return refused, timeout
}

func TestRetryable(t *testing.T) {
	refused, timeout := realErrors(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"connection refused", refused, true},
		{"Client.Timeout", timeout, true},
		{"429", &retry.StatusError{Code: 429, RetryAfter: time.Second}, true},
		{"408", &retry.StatusError{Code: 408}, true},
		{"500", &retry.StatusError{Code: 500}, true},
		{"501", &retry.StatusError{Code: 501}, false},
		{"503", &retry.StatusError{Code: 503}, true},
		{"503 oʻralgan", fmt.Errorf("chek SMS: %w", &retry.StatusError{Code: 503}), true},
		{"400", &retry.StatusError{Code: 400}, false},
		{"422", &retry.StatusError{Code: 422}, false},
		{"404", &retry.StatusError{Code: 404}, false},
		{"context.Canceled", ctx.Err(), false},
		{"oddiy xato", errors.New("payload notoʻgʻri"), false},
	}
	for _, c := range cases {
		if got := retry.Retryable(c.err); got != c.want {
			t.Errorf("Retryable(%s: %v) = %v; kutilgan %v", c.name, c.err, got, c.want)
		}
	}
}

func TestBackoff(t *testing.T) {
	const base, limit = 100 * time.Millisecond, 2 * time.Second
	for attempt, window := range []time.Duration{100, 200, 400, 800, 1600, 2000, 2000} {
		window *= time.Millisecond
		var sum time.Duration
		const n = 2000
		for range n {
			d := retry.Backoff(attempt, base, limit)
			if d < 0 || d >= window {
				t.Fatalf("Backoff(%d) = %v; kutilgan [0, %v)", attempt, d, window)
			}
			sum += d
		}
		if mean := sum / n; mean < window*4/10 || mean > window*6/10 {
			t.Errorf("Backoff(%d): oʻrtacha %v; full jitter'da oyna (%v) yarmiga yaqin kutiladi", attempt, mean, window)
		}
	}
	if d := retry.Backoff(200, base, limit); d >= limit {
		t.Errorf("Backoff(200) = %v; limit %v'dan oshmasligi kerak", d, limit)
	}
	if d := retry.Backoff(3, 0, 0); d != 0 {
		t.Errorf("Backoff(3, 0, 0) = %v; oyna 0 — kutish 0 (panic emas)", d)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	cases := map[string]time.Duration{
		"":                              0,
		"2":                             2 * time.Second,
		"-1":                            0,
		"99999999999":                   24 * time.Hour,
		"abc":                           0,
		"Mon, 30 Nov 2026 12:00:30 GMT": 30 * time.Second,
		"Mon, 30 Nov 2026 11:00:00 GMT": 0,
	}
	for v, want := range cases {
		if got := retry.ParseRetryAfter(v, now); got != want {
			t.Errorf("ParseRetryAfter(%q) = %v; kutilgan %v", v, got, want)
		}
	}
}

// fails — birinchi n chaqiruvda err qaytaradi, keyin nil.
func fails(n int, err error, calls *int) func(context.Context) error {
	return func(context.Context) error {
		*calls++
		if *calls <= n {
			return err
		}
		return nil
	}
}

func TestDo(t *testing.T) {
	ctx := context.Background()
	p := retry.Policy{MaxAttempts: 4, Base: time.Millisecond, Max: 10 * time.Millisecond}
	unavailable := &retry.StatusError{Code: 503}

	var calls int
	if err := p.Do(ctx, fails(3, unavailable, &calls)); err != nil || calls != 4 {
		t.Errorf("3 marta 503, keyin muvaffaqiyat: Do = %v, %d chaqiruv; kutilgan nil, 4", err, calls)
	}
	calls = 0
	if err := p.Do(ctx, fails(10, unavailable, &calls)); !errors.Is(err, unavailable) || calls != 4 {
		t.Errorf("har doim 503: Do = %v, %d chaqiruv; kutilgan oxirgi xato va MaxAttempts (4)", err, calls)
	}
	calls = 0
	invalid := &retry.StatusError{Code: 422}
	if err := p.Do(ctx, fails(10, invalid, &calls)); !errors.Is(err, invalid) || calls != 1 {
		t.Errorf("422: Do = %v, %d chaqiruv; kutilgan darhol qaytish, 1", err, calls)
	}

	// Retry-After backoff'dan uzun: kamida shuncha kutiladi.
	calls = 0
	start := time.Now()
	err := p.Do(ctx, fails(1, &retry.StatusError{Code: 429, RetryAfter: 80 * time.Millisecond}, &calls))
	if err != nil || time.Since(start) < 80*time.Millisecond {
		t.Errorf("429 Retry-After 80ms: Do = %v, %v oʻtdi; kutilgan nil va kamida 80ms", err, time.Since(start))
	}

	// Umumiy muddat: kutish muddatdan oshsa, Do uxlamaydi — darhol oxirgi xatoni qaytaradi.
	slow := retry.Policy{MaxAttempts: 5, Base: time.Second, Max: time.Second,
		Wait: func(int) time.Duration { return time.Second }}
	dctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	calls = 0
	start = time.Now()
	err = slow.Do(dctx, fails(10, unavailable, &calls))
	if !errors.Is(err, unavailable) || time.Since(start) > 500*time.Millisecond || calls != 1 {
		t.Errorf("muddat 100ms, kutish 1s: Do = %v, %d chaqiruv, %v; kutilgan darhol (1 chaqiruv)", err, calls, time.Since(start))
	}
}

func TestBudget(t *testing.T) {
	b := retry.NewBudget(2, 0.5)
	p := retry.Policy{MaxAttempts: 10, Base: time.Millisecond, Max: time.Millisecond, Budget: b}
	var calls int
	err := p.Do(context.Background(), fails(100, &retry.StatusError{Code: 503}, &calls))
	if !errors.Is(err, retry.ErrBudget) || calls != 3 {
		t.Errorf("budget 2 token: Do = %v, %d chaqiruv; kutilgan ErrBudget va 3 (1 + 2 retry)", err, calls)
	}
	if !retry.Retryable(err) {
		t.Error("budget tugagani xatoning turini oʻzgartirmaydi: 503 baribir vaqtinchalik (job keyinroq qaytadi)")
	}
	b.Deposit()
	b.Deposit() // 2 × 0.5 = 1 token
	if !b.Withdraw() || b.Withdraw() {
		t.Error("ikki muvaffaqiyat × 0.5 = bitta retry boʻlishi kerak")
	}
}

// GB-9.05: TransientError — chaqiruvchi vaqtinchalik deb belgilagan xato; oʻralgan holda ham taniladi.
func TestTransientError(t *testing.T) {
	base := errors.New("baza: ulanish uzildi")
	if retry.Retryable(base) {
		t.Fatal("oddiy xato Retryable boʻlmasligi kerak")
	}
	if err := fmt.Errorf("tolov: %w", &retry.TransientError{Err: base}); !retry.Retryable(err) || !errors.Is(err, base) {
		t.Errorf("TransientError: Retryable %v, errors.Is %v; kutilgan true, true", retry.Retryable(err), errors.Is(err, base))
	}
}
