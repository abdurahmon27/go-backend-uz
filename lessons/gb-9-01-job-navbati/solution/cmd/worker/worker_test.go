// GB-9.01: worker'ning job turini tanlashi (Postgres'siz): go test ./cmd/worker
package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/abdurahmon27/bozor/internal/jobs"
)

func TestHandle(t *testing.T) {
	var buf bytes.Buffer
	w := &worker{name: "A", log: slog.New(slog.NewJSONHandler(&buf, nil))}

	if err := w.handle(jobs.Job{ID: 1, Kind: "chek", Payload: []byte(`{"order_id": 42}`), Attempts: 1}); err != nil {
		t.Fatalf("chek: %v", err)
	}
	if s := buf.String(); !strings.Contains(s, `"msg":"chek yuborildi"`) || !strings.Contains(s, `"order_id":42`) {
		t.Errorf("chek'dan keyin log'da «chek yuborildi» va order_id 42 kutilgan: %s", s)
	}
	if err := w.handle(jobs.Job{ID: 2, Kind: "chek", Payload: []byte(`{"order_id": "qirq"}`)}); err == nil {
		t.Error("notoʻgʻri payload xato bermadi: job Fail boʻlishi kerak")
	}
	if err := w.handle(jobs.Job{ID: 3, Kind: "sms"}); err == nil {
		t.Error("nomaʼlum job turi xato bermadi")
	}
}
