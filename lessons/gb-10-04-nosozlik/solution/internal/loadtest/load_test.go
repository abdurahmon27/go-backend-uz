package loadtest

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPercentilesAndFailures(t *testing.T) {
	var sorted []time.Duration
	for i := 1; i <= 1000; i++ {
		sorted = append(sorted, time.Duration(i)*time.Millisecond)
	}
	for p, want := range map[int]time.Duration{500: 500 * time.Millisecond, 990: 990 * time.Millisecond, 999: 999 * time.Millisecond, 1000: time.Second} {
		if got := Percentile(sorted, p); got != want {
			t.Errorf("p%d: %v, kerak %v", p, got, want)
		}
	}
	if Percentile(nil, 990) != 0 {
		t.Fatal("boʻsh namunalar nol boʻlsin")
	}
	samples := []Sample{{LatencyNS: 50e6, Status: 204}, {LatencyNS: 1e6, Status: 503}, {LatencyNS: 2e6, Error: "timeout"}, {LatencyNS: 3e6, Status: 404}}
	r := Summarize("open", 4, samples)
	if r.Success != 1 || r.Rejected != 1 || r.Errors != 1 || r.Other != 1 || r.OK.P99 != 50 || r.OK.N != 1 || r.All.N != 4 {
		t.Fatalf("status yoki percentil yoʻqoldi: %+v", r)
	}
}

func TestOpenRetainsScheduledSamples(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(100 * time.Millisecond); w.WriteHeader(204) }))
	defer server.Close()
	client := &http.Client{Timeout: time.Second}
	r, err := Run(client, server.URL, "open", 200*time.Millisecond, 100, 1)
	if err != nil {
		t.Fatal(err)
	}
	if r.Scheduled != 20 || r.Completed != 20 || r.Success != 20 {
		t.Fatalf("rejalangan yigirma soʻrov saqlansin: %+v", r)
	}
	if r.All.Max < 100 {
		t.Fatalf("yakuniy javobgacha vaqt oʻlchansin: %+v", r.All)
	}
	for _, s := range r.Samples {
		if s.LatencyNS < s.WireNS || s.LatencyNS-s.WireNS != s.LagNS {
			t.Fatal("latency = start lag + wire boʻlsin")
		}
	}
}
