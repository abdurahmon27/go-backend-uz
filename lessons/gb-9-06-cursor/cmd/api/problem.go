package main

// Bir xil API xatolari (GB-6.02): har xato javobi RFC 9457 "problem details" shaklida.
// err.Error() — dasturchi uchun matn, u faqat log'ga boradi; mijoz faqat biz yozgan matnni oladi.
// GB-6.03: 422 (fieldErrors) va 409 (email band). GB-6.04: login va session xatolari — 401 Unauthorized.
// GB-6.06: rol yetmasa — 403 Forbidden; begona buyurtma — 404, xuddi yoʻq buyurtma kabi.
// GB-6.07: boshqa origin'dan kelgan POST — 403; login urinishlari koʻp — 429 (ratelimit.go, writeProblem'ni oʻzi chaqiradi).
// GB-9.03: Idempotency-Key — hali bajarilmoqda 409 (+ Retry-After), boshqa body bilan 422 (IETF draft 2.7);
// formati notoʻgʻri kalit 400 (draft 5: kalitni formatiga qarab tekshiring).

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/abdurahmon27/bozor/internal/cursor"
	"github.com/abdurahmon27/bozor/internal/idem"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/abdurahmon27/bozor/internal/webhook"
)

// problem — RFC 9457 obyekti. errors va request_id — bozor'ning kengaytmalari (RFC 9457 §3.2).
type problem struct {
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Status    int               `json:"status"`
	Detail    string            `json:"detail,omitempty"`
	Errors    map[string]string `json:"errors,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

// newProblem — maxsus turi yoʻq xato: type "about:blank", title — statusning standart nomi (RFC 9457 §4.2.1).
func newProblem(status int, detail string) problem {
	return problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Detail: detail}
}

// writeProblem — har xato javobi shu funksiyadan chiqadi, media turi application/problem+json.
// 401'da RFC 9110 §11.6.1 WWW-Authenticate sarlavhasini talab qiladi: "Cookie" ro'yxatdan o'tgan sxema emas
// (cookie session uchun standart sxema yo'q), lekin sintaksisi to'g'ri va mijozga qanday kirishni aytadi.
func writeProblem(w http.ResponseWriter, p problem) {
	p.RequestID = w.Header().Get("X-Request-Id")
	if p.Status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", `Cookie realm="bozor"`)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	json.NewEncoder(w).Encode(p)
}

// errBadJSON — decodeJSON asl xatoni shu bilan oʻraydi.
var errBadJSON = errors.New("body JSON sifatida oʻqilmadi")

// errBadID — pathID yoʻldagi {id}'ni son qila olmadi (GB-6.02).
var errBadID = errors.New("id butun son emas")

// fieldErrors — validate natijasi (GB-6.02): maydon nomi → nima notoʻgʻri; problemFor uni 422 qiladi.
type fieldErrors map[string]string

func (f fieldErrors) Error() string {
	return fmt.Sprintf("validatsiya: %d ta maydon notoʻgʻri", len(f))
}

// problemFor xatoni mijozga ketadigan problem'ga aylantiradi (GB-6.02): status errors.Is/As bilan tanlanadi,
// detail faqat biz yozgan matn. 401'ning ikki holati:
//   - login: email yoki parol notoʻgʻri — qaysi biri ekanini aytmaymiz (OWASP Authentication Cheat Sheet);
//   - session: cookie yoʻq, token notanish yoki muddati oʻtgan — mijoz uchun bir xil: qaytadan login.
func problemFor(err error) problem {
	var te *json.UnmarshalTypeError
	var tooBig *http.MaxBytesError
	var fe fieldErrors
	var se *store.StockError
	switch {
	case errors.Is(err, errBadLogin):
		return newProblem(http.StatusUnauthorized, "email yoki parol notoʻgʻri")
	case errors.Is(err, http.ErrNoCookie), errors.Is(err, store.ErrNoSession):
		return newProblem(http.StatusUnauthorized, "avval login qiling")
	case errors.Is(err, errForbidden): // GB-6.06: kimligi maʼlum, roli yetmaydi
		return newProblem(http.StatusForbidden, "bu amal uchun ruxsat yoʻq")
	case errors.Is(err, errCrossOrigin): // GB-6.07: CSRF tekshiruvi
		return newProblem(http.StatusForbidden, "boshqa saytdan kelgan soʻrov")
	case errors.Is(err, idem.ErrInProgress), errors.Is(err, idem.ErrLost): // GB-9.03, IETF draft 2.7
		return problem{Type: "/problems/idempotency-in-progress", Title: "Kalit band", Status: http.StatusConflict,
			Detail: "shu Idempotency-Key bilan soʻrov hali bajarilmoqda: biroz kutib, oʻsha kalit bilan qayta yuboring"}
	case errors.Is(err, idem.ErrMismatch): // GB-9.03, IETF draft 2.7
		return problem{Type: "/problems/idempotency-key-reused", Title: "Kalit boshqa soʻrovda ishlatilgan",
			Status: http.StatusUnprocessableEntity, Detail: "bu Idempotency-Key boshqa body bilan ishlatilgan: yangi buyurtmaga yangi kalit"}
	case errors.Is(err, idem.ErrBadKey): // IETF draft 5: format tekshiruvi
		return newProblem(http.StatusBadRequest, "Idempotency-Key: 1–255 belgi, faqat koʻrinadigan ASCII (masalan, UUID)")
	case errors.Is(err, webhook.ErrSignature): // GB-9.05: kim yuborgani isbotlanmadi
		return newProblem(http.StatusBadRequest, "webhook imzosi mos emas")
	case errors.Is(err, webhook.ErrTooOld): // GB-9.05: replay oynasi
		return newProblem(http.StatusBadRequest, "webhook-timestamp vaqt oynasidan tashqarida")
	case errors.Is(err, webhook.ErrMissing):
		return newProblem(http.StatusBadRequest, "webhook-id va webhook-timestamp sarlavhalari kerak")
	case errors.Is(err, store.ErrOrderNotFound): // GB-6.06: yoʻq ham, begona ham — bir xil javob
		return newProblem(http.StatusNotFound, "bunday buyurtma yoʻq")
	case errors.Is(err, store.ErrNotFound):
		return newProblem(http.StatusNotFound, "bunday ID'li mahsulot yoʻq")
	case errors.As(err, &se):
		return problem{
			Type:   "/problems/insufficient-stock",
			Title:  "Omborda yetarli emas",
			Status: http.StatusConflict,
			Detail: fmt.Sprintf("%s: omborda %d dona, soʻralgan %d", se.Name, se.Stock, se.Want),
		}
	case errors.Is(err, store.ErrDuplicate):
		return newProblem(http.StatusConflict, "bu nomli mahsulot bor")
	case errors.Is(err, store.ErrInUse):
		return newProblem(http.StatusConflict, "mahsulot buyurtmalarda bor: oʻchirib boʻlmaydi")
	case errors.Is(err, store.ErrBadProduct):
		return problem{Type: "/problems/validation", Title: "Qiymatlar notoʻgʻri", Status: http.StatusUnprocessableEntity,
			Detail: "nom 1–20 belgi, narx 1 tiyindan 10 mln soʻmgacha, qoldiq 0–1 000 000"}
	case errors.Is(err, store.ErrBadQuantity):
		return problem{Type: "/problems/validation", Title: "Qiymatlar notoʻgʻri", Status: http.StatusUnprocessableEntity,
			Detail: "savatda 1–20 qator, har qatorda 1–100 dona"}
	case errors.Is(err, errBadID):
		return newProblem(http.StatusBadRequest, "id butun son boʻlishi kerak")
	case errors.Is(err, cursor.ErrBad): // GB-9.06: belgi buzuq yoki eski versiyada
		return newProblem(http.StatusBadRequest, "cursor notoʻgʻri: next/prev havolasini oʻzgartirmay oching")
	case errors.Is(err, errBadLimit):
		return newProblem(http.StatusBadRequest, fmt.Sprintf("limit 1 dan %d gacha butun son boʻlsin", maxLimit))
	case errors.As(err, &fe):
		return problem{
			Type:   "/problems/validation",
			Title:  "Qiymatlar notoʻgʻri",
			Status: http.StatusUnprocessableEntity,
			Errors: fe,
		}
	case errors.Is(err, store.ErrEmailTaken): // GB-6.03
		return newProblem(http.StatusConflict, "bu email bilan foydalanuvchi bor")
	case errors.As(err, &tooBig):
		return newProblem(http.StatusRequestEntityTooLarge, fmt.Sprintf("body %d baytdan oshmasin", tooBig.Limit))
	case errors.As(err, &te) && te.Field != "":
		return newProblem(http.StatusBadRequest, te.Field+": qiymat turi notoʻgʻri")
	case errors.Is(err, errBadJSON):
		return newProblem(http.StatusBadRequest, "body bitta JSON obyekt boʻlsin, faqat maʼlum kalitlar bilan")
	default:
		return newProblem(http.StatusInternalServerError, "")
	}
}

// writeError — handler'dagi har Go xatosi shu yerdan chiqadi: mijozga xavfsiz problem, log'ga — darajasi bilan qator
// (GB-8.02, logger soʻrov context'idan: request_id bilan).
//   - 4xx — mijozning xatosi: Warn, faqat status va detail (biz yozgan, mijozga ketgan matn). err.Error() yozilmaydi:
//     unda mijoz yuborgan matnning boʻlagi (decode xatosida parol harflari) boʻlishi mumkin (OWASP Logging Cheat Sheet:
//     parol va shaxsiy maʼlumot log'ga yozilmaydi).
//   - 5xx — serverning xatosi: Error, toʻliq err (ichki matn; tuzatish uchun kerak). Shuning uchun store xatolarining
//     matnida email yoʻq (store.go), soʻrovni request_id topadi.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	p := problemFor(err)
	if p.Type == "/problems/idempotency-in-progress" {
		w.Header().Set("Retry-After", "1") // GB-9.03: birinchi soʻrov tugashini biroz kutib, oʻsha kalit bilan qayta
	}
	logger := loggerFrom(r.Context())
	if p.Status >= 500 {
		logger.Error("ichki xato", "status", p.Status, "err", err)
	} else {
		logger.Warn("mijoz xatosi", "status", p.Status, "detail", p.Detail)
	}
	writeProblem(w, p)
}
