// GB-9.01: worker'ning job turini tanlashi (Postgres'siz): go test ./cmd/worker. GB-9.02: chek SMS orqali.
package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/jobs"
	"github.com/abdurahmon27/bozor/internal/retry"
	"github.com/abdurahmon27/bozor/internal/sms"
	"github.com/abdurahmon27/bozor/internal/smsfake"
)

func TestHandle(t *testing.T) {
	var buf bytes.Buffer
	w := &worker{name: "A", log: slog.New(slog.NewJSONHandler(&buf, nil))}

	if err := w.handle(context.Background(), jobs.Job{ID: 1, Kind: "chek", Payload: []byte(`{"order_id": 42}`), Attempts: 1}); err != nil {
		t.Fatalf("chek: %v", err)
	}
	if s := buf.String(); !strings.Contains(s, `"msg":"chek yuborildi"`) || !strings.Contains(s, `"order_id":42`) {
		t.Errorf("chek'dan keyin log'da «chek yuborildi» va order_id 42 kutilgan: %s", s)
	}
	if err := w.handle(context.Background(), jobs.Job{ID: 2, Kind: "chek", Payload: []byte(`{"order_id": "qirq"}`)}); err == nil {
		t.Error("notoʻgʻri payload xato bermadi: job Fail boʻlishi kerak")
	}
	if err := w.handle(context.Background(), jobs.Job{ID: 3, Kind: "sms"}); err == nil {
		t.Error("nomaʼlum job turi xato bermadi")
	}
}

// GB-9.02: chek SMS provayderiga ketadi (soxta provayder, haqiqiy HTTP). Provayder yiqilgan boʻlsa — vaqtinchalik
// xato: job Fail boʻladi va keyinroq qaytadi (retry.Retryable = true).
func TestSendReceiptSMS(t *testing.T) {
	fake := smsfake.New(10, 0)
	srv := httptest.NewServer(fake)
	defer srv.Close()

	var buf bytes.Buffer
	w := &worker{name: "A", log: slog.New(slog.NewJSONHandler(&buf, nil)), policy: smsPolicy(),
		sms: &sms.Client{URL: srv.URL, HTTP: &http.Client{Timeout: time.Second}}}
	j := jobs.Job{ID: 1, Kind: "chek", Payload: []byte(`{"order_id": 42}`), Attempts: 1}

	if err := w.handle(context.Background(), j); err != nil {
		t.Fatalf("provayder ishlayapti, lekin chek xato berdi: %v", err)
	}
	if fake.Sent() != 1 || !strings.Contains(buf.String(), `"msg":"chek yuborildi"`) {
		t.Errorf("provayderga 1 SMS va log'da «chek yuborildi» kutilgan: %d SMS, log %s", fake.Sent(), buf.String())
	}

	fake.SetDown(true)
	fake.Reset()
	err := w.handle(context.Background(), j)
	if err == nil || !retry.Retryable(err) {
		t.Fatalf("provayder yiqilgan: handle = %v; kutilgan vaqtinchalik xato (503)", err)
	}
	if got := len(fake.Hits()); got == 0 {
		t.Fatal("provayderga soʻrov bormadi")
	}
	total := 0
	for _, h := range fake.Hits() {
		total += h
	}
	if total != 3 {
		t.Errorf("yiqilgan provayderga %d soʻrov; kutilgan 3 (smsPolicy: MaxAttempts 3)", total)
	}
}
