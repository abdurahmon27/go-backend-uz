package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// spoofID — tekshiruv oʻzi yuboradigan soxta X-Request-Id. Server uni qaytarsa, ID'ni mijoz belgilay oladi:
// log'da kimdir boshqa soʻrovning ID'si bilan yozuv qoldirishi mumkin. bozor ID'ni doim oʻzi yasaydi (GB-6.01, GB-8.02).
const spoofID = "smoke-soxta-id"

// check — ishlab turgan bozor'ni tashqaridan tekshiradi: ikki GET /health.
//
//  1. javob 200 va matni aynan «ok <want>» (yangi versiya ishlayapti);
//  2. javobda X-Request-Id bor;
//  3. ikkinchi soʻrov soxta X-Request-Id bilan: javobdagi ID undan ham, birinchisidan ham farq qiladi.
//
// Birinchi topilgan muammo — xato (matni oʻzbekcha, nima kutilgani bilan).
func check(ctx context.Context, c *http.Client, base, want string) error {
	id1, err := health(ctx, c, base, want, "")
	if err != nil {
		return err
	}
	if id1 == "" {
		return fmt.Errorf("javobda X-Request-Id yoʻq")
	}
	id2, err := health(ctx, c, base, want, spoofID)
	if err != nil {
		return err
	}
	switch id2 {
	case "":
		return fmt.Errorf("ikkinchi javobda X-Request-Id yoʻq")
	case spoofID:
		return fmt.Errorf("server mijoz yuborgan X-Request-Id'ni qaytardi (%q): ID'ni server oʻzi yasashi kerak", spoofID)
	case id1:
		return fmt.Errorf("ikki soʻrovda bir xil X-Request-Id (%q): har soʻrovniki alohida boʻlishi kerak", id1)
	}
	return nil
}

// health — bitta GET /health. reqID boʻsh boʻlmasa, soʻrovga X-Request-Id sifatida qoʻshiladi.
// Javob 200 va «ok <want>» boʻlsa — javobning X-Request-Id'si.
func health(ctx context.Context, c *http.Client, base, want, reqID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/health", nil)
	if err != nil {
		return "", err
	}
	if reqID != "" {
		req.Header.Set("X-Request-Id", reqID)
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("/health: status %d, kutilgan 200", resp.StatusCode)
	}
	if got := strings.TrimSpace(string(body)); got != "ok "+want {
		return "", fmt.Errorf("/health: %q, kutilgan %q", got, "ok "+want)
	}
	return resp.Header.Get("X-Request-Id"), nil
}
