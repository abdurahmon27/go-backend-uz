package main

// Konteyner ichidagi tekshiruv (GB-8.04). compose.yaml'dagi healthcheck konteyner ichida buyruq ishga tushiradi va
// uning chiqish kodiga qaraydi: 0 — sogʻlom, boshqasi — yoʻq. Distroless image'da shell, curl, wget yoʻq, shuning uchun
// buyruq — binary'ning oʻzi: «/api health». U shu konteynerdagi serverning GET /health'ini soʻraydi (GB-4.02: client).

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// healthTimeout — tekshiruv soʻrovining eng koʻp vaqti. Testlar uni qisqartiradi.
var healthTimeout = 2 * time.Second

// healthURL — shu konteynerdagi serverning /health manzili: 127.0.0.1 va port. Port serverdagidek aniqlanadi
// (config.go): -port flag'i > PORT muhit oʻzgaruvchisi > 8765. Server «-port 9000» bilan ishlasa, tekshiruv ham
// «api health -port 9000» boʻladi. Notoʻgʻri flag'da ham standart manzil qaytadi: xatoni keyingi soʻrov koʻrsatadi.
func healthURL(args []string) string {
	fs := flag.NewFlagSet("health", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	port := fs.String("port", envOr("PORT", "8765"), "HTTP port (muhitda: PORT)")
	_ = fs.Parse(args)
	return "http://" + net.JoinHostPort("127.0.0.1", *port) + "/health"
}

// healthCheck — url'ga GET yuboradi. Javob 200 boʻlsa nil; boshqa status, ulanish xatosi yoki healthTimeout'dan
// uzoq kutish — xato. Standart client'da Timeout yoʻq (GB-4.02): osilib qolgan server tekshiruvni ham osiltirardi.
func healthCheck(url string) error {
	client := &http.Client{Timeout: healthTimeout}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d, kutilgan 200", resp.StatusCode)
	}
	return nil
}
