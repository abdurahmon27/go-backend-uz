// Package loadtest — cheklangan lokal tajriba; barcha rejalangan soʻrovlar saqlanadi.
package loadtest

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"time"
)

type Sample struct {
	PlannedNS int64  `json:"planned_ns"`
	LagNS     int64  `json:"lag_ns"`
	LatencyNS int64  `json:"latency_ns"`
	WireNS    int64  `json:"wire_ns"`
	Status    int    `json:"status"`
	Error     string `json:"error,omitempty"`
}

type Quantiles struct {
	N    int     `json:"n"`
	P50  float64 `json:"p50_ms"`
	P99  float64 `json:"p99_ms"`
	P999 float64 `json:"p999_ms"`
	Max  float64 `json:"max_ms"`
}

type Report struct {
	Mode      string    `json:"mode"`
	Scheduled int       `json:"scheduled"`
	Completed int       `json:"completed"`
	Success   int       `json:"success"`
	Rejected  int       `json:"rejected_503"`
	Errors    int       `json:"errors"`
	Other     int       `json:"other_status"`
	All       Quantiles `json:"all"`
	OK        Quantiles `json:"ok"`
	Wire      Quantiles `json:"wire"`
	Lag       Quantiles `json:"lag"`
	Samples   []Sample  `json:"samples"`
}

// Nearest-rank, permille: 500=p50, 990=p99, 999=p99.9.
// Kichik tajribada barcha namunalarni saqlaymiz; HDR kutubxonasi kerak emas.
func Percentile(sorted []time.Duration, permille int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	rank := (permille*len(sorted) + 999) / 1000
	rank = max(1, min(rank, len(sorted)))
	return sorted[rank-1]
}

func quantiles(values []time.Duration) Quantiles {
	slices.Sort(values)
	ms := func(p int) float64 { return float64(Percentile(values, p)) / float64(time.Millisecond) }
	return Quantiles{len(values), ms(500), ms(990), ms(999), ms(1000)}
}

func Summarize(mode string, scheduled int, samples []Sample) Report {
	r := Report{Mode: mode, Scheduled: scheduled, Completed: len(samples), Samples: samples}
	var all, ok, wire, lag []time.Duration
	for _, s := range samples {
		all = append(all, time.Duration(s.LatencyNS))
		wire = append(wire, time.Duration(s.WireNS))
		lag = append(lag, time.Duration(s.LagNS))
		switch {
		case s.Error != "":
			r.Errors++
		case s.Status >= 200 && s.Status < 300:
			r.Success++
			ok = append(ok, time.Duration(s.LatencyNS))
		case s.Status == http.StatusServiceUnavailable:
			r.Rejected++
		default:
			r.Other++
		}
	}
	r.All, r.OK, r.Wire, r.Lag = quantiles(all), quantiles(ok), quantiles(wire), quantiles(lag)
	return r
}

func request(client *http.Client, url string, epoch, planned time.Time) Sample {
	start := time.Now()
	resp, err := client.Get(url)
	s := Sample{PlannedNS: planned.Sub(epoch).Nanoseconds()}
	s.LagNS = start.Sub(planned).Nanoseconds()
	if err == nil {
		s.Status = resp.StatusCode
		_, readErr := io.Copy(io.Discard, resp.Body)
		closeErr := resp.Body.Close()
		if readErr != nil {
			err = readErr
		} else {
			err = closeErr
		}
	}
	end := time.Now()
	s.LatencyNS = end.Sub(planned).Nanoseconds()
	s.WireNS = end.Sub(start).Nanoseconds()
	if err != nil {
		s.Error = err.Error()
	}
	return s
}

func Run(client *http.Client, url, mode string, duration time.Duration, rate, workers int) (Report, error) {
	if duration <= 0 || duration > 30*time.Second || rate < 1 || rate > 1000 || workers < 1 || workers > 32 {
		return Report{}, fmt.Errorf("davomiylik 0..30s, rate 1..1000, workers 1..32 boʻlsin")
	}
	if mode != "open" && mode != "closed" {
		return Report{}, fmt.Errorf("usul open yoki closed boʻlsin")
	}
	epoch := time.Now()
	deadline := epoch.Add(duration)
	var mu sync.Mutex
	var samples []Sample
	var wg sync.WaitGroup
	save := func(s Sample) { mu.Lock(); samples = append(samples, s); mu.Unlock() }
	scheduled := 0
	if mode == "closed" {
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for time.Now().Before(deadline) {
					planned := time.Now()
					save(request(client, url, epoch, planned))
				}
			}()
		}
		wg.Wait()
		scheduled = len(samples)
	} else {
		// Ticker sekin isteʼmolchida tick tashlashi mumkin. Indeksdan muddat hisoblaymiz.
		scheduled = int(duration.Nanoseconds() * int64(rate) / int64(time.Second))
		// Shu tajribaning umumiy chegarasi — 30 000 soʻrov; cheksiz generator emas.
		for i := range scheduled {
			planned := epoch.Add(time.Duration(i) * time.Second / time.Duration(rate))
			time.Sleep(time.Until(planned))
			wg.Add(1)
			go func() {
				defer wg.Done()
				save(request(client, url, epoch, planned))
			}()
		}
		wg.Wait()
	}
	return Summarize(mode, scheduled, samples), nil
}
