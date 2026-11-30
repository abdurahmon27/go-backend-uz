// GB-9.03: POST /orders va Idempotency-Key — butun zanjir orqali, haqiqiy Postgres bilan.
package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// sendKey — send kabi, lekin Idempotency-Key sarlavhasi bilan (key boʻsh boʻlsa, sarlavhasiz).
func sendKey(h http.Handler, body, cookie, key string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestIdempotencyKey(t *testing.T) {
	h, pool := testAPI(t)
	jasur := login(t, h, jasurLogin).Value
	dilnoza := login(t, h, dilnozaLogin).Value
	ctx := context.Background()
	count := func() (orders, stock int) {
		t.Helper()
		err := pool.QueryRow(ctx,
			"SELECT (SELECT count(*) FROM orders), (SELECT stock FROM products WHERE id = 3)").Scan(&orders, &stock)
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	const choy = `{"items":[{"product_id":3,"quantity":1}]}`
	const key = `"8e03978e-40d5-43e8-bc93-6894a57f9324"`

	// Kalitsiz: har soʻrov — yangi buyurtma (avvalgidek).
	o0, s0 := count()
	send1 := sendKey(h, choy, jasur, "")
	send2 := sendKey(h, choy, jasur, "")
	if send1.Code != 201 || send2.Code != 201 {
		t.Fatalf("kalitsiz POST /orders: %d, %d; kutilgan 201, 201", send1.Code, send2.Code)
	}
	if o, s := count(); o != o0+2 || s != s0-2 {
		t.Errorf("kalitsiz ikki soʻrov: buyurtmalar +%d, qoldiq −%d; kutilgan +2, −2", o-o0, s0-s)
	}

	// Kalit bilan: birinchisi 201, takror — oʻsha javob baytma-bayt, yangi buyurtma yoʻq.
	o0, s0 = count()
	first := sendKey(h, choy, jasur, key)
	again := sendKey(h, choy, jasur, key)
	if first.Code != 201 || again.Code != 201 {
		t.Fatalf("kalit bilan: %d, %d; kutilgan 201, 201: %s", first.Code, again.Code, again.Body)
	}
	if first.Body.String() != again.Body.String() {
		t.Errorf("takror javob boshqa:\n%s\n%s\nkutilgan: baytma-bayt bir xil", first.Body, again.Body)
	}
	if first.Header().Get("Location") != again.Header().Get("Location") || again.Header().Get("Location") == "" {
		t.Errorf("Location: %q va %q; kutilgan bir xil", first.Header().Get("Location"), again.Header().Get("Location"))
	}
	// Qoʻshtirnoqsiz yozilgan oʻsha kalit — oʻsha kalit (IETF draft: qiymat "…" satri; qoʻshtirnoqlar kalitga kirmaydi).
	if rec := sendKey(h, choy, jasur, strings.Trim(key, `"`)); rec.Body.String() != first.Body.String() {
		t.Errorf("qoʻshtirnoqsiz kalit: %d %s; kutilgan oʻsha saqlangan javob", rec.Code, rec.Body)
	}
	if o, s := count(); o != o0+1 || s != s0-1 {
		t.Errorf("kalit bilan uch soʻrov: buyurtmalar +%d, qoldiq −%d; kutilgan +1, −1", o-o0, s0-s)
	}

	// Oʻsha kalit, boshqa body → 422, hech narsa yozilmaydi.
	o0, s0 = count()
	other := sendKey(h, `{"items":[{"product_id":3,"quantity":2}]}`, jasur, key)
	if other.Code != http.StatusUnprocessableEntity || !strings.Contains(other.Body.String(), "idempotency-key-reused") {
		t.Errorf("oʻsha kalit, boshqa body → %d %s; kutilgan 422 idempotency-key-reused", other.Code, other.Body)
	}
	if o, s := count(); o != o0 || s != s0 {
		t.Errorf("422'dan keyin buyurtmalar yoki qoldiq oʻzgardi")
	}

	// Oʻsha kalit, boshqa foydalanuvchi → uning yangi buyurtmasi (kalit foydalanuvchiga bogʻlangan).
	if rec := sendKey(h, choy, dilnoza, key); rec.Code != 201 || rec.Body.String() == first.Body.String() {
		t.Errorf("boshqa foydalanuvchi, oʻsha kalit → %d %s; kutilgan 201 va oʻz buyurtmasi", rec.Code, rec.Body)
	}

	// Buyurtma xato bilan tugasa (qoldiq yetmaydi), hech narsa yozilmaydi va kalit boʻshaydi (idem.Release):
	// oʻsha kalit va oʻsha body bilan qayta urinish yana bajariladi — yana 409 qoldiq, «kalit band» emas.
	big := `{"items":[{"product_id":4,"quantity":50}]}`
	for i := range 2 {
		if rec := sendKey(h, big, jasur, `"k-qoldiq"`); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "insufficient-stock") {
			t.Errorf("%d-urinish: qoldiq yetmaydi → %d %s; kutilgan 409 insufficient-stock (kalit boʻshatiladi)", i+1, rec.Code, rec.Body)
		}
	}

	// Notoʻgʻri kalit → 400.
	if rec := sendKey(h, choy, jasur, strings.Repeat("x", 256)); rec.Code != http.StatusBadRequest {
		t.Errorf("256 belgili kalit → %d, kutilgan 400", rec.Code)
	}
}

// TestIdempotencyParallel — bir xil kalit va body bilan 8 ta parallel soʻrov: bitta buyurtma, hammasi 201 (oʻsha
// javob) yoki 409 (Retry-After bilan), 500 yoʻq.
func TestIdempotencyParallel(t *testing.T) {
	h, pool := testAPI(t)
	jasur := login(t, h, jasurLogin).Value
	const choy = `{"items":[{"product_id":3,"quantity":1}]}`
	var before int
	pool.QueryRow(context.Background(), "SELECT count(*) FROM orders").Scan(&before)
	recs := make([]*httptest.ResponseRecorder, 8)
	var wg sync.WaitGroup
	for i := range recs {
		wg.Go(func() { recs[i] = sendKey(h, choy, jasur, `"parallel-1"`) })
	}
	wg.Wait()
	created := ""
	for i, rec := range recs {
		switch rec.Code {
		case http.StatusCreated:
			if created != "" && rec.Body.String() != created {
				t.Errorf("%d-soʻrov: boshqa 201 javob: %s", i, rec.Body)
			}
			created = rec.Body.String()
		case http.StatusConflict:
			if rec.Header().Get("Retry-After") == "" {
				t.Errorf("%d-soʻrov: 409'da Retry-After yoʻq", i)
			}
		default:
			t.Errorf("%d-soʻrov: %d %s; kutilgan 201 yoki 409", i, rec.Code, rec.Body)
		}
	}
	var after int
	pool.QueryRow(context.Background(), "SELECT count(*) FROM orders").Scan(&after)
	if after-before != 1 || created == "" {
		t.Errorf("8 ta parallel soʻrov: +%d buyurtma, 201 bor: %v; kutilgan +1 va kamida bitta 201", after-before, created != "")
	}
}
