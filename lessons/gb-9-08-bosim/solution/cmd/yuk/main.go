// yuk — open-loop: javoblarni kutmasdan belgilangan tezlikda soʻrov boshlaydi.
// Generator va server alohida jarayon: serverning RSS/G soniga generator kirmaydi.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"
)

type result struct {
	Mode     string  `json:"mode"`
	Rate     int     `json:"rps"`
	Sent     int     `json:"sent"`
	Accepted int     `json:"accepted"`
	Rejected int     `json:"rejected"`
	Errors   int     `json:"errors"`
	P99      float64 `json:"p99_ms"`
	G        int64   `json:"goroutine_peak"`
	RSS      float64 `json:"rss_mib_peak"`
	Lag      float64 `json:"launch_lag_ms"`
}

func main() {
	binary := flag.String("server", "", "bosimlab binary")
	mode := flag.String("usul", "chegara", "usul")
	seconds := flag.Int("soniya", 3, "yuk davomiyligi")
	oneRate := flag.Int("tezlik", 0, "0: 80,240,480")
	output := flag.String("json", "", "xom natija fayli")
	flag.Parse()
	rates := []int{80, 240, 480}
	if *oneRate > 0 {
		rates = []int{*oneRate}
	}
	var results []result
	for _, rate := range rates {
		results = append(results, run(*binary, *mode, rate, *seconds))
	}
	if *output != "" {
		b, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*output, append(b, '\n'), 0644); err != nil {
			panic(err)
		}
	}
}
func run(binary, mode string, rate, seconds int) result {
	cmd := exec.Command(binary, "-usul", mode)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		panic(err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		panic(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		panic(err)
	}
	defer func() {
		stdin.Close()
		if err := cmd.Wait(); err != nil {
			panic(err)
		}
	}()
	scanner := bufio.NewScanner(stdout)
	if !scanner.Scan() {
		panic("server manzili yoʻq")
	}
	url := scanner.Text()
	tr := &http.Transport{MaxIdleConns: 32, MaxIdleConnsPerHost: 32}
	client := &http.Client{Transport: tr, Timeout: 16 * time.Second}
	defer tr.CloseIdleConnections()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var times []float64
	out := result{Mode: mode, Rate: rate, Sent: rate * seconds}
	start := time.Now()
	for i := 0; i < out.Sent; i++ {
		planned := start.Add(time.Duration(i) * time.Second / time.Duration(rate))
		time.Sleep(time.Until(planned))

		wg.Add(1)
		go func() {
			defer wg.Done()
			launchLag := float64(time.Since(planned)) / float64(time.Millisecond)
			resp, err := client.Get(url + "/notification-preview")
			elapsed := float64(time.Since(planned)) / float64(time.Millisecond)
			code := 0
			retry := ""
			if err == nil {
				code = resp.StatusCode
				retry = resp.Header.Get("Retry-After")
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
			mu.Lock()
			defer mu.Unlock()
			out.Lag = max(out.Lag, launchLag)
			switch {
			case err != nil:
				out.Errors++
			case code == 204:
				out.Accepted++
				times = append(times, elapsed)
			case code == 503 && retry == "1":
				out.Rejected++
			default:
				out.Errors++
			}
		}()
	}
	wg.Wait()
	resp, err := client.Get(url + "/stats")
	if err != nil {
		panic(err)
	}
	var stats map[string]int64
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		panic(err)
	}
	resp.Body.Close()
	slices.Sort(times)
	if len(times) > 0 {
		out.P99 = times[int(math.Ceil(float64(len(times))*.99))-1]
	}
	out.G = stats["goroutine"]
	out.RSS = float64(stats["rss"]) / (1024 * 1024)
	fmt.Printf("tezlik=%d jami=%d qabul=%d rad=%d xato=%d\n", rate, out.Sent, out.Accepted, out.Rejected, out.Errors)
	fmt.Printf("p99=%.0fms goroutine=%d RSS=%.0fMiB kechikish=%.1fms\n", out.P99, out.G, out.RSS, out.Lag)
	return out
}
