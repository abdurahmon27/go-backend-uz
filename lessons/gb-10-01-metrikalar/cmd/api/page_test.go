package main

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/abdurahmon27/bozor/internal/cursor"
)

// TestAdminOrdersPages — next/prev havolalari (GB-9.06): oldinga yurib hamma buyurtma takrorsiz, orqaga — oʻsha sahifa.
func TestAdminOrdersPages(t *testing.T) {
	h, pool := testAPI(t)
	if _, err := pool.Exec(context.Background(), `INSERT INTO orders (user_id, created_at)
		SELECT 1 + i % 2, timestamptz '2026-10-01 00:00:00+00' + (i / 2) * interval '1 second'
		FROM generate_series(1, 9) AS i`); err != nil { // ID 43..51, har soniyada 2 ta
		t.Fatal(err)
	}
	cookie := login(t, h, adminLogin).Value
	var all []int64
	var pages []string
	path := "/admin/orders?limit=4"
	for path != "" && len(pages) < 10 {
		rec := send(h, "GET", path, "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
		}
		p, ids := decodePage(t, rec.Body.String())
		if len(pages) == 0 && p.Prev != "" {
			t.Errorf("birinchi sahifada prev boʻlmasin: %q", p.Prev)
		}
		if len(pages) > 0 && p.Prev == "" {
			t.Errorf("%d-sahifada prev yoʻq", len(pages)+1)
		}
		pages = append(pages, rec.Body.String())
		all = append(all, ids...)
		path = p.Next
	}
	want := []int64{42, 41, 51, 50, 49, 48, 47, 46, 45, 44, 43}
	if !slices.Equal(all, want) || len(pages) != 3 {
		t.Fatalf("next boʻyicha: %v (%d sahifa), kutilgan %v (3 sahifa)", all, len(pages), want)
	}
	// 3-sahifaning prev'i — 2-sahifaning oʻzi.
	p3, _ := decodePage(t, pages[2])
	rec := send(h, "GET", p3.Prev, "", cookie)
	_, back := decodePage(t, rec.Body.String())
	if !slices.Equal(back, want[4:8]) {
		t.Errorf("prev: %v, kutilgan %v", back, want[4:8])
	}
}

// TestPageParamsBad — buzuq cursor va limit — 400, problem JSON'da sabab.
func TestPageParamsBad(t *testing.T) {
	h, _ := testAPI(t)
	cookie := login(t, h, adminLogin).Value
	old := "djA6bjoxNzk2MDQzNzIyMTIzNDU2OjQy"     // "v0:n:1796043722123456:42" — eski versiya
	far := "djE6bjo5MjIzMzcyMDM2ODU0Nzc1ODA3OjQy" // "v1:n:9223372036854775807:42" — vaqt Postgres oraligʻidan tashqarida (500 emas)
	for _, q := range []string{"cursor=bozor", "cursor=" + old, "cursor=" + far, "limit=0", "limit=101", "limit=yigirma"} {
		if rec := send(h, "GET", "/admin/orders?"+q, "", cookie); rec.Code != http.StatusBadRequest {
			t.Errorf("GET /admin/orders?%s: %d %s, kutilgan 400", q, rec.Code, rec.Body)
		}
	}
	if _, err := cursor.Decode(old); err == nil {
		t.Fatal("test belgisi eskirmagan")
	}
}
