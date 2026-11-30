// smoke — deploy'dan keyingi tutun testi (smoke test, GB-8.08): ishlab turgan bozor'ga tashqaridan, Caddy orqali
// ikki soʻrov yuboradi va uch narsani tekshiradi (smoke.go): versiya kutilgani, X-Request-Id bor, ID'ni server yasaydi.
//
//	go run ./cmd/smoke -resolve 203.0.113.10 -cacert lab/caddy-root.crt -version v1.0.0
//
// Hammasi joyida — «smoke: ok …» va 0 kodi; aks holda «smoke: xato: …» va 1 kodi (deploy skriptida ishlatish uchun).
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	url := flag.String("url", "https://bozor.test", "bozor'ning manzili")
	resolve := flag.String("resolve", "", "host nomini DNS'siz shu IP'ga ulash (curl --resolve kabi); boʻsh — DNS")
	cacert := flag.String("cacert", "", "ishoniladigan CA sertifikati (lab/caddy-root.crt); boʻsh — tizimdagi CA'lar")
	version := flag.String("version", "", "kutilgan versiya: /health «ok <versiya>» qaytarishi kerak")
	flag.Parse()

	c, err := newClient(*resolve, *cacert)
	if err == nil {
		err = errors.New("-version berilmagan")
		if *version != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err = check(ctx, c, strings.TrimSuffix(*url, "/"), *version)
			cancel()
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "smoke: xato:", err)
		os.Exit(1)
	}
	fmt.Println("smoke: ok", *version)
}

// newClient — timeout'li HTTP client (GB-4.02). resolve: har ulanish shu IP'ga (port URL'dan), host nomi esa soʻrovda va
// TLS'da qoladi — sertifikat bozor.test uchun tekshiriladi; muhitdagi HTTPS_PROXY ishlatilmaydi.
// cacert: faqat shu CA'ga ishonadi (laboratoriyada Caddy'ning CA'si).
func newClient(resolve, cacert string) (*http.Client, error) {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if cacert != "" {
		pem, err := os.ReadFile(cacert)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("%s: PEM sertifikat topilmadi", cacert)
		}
		tr.TLSClientConfig = &tls.Config{RootCAs: pool}
	}
	if resolve != "" {
		tr.Proxy = nil // HTTPS_PROXY qoʻyilgan boʻlsa ham, ulanish aynan shu IP'ga boradi
		var d net.Dialer
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			_, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			return d.DialContext(ctx, network, net.JoinHostPort(resolve, port))
		}
	}
	return &http.Client{Transport: tr, Timeout: 5 * time.Second}, nil
}
