// GB-9.05: Publisher har soʻrovni imzolaydi; qayta urinishda timestamp va imzo yangi, webhook-id oʻsha.
package events

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/webhook"
)

func TestPublishSigned(t *testing.T) {
	secret := []byte("LAB-ONLY-fake-events-test-key-01")
	type seen struct {
		id, ts, sig string
		err         error
	}
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		err := webhook.Verify([][]byte{secret}, r.Header, body, time.Now())
		got = append(got, seen{r.Header.Get(webhook.HeaderID), r.Header.Get(webhook.HeaderTimestamp), r.Header.Get(webhook.HeaderSignature), err})
	}))
	defer srv.Close()
	at := time.Now().Add(-time.Minute)
	p := &Publisher{URL: srv.URL, HTTP: srv.Client(), Secrets: [][]byte{secret}, Now: func() time.Time { return at }}
	e := Event{ID: 7, Type: OrderCreated, OrderID: 43, Payload: []byte(`{}`)}
	for range 2 {
		if err := p.Publish(context.Background(), e); err != nil {
			t.Fatal(err)
		}
		at = at.Add(30 * time.Second) // qayta urinish keyinroq
	}
	if len(got) != 2 {
		t.Fatalf("%d soʻrov, kutilgan 2", len(got))
	}
	for i, s := range got {
		if s.err != nil || s.id != "evt_7" {
			t.Errorf("%d-soʻrov: id %q, Verify %v; kutilgan evt_7 va nil", i+1, s.id, s.err)
		}
	}
	if got[0].ts == got[1].ts || got[0].sig == got[1].sig {
		t.Errorf("qayta urinishda timestamp va imzo yangi boʻlishi kerak: %q/%q", got[0].ts, got[1].ts)
	}
}

// Secret'siz Publisher hech narsa yubormaydi (fail closed).
func TestPublishNoSecret(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer srv.Close()
	p := &Publisher{URL: srv.URL, HTTP: srv.Client()}
	if err := p.Publish(context.Background(), Event{ID: 1}); !errors.Is(err, ErrNoSecret) || called {
		t.Errorf("Publish secret'siz: %v, soʻrov ketdi: %v; kutilgan ErrNoSecret va soʻrovsiz", err, called)
	}
}
