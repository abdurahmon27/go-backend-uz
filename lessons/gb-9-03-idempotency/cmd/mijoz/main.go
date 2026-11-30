// mijoz — bozor'ga buyurtma yuboradigan mijoz (GB-9.03). POST /orders'ni GB-9.02'dagi retry.Policy bilan
// yuboradi: timeout — vaqtinchalik xato, demak qayta urinadi.
//
// Mijoz va API orasida «sekin tarmoq» bor: shu jarayon ichidagi proksi (httputil.ReverseProxy) birinchi
// POST /orders javobini -sekin vaqt ushlab turadi. Mijozning Timeout'i (1 s) undan qisqa: javob yoʻlda qoladi,
// buyurtma esa serverda allaqachon yozilgan. Haqiqatda bu — uzilgan mobil tarmoq, proksi yoki load balancer'ning
// timeout'i, sekin server.
//
//	go run ./cmd/mijoz                    kalitsiz: timeout → qayta urinish → ikki buyurtma
//	go run ./cmd/mijoz -kalit             Idempotency-Key: urinishlardan OLDIN bitta UUID → bitta buyurtma
//	go run ./cmd/mijoz -kalit -har-safar  XATO varianti: har urinishda yangi kalit → yana ikki buyurtma
//	go run ./cmd/mijoz -kalit -parallel   bir xil kalit bilan ikki soʻrov: A, keyin 0.2 s oʻtib B (sekinlik yoʻq)
//
// API: ./api -port 8794 (DATABASE_URL bilan). Mijoz Jasur nomidan login qiladi (seed.sql).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
	"uuid"

	"github.com/abdurahmon27/bozor/internal/retry"
)

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

type config struct {
	api      string
	key      bool
	perTry   bool
	parallel bool
	slow     time.Duration
	product  int64
	qty      int
}

func run(args []string) error {
	fs := flag.NewFlagSet("mijoz", flag.ContinueOnError)
	var c config
	fs.StringVar(&c.api, "api", "http://localhost:8794", "bozor API manzili")
	fs.BoolVar(&c.key, "kalit", false, "Idempotency-Key yuborish: bitta niyatga bitta UUID, urinishlardan oldin")
	fs.BoolVar(&c.perTry, "har-safar", false, "XATO varianti: har urinishda yangi kalit (-kalit bilan)")
	fs.BoolVar(&c.parallel, "parallel", false, "bir xil kalit bilan ikki soʻrov birga (A, 0.2 s keyin B)")
	fs.DurationVar(&c.slow, "sekin", 1500*time.Millisecond, "proksi birinchi POST /orders javobini shuncha ushlab turadi (0 — yoʻq)")
	fs.Int64Var(&c.product, "mahsulot", 3, "mahsulot ID (seed.sql: 3 — choy)")
	fs.IntVar(&c.qty, "dona", 1, "nechta")
	if err := fs.Parse(args); err != nil {
		return err
	}
	target, err := url.Parse(c.api)
	if err != nil {
		return err
	}
	slow := c.slow
	if c.parallel {
		slow = 0 // parallel tajribada sekinlik serverda (qulf.sql), tarmoqda emas
	}
	proxy := httptest.NewServer(slowProxy(target, slow))
	defer proxy.Close()

	jar, _ := cookiejar.New(nil)
	// Timeout 1 s: GB-4.02 qoidasi — javobsiz serverni cheksiz kutmaymiz. Parallelda server qulfni kutadi: 5 s.
	client := &http.Client{Timeout: time.Second, Jar: jar}
	if c.parallel {
		client.Timeout = 5 * time.Second
	}
	if err := login(client, proxy.URL); err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]any{"items": []map[string]any{{"product_id": c.product, "quantity": c.qty}}})
	if c.parallel {
		return parallel(client, proxy.URL, body)
	}
	return retrying(client, proxy.URL, body, c)
}

// retrying — bitta buyurtma, GB-9.02'dagi Policy bilan: 3 urinish, oyna 200 ms … 1 s, full jitter.
func retrying(client *http.Client, base string, body []byte, c config) error {
	policy := retry.Policy{MaxAttempts: 3, Base: 200 * time.Millisecond, Max: time.Second}
	key := ""
	if c.key {
		key = uuid.New().String() // bitta niyat — bitta kalit: urinishlardan OLDIN
	}
	attempt := 0
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := policy.Do(ctx, func(ctx context.Context) error {
		attempt++
		if c.key && c.perTry {
			key = uuid.New().String() // XATO: har urinish — yangi niyat boʻlib qoladi
		}
		label := fmt.Sprintf("%d-urinish", attempt)
		if key != "" {
			label += " · kalit " + key[:8] // UUID'ning boshi: qaysi kalit ketdi
		}
		res, err := post(ctx, client, base, body, key)
		if err != nil {
			fmt.Printf("%s: %v\n", label, err)
			return err
		}
		fmt.Printf("%s: %s\n", label, res)
		if res.code/100 != 2 {
			return &retry.StatusError{Code: res.code}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("buyurtma yuborilmadi: %w", err)
	}
	return nil
}

// parallel — A va B bir xil kalit va body bilan; B A'dan 0.2 s keyin. Natijalar kelish tartibida.
func parallel(client *http.Client, base string, body []byte) error {
	key := uuid.New().String()
	start := time.Now()
	var wg sync.WaitGroup
	for i, name := range []string{"A", "B"} {
		wg.Go(func() {
			time.Sleep(time.Duration(i) * 200 * time.Millisecond)
			res, err := post(context.Background(), client, base, body, key)
			took := time.Since(start).Seconds()
			if err != nil {
				fmt.Printf("%s: %.1f s · %v\n", name, took, err)
				return
			}
			fmt.Printf("%s: %.1f s · %s\n", name, took, res)
		})
	}
	wg.Wait()
	return nil
}

// result — bitta javob: status kodi va qisqa matn.
type result struct {
	code int
	text string
}

func (r result) String() string {
	return fmt.Sprintf("%d %s · %s", r.code, http.StatusText(r.code), r.text)
}

// post — bitta POST /orders. key boʻsh boʻlmasa, Idempotency-Key sarlavhasi IETF draft shaklida: qoʻshtirnoq ichida.
func post(ctx context.Context, client *http.Client, base string, body []byte, key string) (result, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/orders", bytes.NewReader(body))
	if err != nil {
		return result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", strconv.Quote(key)) // "…": IETF draft'dagi shakl
	}
	resp, err := client.Do(req)
	if err != nil {
		return result{}, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return result{}, err
	}
	var v struct {
		ID     int64  `json:"id"`
		Detail string `json:"detail"`
	}
	json.Unmarshal(raw, &v)
	text := v.Detail
	if resp.StatusCode == http.StatusCreated {
		text = fmt.Sprintf("buyurtma %d", v.ID)
	}
	return result{code: resp.StatusCode, text: text}, nil
}

// login — Jasur nomidan (seed.sql): session cookie jar'ga tushadi (GB-6.04).
func login(client *http.Client, base string) error {
	body := `{"email":"jasur@bozor.test","password":"choy-non-qand-27"}`
	resp, err := client.Post(base+"/login", "application/json", bytes.NewBufferString(body))
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("login: HTTP %d (seed.sql qoʻllanganmi?)", resp.StatusCode)
	}
	return nil
}

// slowProxy — API'ga uzatadigan proksi; birinchi POST /orders javobini slow vaqt ushlab turadi (javob serverdan
// allaqachon kelgan: buyurtma yozilgan). Mijoz uzilsa, kutish ham tugaydi.
func slowProxy(target *url.URL, slow time.Duration) http.Handler {
	var orders atomic.Int64
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
		},
		ModifyResponse: func(resp *http.Response) error {
			req := resp.Request
			if slow > 0 && req.Method == http.MethodPost && req.URL.Path == "/orders" && orders.Add(1) == 1 {
				select {
				case <-time.After(slow):
				case <-req.Context().Done():
				}
			}
			return nil
		},
	}
}
