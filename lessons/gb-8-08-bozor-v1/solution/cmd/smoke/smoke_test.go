// GB-8.08 vazifasining tekshiruvi (TASK.md): smoke check. Server, Docker va internet kerak emas — har holat uchun
// httptest serveri (GB-4.03): go test ./cmd/smoke
// Bu faylni oʻzgartirmang.
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeBozor — /health'ni bozor'dek yoki buzuq qilib javob beradigan server.
// version — javobdagi versiya; idFn — har soʻrovga qaysi X-Request-Id ("" — sarlavha yoʻq).
func fakeBozor(t *testing.T, version string, idFn func(r *http.Request) string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		if id := idFn(r); id != "" {
			w.Header().Set("X-Request-Id", id)
		}
		fmt.Fprintln(w, "ok", version)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func serverID(*http.Request) string { return rand.Text() } // bozor'dagidek: har soʻrovga yangi
func noID(*http.Request) string     { return "" }
func echoID(r *http.Request) string { // mijoz yuborganini qaytaradi, boʻlmasa yangi
	if id := r.Header.Get("X-Request-Id"); id != "" {
		return id
	}
	return rand.Text()
}
func sameID(*http.Request) string { return "AAAABBBBCCCCDDDDEEEEFFFFGG" }

func TestSmoke(t *testing.T) {
	tests := []struct {
		name    string
		version string
		idFn    func(*http.Request) string
		want    string // xato matnida boʻlishi kerak boʻlgan soʻz; "" — xato boʻlmasin
		hint    string // vazifaning qaysi qadami
	}{
		{"hammasi joyida", "v1.0.0", serverID, "", ""},
		{"eski versiya ishlayapti", "5ff81d5", serverID, "v1.0.0", "1-qadam: javob matni aynan «ok <want>» boʻlsin"},
		{"X-Request-Id yoʻq", "v1.0.0", noID, "X-Request-Id", "2-qadam: javobda X-Request-Id boʻlsin"},
		{"mijozning ID'si qaytdi", "v1.0.0", echoID, "X-Request-Id", "3-qadam: soxta ID bilan ikkinchi soʻrov, javobdagi ID undan farq qilsin"},
		{"ID oʻzgarmaydi", "v1.0.0", sameID, "X-Request-Id", "3-qadam: ikki javobdagi ID har xil boʻlsin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fakeBozor(t, tt.version, tt.idFn)
			err := check(context.Background(), http.DefaultClient, url, "v1.0.0")
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("sogʻlom server, lekin check xato qaytardi: %v", err)
			case tt.want != "" && err == nil:
				t.Errorf("%s: check xato qaytarmadi — %s (TASK.md)", tt.name, tt.hint)
			case tt.want != "" && !strings.Contains(err.Error(), tt.want):
				t.Errorf("%s: xato matnida %q boʻlsin, hozir: %v", tt.name, tt.want, err)
			}
		})
	}
}

func TestSmokeStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "baza javob bermayapti", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	err := check(context.Background(), http.DefaultClient, srv.URL, "v1.0.0")
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Errorf("503 javobida xato (status 503 bilan) kutilgan, hozir: %v", err)
	}
}
