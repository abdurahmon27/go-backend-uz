package webhook

// VAZIFA (GB-9.05, TASK.md): haqiqiy provayderning formati — Stripe'ning Stripe-Signature sarlavhasi.
//
//	Stripe-Signature: t=1798765432,v1=5257a8…(64 hex),v1=38c9f7…,v0=6ffbb5…
//
// Imzolanadigan matn: t + "." + body (xom baytlar). Imzo: HMAC-SHA256, kalit — secret satrining oʻzi
// ([]byte(secret), "whsec_…" boshi bilan, base64'dan ochilmaydi), natija hex'da (64 belgi).
// Sarlavhadagi boshqa boʻlaklar (v0, secret, destination, payload) HMAC ichida emas: ularga ishonilmaydi.
// Manba: https://docs.stripe.com/webhooks (Verify signatures manually) va stripe-go v84.4.1 webhook/client.go
// (ComputeSignature, parseSignatureHeader, validatePayload; DefaultTolerance = 300 s).

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// VerifyStripe Stripe-Signature sarlavhasini tekshiradi:
//   - sarlavha vergul bilan boʻlinadi, har boʻlak "kalit=qiymat"; t — timestamp (Unix soniya), v1 — imzo (hex),
//     boshqa kalitlar (v0, secret, destination …) va buzuq boʻlaklar tashlab ketiladi;
//   - t yoʻq yoki son emas → ErrMissing;
//   - now bilan t farqi Tolerance'dan katta (oʻtmish yoki kelajak) → ErrTooOld;
//   - v1'lardan bittasi HMAC-SHA256([]byte(secret), t + "." + body) ga teng (hmac.Equal) → nil, aks holda ErrSignature.
func VerifyStripe(secret, header string, body []byte, now time.Time) error {
	var ts int64
	var hasT bool
	var sigs [][]byte
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return ErrMissing
			}
			ts, hasT = n, true
		case "v1":
			if sig, err := hex.DecodeString(v); err == nil {
				sigs = append(sigs, sig)
			}
		}
	}
	if !hasT {
		return ErrMissing
	}
	if now.Sub(time.Unix(ts, 0)).Abs() > Tolerance {
		return ErrTooOld
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(strconv.FormatInt(ts, 10) + "."))
	m.Write(body)
	want := m.Sum(nil)
	for _, sig := range sigs {
		if hmac.Equal(want, sig) {
			return nil
		}
	}
	return ErrSignature
}
