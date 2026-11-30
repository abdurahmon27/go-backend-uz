// tolov — soxta toʻlov provayderi (GB-9.05): bozor'ga «buyurtma toʻlandi» webhook'ini yuboradi, xuddi haqiqiy
// provayder kabi imzolab (internal/webhook, Standard Webhooks). Laboratoriya uchun: tashqi servis yoʻq, soʻrov
// haqiqiy HTTP. Secret — TOLOV_WEBHOOK_SECRET (bozor bilan bir xil; ishda uni provayder panelidan olasiz).
//
//	go run ./cmd/tolov -buyurtma 42 -summa 6000000                    (yangi xabar, imzolangan)
//	go run ./cmd/tolov -buyurtma 42 -summa 6000000 -saqla ushlangan.http (soʻrovni baytma-bayt faylga ham yozadi)
//	go run ./cmd/tolov -qayta ushlangan.http                          (ushlangan soʻrovni OʻZGARTIRMAY qayta yuborish)
//
// -saqla / -qayta hujumchining ishini koʻrsatadi: tarmoqdan yoki log'dan ushlangan soʻrovni keyinroq qayta yuborish
// (replay). Imzo ichida hech narsa oʻzgarmagan, shuning uchun imzo baribir toʻgʻri: uni takror tekshiruvi
// (webhook-id) va vaqt oynasi (webhook-timestamp) toʻxtatadi.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/abdurahmon27/bozor/internal/webhook"
)

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("tolov", flag.ContinueOnError)
	url := fs.String("url", "http://127.0.0.1:8806/webhooks/payments", "bozor'ning webhook manzili")
	order := fs.Int64("buyurtma", 0, "toʻlangan buyurtma ID'si")
	amount := fs.Int64("summa", 0, "toʻlov summasi, tiyin")
	id := fs.String("id", "", "webhook-id (boʻsh — tasodifiy tolov_…)")
	save := fs.String("saqla", "", "yuborilgan soʻrovni shu faylga baytma-bayt yozish")
	replay := fs.String("qayta", "", "shu fayldagi soʻrovni oʻzgartirmay qayta yuborish")
	if err := fs.Parse(args); err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	if *replay != "" {
		return resend(client, *url, *replay)
	}
	secrets, err := webhook.ParseSecrets(os.Getenv("TOLOV_WEBHOOK_SECRET"))
	if err != nil {
		return fmt.Errorf("TOLOV_WEBHOOK_SECRET: %w", err)
	}
	if *order <= 0 || *amount <= 0 {
		return errors.New("-buyurtma va -summa kerak")
	}
	if *id == "" {
		*id = fmt.Sprintf("tolov_%d", time.Now().UnixNano())
	}
	// Provayderlar JSON'ni koʻpincha chiroyli (boʻshliq va yangi qatorlar bilan) yuboradi: imzo aynan shu baytlarniki.
	body := fmt.Appendf(nil, "{\n  \"type\": \"payment.succeeded\",\n  \"data\": {\"order_id\": %d, \"amount\": %d}\n}\n", *order, *amount)
	req, err := http.NewRequest(http.MethodPost, *url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	webhook.SetHeaders(req.Header, secrets, *id, time.Now(), body)
	if *save != "" {
		if err := capture(req, body, *save); err != nil {
			return err
		}
	}
	return send(client, req, fmt.Sprintf("POST %s · webhook-id %s", req.URL.Path, *id))
}

// capture soʻrovni HTTP/1.1 koʻrinishida faylga yozadi (req.Write): sarlavhalar va body — tarmoqda ketgandek.
func capture(req *http.Request, body []byte, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := req.Write(f); err != nil { // req.Write body'ni oʻqib boʻladi: keyin qaytadan beramiz
		f.Close()
		return err
	}
	req.Body = io.NopCloser(bytes.NewReader(body))
	return f.Close()
}

// resend fayldagi soʻrovni oʻqiydi va AYNAN oʻsha sarlavhalar va body bilan qayta yuboradi.
func resend(client *http.Client, url, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	old, err := http.ReadRequest(bufio.NewReader(f))
	if err != nil {
		return err
	}
	body, err := io.ReadAll(old.Body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(old.Method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header = old.Header.Clone()
	age := "?"
	if ts, err := strconv.ParseInt(old.Header.Get(webhook.HeaderTimestamp), 10, 64); err == nil {
		age = time.Since(time.Unix(ts, 0)).Round(time.Second).String()
	}
	return send(client, req, fmt.Sprintf("qayta: %s (%s oldin ushlangan)", path, age))
}

// send — soʻrov va bitta qator natija: status, xato boʻlsa problem'ning detail'i.
func send(client *http.Client, req *http.Request, what string) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var p struct {
		Detail string `json:"detail"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&p)
	if p.Detail != "" {
		fmt.Printf("%s → %s · %s\n", what, resp.Status, p.Detail)
	} else {
		fmt.Printf("%s → %s\n", what, resp.Status)
	}
	return nil
}
