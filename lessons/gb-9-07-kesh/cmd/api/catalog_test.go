package main

import (
	"encoding/json"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/abdurahmon27/bozor/internal/store"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCatalogProjection(t *testing.T) {
	st := store.New(pgtest.New(t))
	h := newMux(st)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/catalog/1", nil))
	if w.Code != 200 {
		t.Fatalf("ochiq karta 200 boʻlsin: %d %s", w.Code, w.Body)
	}
	var card map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &card); err != nil {
		t.Fatal(err)
	}
	if len(card) != 3 || card["stock"] != nil {
		t.Fatal("kesh kartasida faqat id name price boʻlsin")
	}
	for _, path := range []string{"/orders/1", "/me", "/admin/orders"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Errorf("%s himoyasi saqlansin: %d", path, w.Code)
		}
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("PATCH", "/admin/products/1/price", strings.NewReader(`{"price":100}`)))
	if w.Code != 401 {
		t.Fatalf("narxni oʻzgartirish admin himoyasidan oʻtsin: %d", w.Code)
	}
}

func TestCatalogPriceWriteThroughAdmin(t *testing.T) {
	h, pool := testAPI(t)
	admin := login(t, h, adminLogin)
	customer := login(t, h, dilnozaLogin)
	if rec := send(h, "PATCH", "/admin/products/1/price", `{"price":1200100}`, customer.Value); rec.Code != 403 {
		t.Fatalf("narxni faqat admin yozsin: %d", rec.Code)
	}
	first := send(h, "GET", "/catalog/1", "", "")
	if first.Code != 200 {
		t.Fatal(first.Body)
	}
	if rec := send(h, "PATCH", "/admin/products/1/price", `{"price":1200100}`, admin.Value); rec.Code != 204 {
		t.Fatalf("narx yozuvi 204 boʻlsin: %d %s", rec.Code, rec.Body)
	}
	rec := send(h, "GET", "/catalog/1", "", "")
	var card store.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil {
		t.Fatal(err)
	}
	if card.Price != 1200100 {
		t.Fatalf("narx yozilgach ommaviy keshni oʻchiring: kutilgan 1200100, hozir %d", card.Price)
	}
	if rec := send(h, "PATCH", "/admin/products/1/price", `{"price":0}`, admin.Value); rec.Code != 422 {
		t.Fatalf("notoʻgʻri narx 422 boʻlsin: %d", rec.Code)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE products SET stock=stock+1 WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	rec = send(h, "GET", "/products/1", "", "")
	var product store.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatal(err)
	}
	var stock int
	if err := pool.QueryRow(t.Context(), "SELECT stock FROM products WHERE id=1").Scan(&stock); err != nil {
		t.Fatal(err)
	}
	if product.Stock != stock {
		t.Fatal("qoldiq keshdan emas, DBdan oʻqilsin")
	}
}
