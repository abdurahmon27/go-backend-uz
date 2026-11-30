// Package retry — vaqtinchalik xatoda qayta urinish (GB-9.02).
//
// Uchta savol, uchta javob:
//   - qaysi xatoni qayta urinish mumkin? — Retryable: muddat tugashi (timeout), ulanish rad etilishi,
//     HTTP 408, 429, 500, 502, 503, 504. Qolgan 4xx (400, 422 …) — soʻrovning oʻzi notoʻgʻri: qayta urinish xuddi shu
//     javobni oladi. 500 bug ham boʻlishi mumkin: uni MaxAttempts va Budget cheklaydi.
//   - qancha kutish? — Backoff: exponential backoff + full jitter (har urinishda oyna ikki barobar,
//     kutish shu oynadan tasodifiy), server Retry-After yuborsa — undan kam emas.
//   - qachon toʻxtash? — MaxAttempts, ctx muddati (umumiy vaqt) va Budget (retry'lar ulushi).
//
// Qayta urinish soʻrovni yana yuboradi: idempotent boʻlmagan amal (toʻlov, SMS) ikki marta bajarilishi mumkin,
// ayniqsa timeout'dan keyin — server soʻrovni bajargan, javob kelmagan boʻlishi mumkin. Buning yechimi — GB-9.03.
package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// StatusError — server javob berdi, lekin 2xx emas. RetryAfter — javobdagi Retry-After (yoʻq boʻlsa 0).
type StatusError struct {
	Code       int
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("HTTP %d %s (Retry-After: %v)", e.Code, http.StatusText(e.Code), e.RetryAfter)
	}
	return fmt.Sprintf("HTTP %d %s", e.Code, http.StatusText(e.Code))
}

// TransientError — chaqiruvchi «vaqtinchalik» deb belgilagan xato (GB-9.05: masalan, toʻlov job'idagi baza xatosi):
// Retryable uni qayta urinsa boʻladigan deb hisoblaydi. Doimiy xatolar (summa mos emas) bunga oʻralmaydi.
type TransientError struct{ Err error }

func (e *TransientError) Error() string { return e.Err.Error() }
func (e *TransientError) Unwrap() error { return e.Err }

// transient — vaqtinchalik HTTP statuslar (408, 429, 500, 502, 503, 504): keyinroq boshqa javob boʻlishi mumkin.
// 501 (Not Implemented), 505 va qolgan 4xx — doimiy.
var transient = map[int]bool{408: true, 429: true, 500: true, 502: true, 503: true, 504: true}

// Retryable xato vaqtinchalikmi, yaʼni xuddi shu soʻrovni keyinroq yuborish boshqa natija berishi mumkinmi.
// Muddat tugashi (net.Error Timeout) — ha: bu urinishning muddati ham, job'ning muddati ham (provayder sekin).
// Chaqiruvchining ctx'i bekor qilingani yoki tugaganini Do alohida tekshiradi (ctx.Err()).
func Retryable(err error) bool {
	if _, ok := errors.AsType[*TransientError](err); ok {
		return true
	}
	if se, ok := errors.AsType[*StatusError](err); ok {
		return transient[se.Code]
	}
	if ne, ok := errors.AsType[net.Error](err); ok && ne.Timeout() {
		return true
	}
	return errors.Is(err, syscall.ECONNREFUSED)
}

// Window — attempt-qayta urinishdan oldingi kutish oynasi (attempt 0 dan): base, keyin har safar ikki barobar,
// limit'dan oshmaydi. Jitter'siz exponential backoff aynan shuncha kutadi.
func Window(attempt int, base, limit time.Duration) time.Duration {
	d := base
	for range attempt {
		if d >= limit {
			break
		}
		d *= 2
	}
	return min(d, limit)
}

// Backoff — full jitter: kutish [0, Window) oraligʻidan tasodifiy (AWS Architecture Blog, «Exponential Backoff And
// Jitter»). Oyna 0 yoki manfiy boʻlsa (base yoki limit qoʻyilmagan), kutish 0: rand.N panic qilmasin.
func Backoff(attempt int, base, limit time.Duration) time.Duration {
	if d := Window(attempt, base, limit); d > 0 {
		return rand.N(d)
	}
	return 0
}

// RetryAfter — xatodagi Retry-After (StatusError boʻlmasa yoki sarlavha yoʻq boʻlsa 0).
func RetryAfter(err error) time.Duration {
	if se, ok := errors.AsType[*StatusError](err); ok {
		return se.RetryAfter
	}
	return 0
}

// maxRetryAfter — soniyalardagi Retry-After shundan katta boʻlsa, shu olinadi (bir kun).
const maxRetryAfter = 24 * 60 * 60

// ParseRetryAfter Retry-After sarlavhasini oʻqiydi (RFC 9110 §10.2.3): soniyalar soni ("2") yoki HTTP sana.
// Notoʻgʻri yoki oʻtib ketgan qiymat — 0.
func ParseRetryAfter(v string, now time.Time) time.Duration {
	if v == "" {
		return 0
	}
	if s, err := strconv.Atoi(v); err == nil {
		return time.Duration(min(max(s, 0), maxRetryAfter)) * time.Second // katta son toʻlib ketmasin
	}
	if t, err := http.ParseTime(v); err == nil {
		return max(t.Sub(now), 0)
	}
	return 0
}

// ErrBudget — retry budget tugagan: qayta urinish oʻrniga oxirgi xato qaytdi.
var ErrBudget = errors.New("retry budget tugadi")

// Policy — qayta urinish qoidasi. MaxAttempts, Base va Max qoʻyilishi kerak (Base > 0; aks holda kutish 0).
type Policy struct {
	MaxAttempts int           // jami urinishlar, birinchisi ham (masalan, 4)
	Base, Max   time.Duration // Backoff oynasi: Base'dan boshlab ikki barobar, Max'dan oshmaydi
	Budget      *Budget       // nil — cheklovsiz (faqat sinov uchun)
	// Wait — boshqa kutish funksiyasi (nil — Backoff, full jitter). cmd/bosim jitter'siz variantni shu bilan beradi.
	Wait func(attempt int) time.Duration
}

// Do fn'ni chaqiradi; vaqtinchalik xatoda kutib, qayta chaqiradi. Toʻxtaydi: muvaffaqiyat, doimiy xato,
// MaxAttempts, ctx muddati yoki budget tugashi. Qaytadi: nil yoki oxirgi xato.
func (p Policy) Do(ctx context.Context, fn func(context.Context) error) error {
	for attempt := 0; ; attempt++ {
		err := fn(ctx)
		if err == nil {
			p.Budget.Deposit() // chelakka +ratio
			return nil
		}
		if !Retryable(err) || attempt+1 >= p.MaxAttempts || ctx.Err() != nil {
			return err
		}
		wait := max(p.backoff(attempt), RetryAfter(err))
		if d, ok := ctx.Deadline(); ok && time.Until(d) < wait {
			return err // kutish muddatdan oshadi: uxlab vaqt yoʻqotmaymiz
		}
		if !p.Budget.Withdraw() { // token bormi? −1
			return fmt.Errorf("%w: %w", ErrBudget, err)
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(wait):
		}
	}
}

func (p Policy) backoff(attempt int) time.Duration {
	if p.Wait != nil {
		return p.Wait(attempt)
	}
	return Backoff(attempt, p.Base, p.Max)
}

// Budget — retry budget: qayta urinishlar muvaffaqiyatli soʻrovlarning bir ulushidan oshmasin.
// Token bucket: har qayta urinish 1 token oladi, har muvaffaqiyat ratio token qaytaradi (max'gacha).
// ratio 0.1 → uzoq vaqtda retry'lar muvaffaqiyatlarning ~10 % i; servis butunlay yiqilsa (muvaffaqiyat yoʻq),
// max ta retry'dan keyin qayta urinish toʻxtaydi. Bitta Budget butun jarayonda (hamma goroutine'larga) umumiy.
type Budget struct {
	mu     sync.Mutex
	tokens float64 // boshida max; retry −1, muvaffaqiyat +ratio
	max    float64
	ratio  float64
}

// NewBudget — size tokenli toʻla chelak; har muvaffaqiyat ratio token qaytaradi.
func NewBudget(size, ratio float64) *Budget {
	return &Budget{tokens: size, max: size, ratio: ratio}
}

// Withdraw qayta urinishdan oldin chaqiriladi: token bor boʻlsa oladi va true qaytaradi.
func (b *Budget) Withdraw() bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Deposit muvaffaqiyatdan keyin chaqiriladi: chelakka ratio token qaytadi.
func (b *Budget) Deposit() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tokens = min(b.max, b.tokens+b.ratio)
}
