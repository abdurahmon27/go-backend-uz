// GB-8.08: realIP — Caddy ortida mijoz IP'si. Postgres kerak emas: go test ./cmd/api -run RealIP
package main

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestRealIP(t *testing.T) {
	caddy := netip.MustParsePrefix("172.30.80.0/24")
	tests := []struct {
		name    string
		trusted netip.Prefix
		remote  string
		xff     []string
		want    string
	}{
		{"proksi ortida", caddy, "172.30.80.4:41234", []string{"203.0.113.1"}, "203.0.113.1:41234"},
		{"mijoz soxta qiymat yubordi: oxirgisi olinadi", caddy, "172.30.80.4:41234", []string{"6.6.6.6, 203.0.113.1"}, "203.0.113.1:41234"},
		{"ikki qator: oxirgi qatorning oxirgisi", caddy, "172.30.80.4:41234", []string{"6.6.6.6", "203.0.113.1"}, "203.0.113.1:41234"},
		{"proksidan emas: sarlavhaga ishonilmaydi", caddy, "198.51.100.7:5555", []string{"6.6.6.6"}, "198.51.100.7:5555"},
		{"TRUSTED_PROXY yoʻq", netip.Prefix{}, "172.30.80.4:41234", []string{"6.6.6.6"}, "172.30.80.4:41234"},
		{"sarlavha IP emas", caddy, "172.30.80.4:41234", []string{"salom"}, "172.30.80.4:41234"},
		{"sarlavha yoʻq", caddy, "172.30.80.4:41234", nil, "172.30.80.4:41234"},
		{"IPv6 mijoz", caddy, "172.30.80.4:41234", []string{"2001:db8::7"}, "[2001:db8::7]:41234"},
		{"zonali manzil qabul qilinmaydi", caddy, "172.30.80.4:41234", []string{"fe80::1%eth0"}, "172.30.80.4:41234"},
		{"IPv4 IPv6 koʻrinishida (::ffff:)", caddy, "[::ffff:172.30.80.4]:41234", []string{"203.0.113.1"}, "203.0.113.1:41234"},
		{"portsiz RemoteAddr: tegilmaydi", caddy, "172.30.80.4", []string{"203.0.113.1"}, "172.30.80.4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			h := realIP(tt.trusted, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.RemoteAddr
			}))
			r := httptest.NewRequest("GET", "/health", nil)
			r.RemoteAddr = tt.remote
			for _, v := range tt.xff {
				r.Header.Add("X-Forwarded-For", v)
			}
			h.ServeHTTP(httptest.NewRecorder(), r)
			if got != tt.want {
				t.Errorf("RemoteAddr = %q, kutilgan %q", got, tt.want)
			}
			if r.RemoteAddr != tt.remote {
				t.Errorf("asl soʻrov oʻzgardi: %q", r.RemoteAddr)
			}
		})
	}
}
