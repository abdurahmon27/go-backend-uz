package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/abdurahmon27/bozor/internal/cursor"
	"github.com/abdurahmon27/bozor/internal/store"
)

// Sahifa hajmi (GB-9.06): mijoz ?limit= bilan tanlaydi, lekin 1–100 oraligʻida — katta limit OFFSET'siz ham
// bitta soʻrovda koʻp qator oʻqitadi.
const (
	defaultLimit = 20
	maxLimit     = 100
)

// errBadLimit — ?limit= son emas yoki 1–100 oraligʻida emas.
var errBadLimit = errors.New("limit notoʻgʻri")

// pageParams soʻrov qatoridan ?limit= va ?cursor= ni oʻqiydi. cursor boʻlmasa — birinchi sahifa (nol Cursor).
func pageParams(r *http.Request) (cursor.Cursor, int, error) {
	q := r.URL.Query()
	limit := defaultLimit
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > maxLimit {
			return cursor.Cursor{}, 0, errBadLimit
		}
		limit = n
	}
	var c cursor.Cursor
	if s := q.Get("cursor"); s != "" {
		var err error
		if c, err = cursor.Decode(s); err != nil {
			return cursor.Cursor{}, 0, err // cursor.ErrBad → 400
		}
	}
	return c, limit, nil
}

// orderPage — sahifa javobi. next/prev — tayyor havola (mijoz uni yasamaydi, faqat ochadi); boʻlmasa JSON'da yoʻq.
type orderPage struct {
	Items []store.OrderRow `json:"items"`
	Next  string           `json:"next,omitempty"`
	Prev  string           `json:"prev,omitempty"`
}

// newOrderPage havolalarni yasaydi. next — sahifaning oxirgi qatoridan keyingilar, prev — birinchisidan oldingilar.
//   - oldinga yurilgan (yoki birinchi sahifa): next — more boʻlsa; prev — cursor bilan kelingan boʻlsa (oldinda qator bor);
//   - orqaga yurilgan (c.Prev): prev — more boʻlsa; next — har doim (oʻsha sahifadan kelindi).
func newOrderPage(path string, rows []store.OrderRow, more bool, c cursor.Cursor, limit int) orderPage {
	p := orderPage{Items: rows}
	if len(rows) == 0 {
		return p
	}
	first, last := rows[0], rows[len(rows)-1]
	link := func(o store.OrderRow, prev bool) string {
		tok := cursor.Encode(cursor.Cursor{Prev: prev, CreatedAt: o.CreatedAt, ID: o.ID})
		return fmt.Sprintf("%s?limit=%d&cursor=%s", path, limit, tok) // base64url: URL'da escape shart emas
	}
	if more || c.Prev {
		p.Next = link(last, false)
	}
	if (c.Prev && more) || (!c.Prev && c.ID != 0) {
		p.Prev = link(first, true)
	}
	return p
}
