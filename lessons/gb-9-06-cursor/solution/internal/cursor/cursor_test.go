package cursor

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"
)

// Belgi aylanib qaytganda oʻsha joy: mikrosekundgacha vaqt, ID va yoʻnalish.
func TestRoundTrip(t *testing.T) {
	at := time.Date(2026, 11, 30, 12, 33, 21, 900589000, time.UTC)
	for _, c := range []Cursor{{CreatedAt: at, ID: 42}, {Prev: true, CreatedAt: at, ID: 2000042}} {
		tok := Encode(c)
		got, err := Decode(tok)
		if err != nil || got.Prev != c.Prev || got.ID != c.ID || !got.CreatedAt.Equal(c.CreatedAt) {
			t.Errorf("Decode(Encode(%+v)) = %+v, %v", c, got, err)
		}
	}
}

// Buzuq, eski versiyadagi va oʻzgartirilgan belgilar — ErrBad (API: 400), panic emas.
func TestDecodeBad(t *testing.T) {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	for _, tok := range []string{
		"bozor",                             // base64url emas
		"djE6bjox+/",                        // standart base64 belgilari
		enc("v0:n:1796043722123456:42"),     // eski versiya
		enc("v1:x:1796043722123456:42"),     // notanish yoʻnalish
		enc("v1:n:1796043722123456:abc"),    // ID son emas
		enc("v1:n:1796043722123456:0"),      // ID musbat emas
		enc("v1:n:vaqt:42"),                 // vaqt son emas
		enc("v1:n:1796043722123456"),        // qism yetishmaydi
		enc("v1:n:1:2:3"),                   // ortiqcha qism
		enc("v1:n:9223372036854775807:42"),  // vaqt 9999-yildan keyin: Postgres'da out of range
		enc("v1:n:-9223372036854775808:42"), // 1-yildan oldin
		"",
	} {
		if _, err := Decode(tok); !errors.Is(err, ErrBad) {
			t.Errorf("Decode(%q): err = %v, kutilgan ErrBad", tok, err)
		}
	}
}
