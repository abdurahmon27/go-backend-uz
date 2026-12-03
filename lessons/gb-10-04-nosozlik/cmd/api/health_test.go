// GB-8.04 vazifasining tekshiruvi (TASK.md): «api health» — konteyner ichidagi tekshiruv. Postgres va Docker kerak emas:
//
//	go test ./cmd/api -run Health
//
// Bu faylni oʻzgartirmang.
package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// 1-qadam: 200 javob → nil.
func TestHealthOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(healthHandler))
	defer srv.Close()
	if err := healthCheck(srv.URL + "/health"); err != nil {
		t.Fatalf("server 200 «ok» qaytardi, healthCheck esa xato berdi: %v\n  kutilgan nil (TASK.md, 1-qadam)", err)
	}
}

// 1-qadam: 200 boʻlmagan status — xato, matnida status kodi.
func TestHealthStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "baza yoʻq", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	err := healthCheck(srv.URL + "/health")
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("server 503 qaytardi, healthCheck: %v\n  kutilgan xato, matnida «503» (TASK.md, 1-qadam: resp.StatusCode)", err)
	}
}

// 1-qadam: server yoʻq — xato.
func TestHealthDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(healthHandler))
	url := srv.URL + "/health"
	srv.Close() // port endi yopiq
	if err := healthCheck(url); err == nil {
		t.Fatalf("server yopiq, healthCheck esa nil qaytardi: ulanish xatosi qaytishi kerak (TASK.md, 1-qadam)")
	}
}

// 2-qadam: javob bermaydigan server — healthTimeout'dan keyin xato, cheksiz kutish emas.
func TestHealthTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()
	defer close(release)
	old := healthTimeout
	healthTimeout = 200 * time.Millisecond
	defer func() { healthTimeout = old }()

	start := time.Now()
	err := healthCheck(srv.URL + "/health")
	took := time.Since(start)
	if err == nil {
		t.Fatalf("server javob bermadi, healthCheck esa nil qaytardi (TASK.md, 2-qadam: http.Client{Timeout: healthTimeout})")
	}
	if took > 2*time.Second {
		t.Fatalf("healthTimeout 200 ms, healthCheck esa %v kutdi (TASK.md, 2-qadam: http.Client{Timeout: healthTimeout})", took.Round(time.Millisecond))
	}
}

// healthURL — videodagi kod: port serverdagidek, -port > PORT > 8765.
func TestHealthURL(t *testing.T) {
	t.Setenv("PORT", "9999")
	if got, want := healthURL(nil), "http://127.0.0.1:9999/health"; got != want {
		t.Errorf("healthURL(nil) = %q, kutilgan %q", got, want)
	}
	if got, want := healthURL([]string{"-port", "9000"}), "http://127.0.0.1:9000/health"; got != want {
		t.Errorf("healthURL(-port 9000) = %q, kutilgan %q", got, want)
	}
}

// 3-qadam: compose.yaml'dagi api xizmatida healthcheck «/api health»ni ishga tushiradi.
func TestHealthCompose(t *testing.T) {
	b, err := os.ReadFile("../../compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// api: xizmatining matni — «  api:» qatoridan keyingi ikki boʻshliqli kalitgacha (yoki faylning oxirigacha).
	m := regexp.MustCompile(`(?ms)^  api:\n(.*?)(^  \S|^\S|\z)`).FindSubmatch(b)
	if m == nil {
		t.Fatal("compose.yaml'da «  api:» xizmati topilmadi")
	}
	api := string(m[1])
	if !strings.Contains(api, "healthcheck:") ||
		!regexp.MustCompile(`test:\s*\[\s*"CMD"\s*,\s*"/api"\s*,\s*"health"\s*\]`).MatchString(api) {
		t.Fatalf("compose.yaml: api xizmatida healthcheck yoʻq yoki u «/api health»ni ishga tushirmaydi.\n"+
			"  kutilgan: healthcheck: test: [\"CMD\", \"/api\", \"health\"] (TASK.md, 3-qadam)\n  hozir api:\n%s", api)
	}
}
