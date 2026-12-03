// Package sms — SMS provayderiga HTTP mijoz (GB-9.02). bozor chekni SMS bilan yuboradi; provayder bu kursda
// soxta (internal/smsfake, cmd/sms), lekin soʻrov haqiqiy HTTP.
//
// Send xatolari retry.Retryable tushunadigan shaklda: tarmoq xatosi (*url.Error: timeout, connection refused)
// oʻzgarmay qaytadi, 2xx boʻlmagan javob — *retry.StatusError (kod va Retry-After).
package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/abdurahmon27/bozor/internal/retry"
)

// Message — bitta SMS: qaysi buyurtma va matn.
type Message struct {
	OrderID int64  `json:"order_id"`
	Text    string `json:"text"`
}

// Client — provayder manzili va HTTP mijoz. HTTP'da Timeout boʻlsin: javob bermayotgan provayder bitta urinishni
// cheksiz ushlab turmasin (GB-4.02).
type Client struct {
	URL  string // masalan, http://127.0.0.1:8793
	HTTP *http.Client
}

// Send bitta SMS'ni POST /sms bilan yuboradi. Javob 2xx boʻlmasa — *retry.StatusError.
func (c *Client) Send(ctx context.Context, m Message) error {
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/sms", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err // tarmoq xatosi: timeout, connection refused
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16)) // tanani oxirigacha oʻqish: ulanish qayta ishlatiladi
	if resp.StatusCode/100 != 2 {
		retryAfter := retry.ParseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
		return &retry.StatusError{Code: resp.StatusCode, RetryAfter: retryAfter}
	}
	return nil
}
