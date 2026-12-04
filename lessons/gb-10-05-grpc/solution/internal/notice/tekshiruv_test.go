package notice

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/admission"
)

func TestDeadlineRetryAfter(t *testing.T) {
	client := New(1, time.Second)
	h := admission.New(1, 5*time.Millisecond).Wrap(client.Handler())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/notification-preview", nil))
	if rec.Code != 503 {
		t.Fatalf("deadline tugasa 503 boʻlsin, hozir %d", rec.Code)
	}
	if rec.Result().Header.Get("Retry-After") != "1" {
		t.Errorf("deadline javobida Retry-After: 1 boʻlishi kerak, hozir %q", rec.Result().Header.Get("Retry-After"))
	}
}

func TestClientCancellationAndReuse(t *testing.T) {
	client := New(1, time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := client.Preview(ctx); err != context.Canceled {
		t.Errorf("bekor qilingan ish toʻxtasin: %v", err)
	}
	if err := client.Preview(context.Background()); err != nil {
		t.Errorf("joy qaytsin: %v", err)
	}
}

func TestWaitingAndActiveCancellation(t *testing.T) {
	c := New(1, time.Hour)
	c.slots <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	err := c.Preview(ctx)
	cancel()
	if err != context.DeadlineExceeded {
		t.Errorf("band dependency navbatida bekor boʻlsin: %v", err)
	}
	if len(c.slots) != 1 {
		t.Error("kutayotgan bekor soʻrov boshqa ishning joyini olmasin")
	}
	<-c.slots
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Millisecond)
	err = c.Preview(ctx)
	cancel()
	if err != context.DeadlineExceeded || len(c.slots) != 0 {
		t.Errorf("ishlayotgan bekor soʻrov joyni qaytarsin: err=%v band=%d", err, len(c.slots))
	}
	c.delay = time.Millisecond
	if err := c.Preview(context.Background()); err != nil {
		t.Errorf("bekor qilishdan keyin qayta ishlasin: %v", err)
	}
}
