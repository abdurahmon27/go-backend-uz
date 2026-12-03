package main

// Kiruvchi webhook (GB-9.05): toʻlov provayderi (laboratoriyada soxtasi — cmd/tolov) buyurtma toʻlanganini
// POST /webhooks/payments bilan aytadi. Endpoint internetda ochiq: xuddi shu JSON'ni har kim yubora oladi.
// Soʻrovni provayder yuborganini faqat imzo isbotlaydi (internal/webhook, Standard Webhooks formati).
//
// Tartib:
//  1. body'ni XOM baytlar sifatida bir marta oʻqish (limit bilan) — imzo aynan shu baytlar ustida;
//  2. imzo va vaqt oynasi (webhook.Verify) — mos boʻlmasa 400, hech narsa yozilmaydi;
//  3. shundan keyingina JSON;
//  4. takror (webhook-id) va ish — bitta transaction'da (store.AcceptWebhook): ish jobs'ga, javob darhol.
//     Yangi — 202 Accepted (qabul qilindi, bajarilishi keyin), takror — 200 OK (allaqachon bor).
//
// Provayder javobni kutadi va muddat ichida 2xx olmasa, qayta yuboradi: uzoq ish (buyurtmani belgilash, chek,
// email) handler'da emas, worker'da (cmd/worker, «tolov» job'i).

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/abdurahmon27/bozor/internal/jobs"
	"github.com/abdurahmon27/bozor/internal/webhook"
)

// maxWebhookBody — webhook body'sining eng katta hajmi. Imzo tekshirilguncha soʻrov begona: xotirani cheklaymiz.
const maxWebhookBody = 64 << 10

// paymentEvent — provayder xabari. Faqat imzo tekshirilgandan keyin oʻqiladi.
type paymentEvent struct {
	Type string `json:"type"` // "payment.succeeded"
	Data struct {
		OrderID int64 `json:"order_id"`
		Amount  int64 `json:"amount"` // tiyin
	} `json:"data"`
}

func (a *api) paymentWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBody))
	if err != nil {
		writeError(w, r, fmt.Errorf("%w: %w", errBadJSON, err))
		return
	}
	if err := webhook.Verify(a.tolov, r.Header, body, time.Now()); err != nil {
		writeError(w, r, err) // 400: imzo yoki vaqt
		return
	}
	var ev paymentEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		writeError(w, r, fmt.Errorf("%w: %w", errBadJSON, err))
		return
	}
	if ev.Type != "payment.succeeded" {
		w.WriteHeader(http.StatusOK) // boshqa event turi bizga kerak emas: 2xx, provayder qayta yubormasin
		return
	}
	id := r.Header.Get(webhook.HeaderID)
	dup, err := a.st.AcceptWebhook(r.Context(), id, "tolov",
		jobs.Payment{OrderID: ev.Data.OrderID, Amount: ev.Data.Amount, WebhookID: id})
	if err != nil {
		writeError(w, r, err) // 500: provayder keyinroq qayta yuboradi
		return
	}
	if dup {
		w.WriteHeader(http.StatusOK) // takror: ish allaqachon navbatda yoki bajarilgan
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
