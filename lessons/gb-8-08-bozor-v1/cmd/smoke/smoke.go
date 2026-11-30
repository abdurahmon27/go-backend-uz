package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// spoofID — tekshiruv oʻzi yuboradigan soxta X-Request-Id. Server uni qaytarsa, ID'ni mijoz belgilay oladi:
// log'da kimdir boshqa soʻrovning ID'si bilan yozuv qoldirishi mumkin. bozor ID'ni doim oʻzi yasaydi (GB-6.01, GB-8.02).
const spoofID = "smoke-soxta-id"

// check — ishlab turgan bozor'ni tashqaridan tekshiradi. VAZIFA (TASK.md): hozir faqat status 200'ni tekshiradi.
// Kerak:
//
//  1. javob 200 va matni aynan «ok <want>» (yangi versiya ishlayapti);
//  2. javobda X-Request-Id bor;
//  3. ikkinchi soʻrov soxta X-Request-Id (spoofID) bilan: javobdagi ID undan ham, birinchisidan ham farq qiladi.
//
// Birinchi topilgan muammo — xato (matni oʻzbekcha, nima kutilgani bilan).
func check(ctx context.Context, c *http.Client, base, want string) error {
	_, err := health(ctx, c, base, want, "")
	return err
}

// health — bitta GET /health. reqID boʻsh boʻlmasa, soʻrovga X-Request-Id sifatida qoʻshiladi.
// Javob 200 boʻlsa — javobning X-Request-Id'si. VAZIFA, 1-qadam: javob matni ham «ok <want>» boʻlsin.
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
	if _, err := io.Copy(io.Discard, io.LimitReader(resp.Body, 1024)); err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("/health: status %d, kutilgan 200", resp.StatusCode)
	}
	return resp.Header.Get("X-Request-Id"), nil
}
