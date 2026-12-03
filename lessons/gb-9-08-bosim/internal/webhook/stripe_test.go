package webhook

// TASK.md tekshiruvi: VerifyStripe — Stripe-Signature formati.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Laboratoriya secret'lari: haqiqiy emas. Stripe'da kalit — secret satrining oʻzi (whsec_ bilan).
const (
	stripeSecret = "whsec_LAB_ONLY_fake_stripe_secret_0001"
	stripeOld    = "whsec_LAB_ONLY_fake_stripe_secret_0000"
)

// stripeSig — testning oʻz hisobi (stripe-go'dagi ComputeSignature bilan bir xil): hex(HMAC(secret, "t.body")).
func stripeSig(secret string, t int64, b []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(m, "%d.", t)
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}

func TestVerifyStripe(t *testing.T) {
	ts := t0.Unix()
	good := stripeSig(stripeSecret, ts, body)
	cases := []struct {
		name   string
		header string
		body   []byte
		now    time.Time
		want   error
	}{
		{"toʻgʻri imzo", fmt.Sprintf("t=%d,v1=%s", ts, good), body, t0.Add(30 * time.Second), nil},
		{"v0 va boshqa kalitlar ham bor", fmt.Sprintf("t=%d,v1=%s,v0=%s,destination=we_lab,payload=a25a", ts, good, strings.Repeat("0", 64)), body, t0, nil},
		{"rotatsiya: avval eski secret'ning v1'i", fmt.Sprintf("t=%d,v1=%s,v1=%s", ts, stripeSig(stripeOld, ts, body), good), body, t0, nil},
		{"body'da bitta bayt boshqa", fmt.Sprintf("t=%d,v1=%s", ts, good), []byte(strings.Replace(string(body), "42", "43", 1)), t0, ErrSignature},
		{"faqat v0", fmt.Sprintf("t=%d,v0=%s", ts, good), body, t0, ErrSignature},
		{"faqat eski secret", fmt.Sprintf("t=%d,v1=%s", ts, stripeSig(stripeOld, ts, body)), body, t0, ErrSignature},
		{"t oʻzgartirilgan", fmt.Sprintf("t=%d,v1=%s", ts+60, good), body, t0, ErrSignature},
		{"6 daqiqa oldingi", fmt.Sprintf("t=%d,v1=%s", ts, good), body, t0.Add(6 * time.Minute), ErrTooOld},
		{"6 daqiqa keyingi", fmt.Sprintf("t=%d,v1=%s", ts, good), body, t0.Add(-6 * time.Minute), ErrTooOld},
		{"t yoʻq", "v1=" + good, body, t0, ErrMissing},
		{"boʻsh sarlavha", "", body, t0, ErrMissing},
	}
	for _, c := range cases {
		err := VerifyStripe(stripeSecret, c.header, c.body, c.now)
		if c.want == nil && err != nil {
			t.Errorf("%s: VerifyStripe = %v, kutilgan nil (qabul) — TASK.md", c.name, err)
		}
		if c.want != nil && !errors.Is(err, c.want) {
			t.Errorf("%s: VerifyStripe = %v, kutilgan %v — TASK.md", c.name, err, c.want)
		}
	}
}
