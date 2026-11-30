// Package cursor — keyset (cursor) sahifalashning belgisi (GB-9.06). Mijoz uni «keyingi sahifa» havolasidan oladi
// va oʻzgartirmay qaytaradi: ichida nima borligini bilishi shart emas (opaque). Ichida — sahifa chegarasidagi
// buyurtmaning (created_at, id) juftligi, yoʻnalish va format versiyasi:
//
//	"v1:n:1796043722123456:2000042"  →  base64url  →  "djE6bjoxNzk2MDQzNzIyMTIzNDU2OjIwMDAwNDI"
//
// Versiya keyin formatni oʻzgartirishga imkon beradi: eski belgi aniq xato (400) bilan rad etiladi, notoʻgʻri
// oʻqilmaydi. base64 — shifrlash emas: mijoz belgini ochib, oʻzgartirishi mumkin. Shuning uchun Decode hamma
// qismini tekshiradi; oʻzgartirilgan, lekin toʻgʻri belgi faqat boshqa joydan boshlaydi — qaysi qatorlarni koʻrish
// mumkinligini WHERE va ruxsat tekshiruvi hal qiladi, belgi emas.
package cursor

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Cursor — sahifa chegarasi. ID 0 (nol qiymat) — belgi yoʻq: birinchi sahifa.
type Cursor struct {
	Prev      bool      // false: chegaradan keyingi (eskiroq) qatorlar; true: oldingi (yangiroq) qatorlar
	CreatedAt time.Time // Postgres timestamptz aniqligi — mikrosekund; belgida ham mikrosekundgacha
	ID        int64
}

// version — belgi formati. Format oʻzgarsa, "v2" boʻladi va eski belgilar ErrBad bilan rad etiladi.
const version = "v1"

// Belgidagi vaqt chegarasi: 1-yildan 9999-yilgacha. Tashqarisi — qoʻlda yasalgan belgi; Postgres uni rad etardi.
var (
	minMicro = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC).UnixMicro()
	maxMicro = time.Date(9999, 12, 31, 23, 59, 59, 999999000, time.UTC).UnixMicro()
)

// ErrBad — belgi buzuq, eski versiyada yoki notoʻgʻri; API uni 400 qiladi.
var ErrBad = errors.New("cursor notoʻgʻri")

// Encode belgini yasaydi. RawURLEncoding: + va / oʻrniga - va _, oxirida = yoʻq — URL'ga oʻzgarmay tushadi.
func Encode(c Cursor) string {
	dir := "n"
	if c.Prev {
		dir = "p"
	}
	raw := fmt.Sprintf("%s:%s:%d:%d",
		version, dir, c.CreatedAt.UnixMicro(), c.ID)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// Decode belgini ochadi va har qismini tekshiradi; birortasi mos kelmasa — ErrBad.
func Decode(s string) (Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, ErrBad
	}
	parts := strings.Split(string(raw), ":")
	if len(parts) != 4 || parts[0] != version || (parts[1] != "n" && parts[1] != "p") {
		return Cursor{}, ErrBad
	}
	us, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || us < minMicro || us > maxMicro {
		return Cursor{}, ErrBad // Postgres'ga «timestamp out of range» (500) yetib bormasin
	}
	id, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || id <= 0 {
		return Cursor{}, ErrBad
	}
	return Cursor{Prev: parts[1] == "p", CreatedAt: time.UnixMicro(us).UTC(), ID: id}, nil
}
