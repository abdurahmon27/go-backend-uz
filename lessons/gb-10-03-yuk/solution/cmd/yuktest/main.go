// yuk — faqat loopbackdagi oʻz bozor laboratoriyamiz uchun.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/abdurahmon27/bozor/internal/loadtest"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"
)

func main() {
	endpoint := flag.String("url", "", "lokal notification-preview URL")
	mode := flag.String("mode", "open", "open yoki closed")
	duration := flag.Duration("duration", 8*time.Second, "oʻlchov oynasi")
	rate := flag.Int("rate", 400, "open: soniyasiga rejalangan soʻrovlar")
	workers := flag.Int("workers", 4, "closed: ishchilar soni")
	out := flag.String("out", "result.json", "xom dalillar fayli")
	flag.Parse()
	u, err := url.Parse(*endpoint)
	if err != nil || u.Scheme != "http" || net.ParseIP(u.Hostname()) == nil || !net.ParseIP(u.Hostname()).IsLoopback() {
		fmt.Fprintln(os.Stderr, "url faqat http loopback IP boʻlsin")
		os.Exit(1)
	}
	tr := &http.Transport{MaxIdleConns: 2048, MaxIdleConnsPerHost: 2048, Proxy: nil}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	report, err := loadtest.Run(client, *endpoint, *mode, *duration, *rate, *workers)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b, err := json.MarshalIndent(report, "", "  ")
	if err == nil {
		err = os.WriteFile(*out, b, 0644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	q := report.All
	fmt.Printf("%s n=%d 503=%d errors=%d\n", *mode, q.N, report.Rejected, report.Errors)
	fmt.Printf("p50=%.3f p99=%.3f ms\n", q.P50, q.P99)
	fmt.Printf("p99.9=%.3f max=%.3f ms\n", q.P999, q.Max)
}
