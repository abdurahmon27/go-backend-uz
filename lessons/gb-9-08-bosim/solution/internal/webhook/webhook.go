// Package webhook — webhook imzosi (GB-9.05): yuborishda imzolash (Sign, SetHeaders) va qabul qilishda tekshirish
// (Verify). Format — Standard Webhooks (https://www.standardwebhooks.com/, spec 1.0.0):
//
//	webhook-id:        xabarning ID'si; qayta urinishlarda oʻzgarmaydi (qabul qiluvchi takrorni shu bilan taniydi)
//	webhook-timestamp: shu urinish yuborilgan vaqt, Unix soniyalar; har qayta urinishda yangilanadi
//	webhook-signature: "v1,<base64(HMAC-SHA256(secret, id.timestamp.body))>"; bir nechtasi boʻshliq bilan (rotatsiya)
//
// Imzo body'ning AYNAN kelgan baytlari ustida hisoblanadi: JSON'ni oʻqib, qayta kodlab tekshirish ishlamaydi
// (kalitlar tartibi va boʻshliqlar oʻzgaradi). id va timestamp ham imzo ichida: ularni almashtirib, takror
// tekshiruvini (id) yoki vaqt oynasini (timestamp) chetlab oʻtib boʻlmaydi.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Sarlavhalar nomi (Standard Webhooks). http.Header.Get/Set nomni oʻzi kanonik qiladi: Webhook-Id.
const (
	HeaderID        = "webhook-id"
	HeaderTimestamp = "webhook-timestamp"
	HeaderSignature = "webhook-signature"
)

// Tolerance — vaqt oynasi: timestamp hozirgi vaqtdan shundan koʻp farq qilsa (oʻtmishga ham, kelajakka ham),
// soʻrov rad etiladi. Ushlab olingan soʻrovni keyinroq qayta yuborish (replay) shu bilan cheklanadi.
// Kelajak tomoni — yuboruvchining soati biroz oldinda boʻlishi mumkin.
const Tolerance = 5 * time.Minute

// Verify xatolari. Hammasi — «bu soʻrovga ishonmaymiz»: API ularni 400 bilan qaytaradi.
var (
	ErrMissing   = errors.New("webhook: id yoki timestamp yoʻq")
	ErrTooOld    = errors.New("webhook: vaqt oynadan tashqarida")
	ErrSignature = errors.New("webhook: imzo mos emas")
)

// Prefix — secret'ning matn koʻrinishidagi boshi (Standard Webhooks): whsec_ + base64(baytlar).
const Prefix = "whsec_"

// ParseSecrets bitta yoki bir nechta (boʻshliq bilan ajratilgan) secret'ni oʻqiydi: "whsec_…" → baytlar.
// Rotatsiyada ikkita boʻladi: yangisi va eskisi. Secret 24–64 bayt (Standard Webhooks: 192–512 bit).
func ParseSecrets(s string) ([][]byte, error) {
	var out [][]byte
	for _, f := range strings.Fields(s) {
		b64, ok := strings.CutPrefix(f, Prefix)
		if !ok {
			return nil, fmt.Errorf("webhook secret %q bilan boshlanishi kerak", Prefix)
		}
		key, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return nil, fmt.Errorf("webhook secret: base64 emas: %w", err)
		}
		if len(key) < 24 || len(key) > 64 {
			return nil, fmt.Errorf("webhook secret %d bayt: 24–64 boʻlsin", len(key))
		}
		out = append(out, key)
	}
	if len(out) == 0 {
		return nil, errors.New("webhook secret yoʻq")
	}
	return out, nil
}

// mac — HMAC-SHA256(secret, "id.timestamp.body"). Natija 32 bayt.
func mac(secret []byte, id string, ts int64, body []byte) []byte {
	m := hmac.New(sha256.New, secret)
	fmt.Fprintf(m, "%s.%d.", id, ts) // m — io.Writer: matn imzochiga yoziladi
	m.Write(body)                    // body — kelgan baytlar, oʻzgartirilmagan
	return m.Sum(nil)
}

// Sign — webhook-signature qiymati: har secret uchun "v1,<base64>", boʻshliq bilan. Rotatsiya paytida ikki secret
// beriladi: qabul qiluvchi qaysi birini bilsa ham, bittasi mos keladi.
func Sign(secrets [][]byte, id string, ts int64, body []byte) string {
	sigs := make([]string, len(secrets))
	for i, s := range secrets {
		sigs[i] = "v1," + base64.StdEncoding.EncodeToString(mac(s, id, ts, body))
	}
	return strings.Join(sigs, " ")
}

// SetHeaders soʻrovga uch sarlavhani qoʻyadi. now — SHU urinishning vaqti: qayta urinishda yangi imzo kerak,
// aks holda qabul qiluvchi eski timestamp'ni oynadan tashqari deb rad etadi.
func SetHeaders(h http.Header, secrets [][]byte, id string, now time.Time, body []byte) {
	ts := now.Unix()
	h.Set(HeaderID, id)
	h.Set(HeaderTimestamp, strconv.FormatInt(ts, 10))
	h.Set(HeaderSignature, Sign(secrets, id, ts, body))
}

// Verify — kelgan webhook'ni tekshiradi: body — xom baytlar (io.ReadAll), hech qanday decode'siz.
// Tartib: sarlavhalar bormi (id 1–255 bayt) → vaqt oynasi → imzo. Sarlavhadagi imzolardan bittasi secret'lardan bittasi bilan
// mos kelsa — nil. Taqqoslash hmac.Equal bilan: vaqti nechta bayt mos kelganiga bogʻliq emas.
// v1'dan boshqa versiyadagi yoki buzuq imzolar tashlab ketiladi (spec: nomaʼlum versiyaga ishonilmaydi).
func Verify(secrets [][]byte, h http.Header, body []byte, now time.Time) error {
	id := h.Get(HeaderID)
	ts, err := strconv.ParseInt(h.Get(HeaderTimestamp), 10, 64)
	if id == "" || len(id) > 255 || err != nil {
		return ErrMissing
	}
	if now.Sub(time.Unix(ts, 0)).Abs() > Tolerance {
		return ErrTooOld
	}
	for _, sig := range strings.Fields(h.Get(HeaderSignature)) {
		b64, ok := strings.CutPrefix(sig, "v1,")
		got, err := base64.StdEncoding.DecodeString(b64)
		if !ok || err != nil {
			continue
		}
		for _, s := range secrets {
			if hmac.Equal(mac(s, id, ts, body), got) {
				return nil
			}
		}
	}
	return ErrSignature
}
