// Package idem — Idempotency-Key (GB-9.03): POST soʻrovini xavfsiz qayta yuborish.
//
// Mijoz bitta niyatga (masalan, bitta buyurtmaga) bitta kalit yasaydi va har urinishda shu kalitni
// Idempotency-Key sarlavhasida yuboradi (IETF httpapi draft «The Idempotency-Key HTTP Header Field»; amalda: Stripe).
// Server kalitni idempotency_keys jadvalida eslab qoladi, ikki bosqichda:
//
//  1. Begin — kalitni egallash: INSERT … ON CONFLICT DO NOTHING, alohida va darhol COMMIT. Shuning uchun parallel
//     kelgan nusxa «jarayonda» qatorni koʻradi va 409 oladi (kutib qolmaydi).
//  2. Finish — natija (status, javob kodi va body) buyurtma bilan BITTA transaction'da yoziladi: buyurtma bor
//     boʻlsa, uning javobi ham bor; buyurtma yozilmasa, javob ham yoʻq.
//
// Egasi: Begin har egallashga tasodifiy belgi (claim) beradi. Finish va Release faqat shu belgi turgan qatorni
// oʻzgartiradi: muddati oʻtib kalit boshqa soʻrovga oʻtgan boʻlsa (vazifa, TASK.md), eski soʻrov uning qatoriga tegmaydi.
//
// Takroriy soʻrov: kalit va body hash'i bir xil → saqlangan javob (baytma-bayt); body boshqa → ErrMismatch (422);
// birinchisi hali bajarilmoqda → ErrInProgress (409). Xatoda Release oʻz «jarayonda» qatorini oʻchirishga urinadi:
// qator oʻchsa, qayta urinish yangidan boshlanadi.
//
// Muddat: Lease egallash transactionʻi boshidan, TTL buyurtma transactionʻi boshidan (now()) sanaladi; eski qatorlarni
// Cleanup oʻchiradi (worker, taxminan har daqiqada). Muddati oʻtgan qatorni Begin qaytadan egallaydi, oʻchirmaydi.
package idem

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Header — soʻrov sarlavhasining nomi (IETF draft, 2-boʻlim).
const Header = "Idempotency-Key"

const (
	// Lease — «jarayonda» kalitning muddati; tugagach qator oʻchmaydi. Qayta egallash — vazifadagi Begin
	// (GB-9.01'dagi lease gʻoyasi). cmd/api buyurtma ishini undan qisqa muddat bilan cheklaydi (orderTimeout, 20 s);
	// baribir kechikkan soʻrovni claim belgisi toʻxtatadi (Finish → ErrLost).
	Lease = time.Minute
	// TTL — buyurtma transactionʻi boshidan javob muddati (Stripe API v1: kamida 24 soatdan keyin oʻchirish mumkin).
	TTL = 24 * time.Hour
	// MaxKeyLen — kalitning eng koʻp uzunligi (Stripe: 255 belgigacha).
	MaxKeyLen = 255
)

var (
	// ErrInProgress — shu kalitli birinchi soʻrov hali bajarilmoqda (HTTP 409, IETF draft 2.7).
	ErrInProgress = errors.New("shu kalitli soʻrov hali bajarilmoqda")
	// ErrMismatch — kalit avval boshqa body bilan ishlatilgan (HTTP 422, IETF draft 2.7).
	ErrMismatch = errors.New("kalit boshqa soʻrov bilan ishlatilgan")
	// ErrBadKey — kalit boʻsh, juda uzun yoki koʻrinmas belgili (HTTP 400).
	ErrBadKey = errors.New("idempotency kaliti notoʻgʻri")
	// ErrLost — Finish kalitni shu soʻrovning belgisi bilan topmadi (muddati oʻtib, boshqa soʻrov egallagan):
	// buyurtma ham yozilmasin (transaction bekor boʻladi). HTTP 409: mijoz oʻsha kalit bilan qayta soʻraydi.
	ErrLost = errors.New("idempotency kaliti yoʻqoldi")
)

// Response — saqlangan javob: HTTP status kodi va body baytlari.
type Response struct {
	Code int
	Body []byte
}

// Hash — soʻrov body'sining «barmoq izi» (fingerprint, IETF draft 2.4): SHA-256, 32 bayt.
func Hash(body []byte) []byte {
	sum := sha256.Sum256(body)
	return sum[:]
}

// FromRequest — soʻrovdagi kalit. Sarlavha yoʻq boʻlsa "" (oddiy soʻrov). IETF draft'da qiymat Structured Field
// satri: qoʻshtirnoq ichida ("8e03…"); qoʻshtirnoqlar kalitga kirmaydi. Qoʻshtirnoqsiz qiymat ham qabul qilinadi
// (Stripe kabi API'lar shunday yuboradi): "abc" va abc — bitta kalit.
func FromRequest(r *http.Request) (string, error) {
	v := r.Header.Get(Header)
	if v == "" {
		return "", nil
	}
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		v = v[1 : len(v)-1]
	}
	if err := CheckKey(v); err != nil {
		return "", err
	}
	return v, nil
}

// CheckKey — kalit formatini tekshiradi (IETF draft, Security Considerations: kalitni formatiga qarab tekshiring):
// 1–255 belgi, faqat koʻrinadigan ASCII, qoʻshtirnoq va teskari slesh'siz (UUID shunday).
func CheckKey(key string) error {
	if key == "" || len(key) > MaxKeyLen {
		return ErrBadKey
	}
	for i := range len(key) {
		if c := key[i]; c < 0x21 || c > 0x7e || c == '"' || c == '\\' {
			return ErrBadKey
		}
	}
	return nil
}

// Created — 201 javobini cmd/api'ning writeJSON'i yozadigan baytlar bilan tayyorlaydi (json.Encoder: JSON + "\n").
// Saqlangan body va birinchi javobning body'si shuning uchun baytma-bayt bir xil.
func Created(v any) (Response, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		return Response{}, err
	}
	return Response{Code: http.StatusCreated, Body: buf.Bytes()}, nil
}

// Claim — egallangan kalit: kimniki (UserID, Key) va qaysi soʻrovniki (token, idempotency_keys.claim).
type Claim struct {
	UserID int64
	Key    string
	token  string
}

// Begin kalitni egallaydi. Natija:
//
//	c, nil, nil      — kalit yangi (yoki muddati oʻtgan edi): soʻrovni bajaring, keyin c.Finish yoki c.Release;
//	_, &saved, nil   — takror: soʻrov allaqachon bajarilgan, saqlangan javobni qaytaring;
//	ErrMismatch      — kalit boshqa body bilan ishlatilgan (422);
//	ErrInProgress    — birinchi soʻrov hali bajarilmoqda (409).
//
// INSERT alohida (pool orqali, darhol COMMIT): parallel nusxa uni koʻrishi kerak.
// Muddati oʻtgan kalit (Lease yoki TTL) yoʻq kalit hisoblanadi: ON CONFLICT … DO UPDATE … WHERE uni qaytadan egallaydi.
func Begin(ctx context.Context, pool *pgxpool.Pool, userID int64, key string, hash []byte) (Claim, *Response, error) {
	c := Claim{UserID: userID, Key: key, token: rand.Text()} // shu soʻrovning belgisi
	tag, err := pool.Exec(ctx, `
		INSERT INTO idempotency_keys (user_id, key, request_hash, claim, expires_at)
		VALUES ($1, $2, $3, $4, now() + $5::interval)
		ON CONFLICT (user_id, key) DO UPDATE
		SET request_hash = excluded.request_hash, claim = excluded.claim, status = 'jarayonda',
		    response_code = NULL, response_body = NULL, created_at = now(), expires_at = excluded.expires_at
		WHERE idempotency_keys.expires_at < now()`,
		userID, key, hash, c.token, Lease)
	if err != nil {
		return Claim{}, nil, err
	}
	if tag.RowsAffected() == 1 {
		return c, nil, nil // kalit endi bizniki
	}
	saved, err := existing(ctx, pool, userID, key, hash)
	return Claim{}, saved, err
}

// existing — kalit band: qatorni oʻqiydi va takrormi, boshqa soʻrovmi yoki hali bajarilmoqdami, aniqlaydi.
func existing(ctx context.Context, pool *pgxpool.Pool, userID int64, key string, hash []byte) (*Response, error) {
	var (
		saved  []byte
		status string
		r      Response
	)
	err := pool.QueryRow(ctx, `
		SELECT request_hash, status, coalesce(response_code, 0), response_body
		FROM idempotency_keys
		WHERE user_id = $1 AND key = $2`,
		userID, key).Scan(&saved, &status, &r.Code, &r.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		// INSERT bilan SELECT orasida qator oʻchdi (birinchi soʻrov Release qildi): hozircha band deb javob beramiz,
		// mijoz biroz kutib qayta yuboradi.
		return nil, ErrInProgress
	}
	if err != nil {
		return nil, err
	}
	switch {
	case !bytes.Equal(saved, hash):
		return nil, ErrMismatch
	case status == "jarayonda":
		return nil, ErrInProgress
	}
	return &r, nil
}

// Finish javobni kalitga yozadi — buyurtmaning transaction'i (tx) ichida: ikkalasi birga COMMIT boʻladi.
// Qator shu soʻrovning belgisi bilan «jarayonda» boʻlmasa (muddati oʻtib, boshqasi egallagan), ErrLost:
// chaqiruvchi transaction'ni bekor qiladi va buyurtma ham yozilmaydi.
func (c Claim) Finish(ctx context.Context, tx pgx.Tx, r Response) error {
	tag, err := tx.Exec(ctx, `
		UPDATE idempotency_keys
		SET status = 'tayyor', response_code = $4, response_body = $5, expires_at = now() + $6::interval
		WHERE user_id = $1 AND key = $2 AND claim = $3 AND status = 'jarayonda'`,
		c.UserID, c.Key, c.token, r.Code, r.Body, TTL)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrLost
	}
	return nil
}

// Release — xatoda shu soʻrovning «jarayonda» qatorini oʻchirishga urinadi. Qator oʻchsa, qayta
// urinish yangidan bajariladi. «tayyor» qatorga ham, boshqa soʻrov egallagan qatorga ham tegmaydi: COMMIT xato
// qaytarsa-yu, aslida bajarilgan boʻlsa, javob saqlanib qoladi.
func (c Claim) Release(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx,
		"DELETE FROM idempotency_keys WHERE user_id = $1 AND key = $2 AND claim = $3 AND status = 'jarayonda'",
		c.UserID, c.Key, c.token)
	return err
}

// Cleanup muddati oʻtgan kalitlarni oʻchiradi va nechtasi oʻchganini qaytaradi. Uni worker davriy chaqiradi.
// Bitta DELETE: laboratoriyaga yetarli; katta jadvalda ctid subquery ichida LIMIT bilan partiyalar tanlanadi.
func Cleanup(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	tag, err := pool.Exec(ctx, "DELETE FROM idempotency_keys WHERE expires_at < now()")
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
