package store

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/abdurahmon27/bozor/internal/cursor"
)

// OrderRow — sahifadagi bitta buyurtma (GET /admin/orders, GB-9.06): faqat orders jadvalining oʻz ustunlari.
type OrderRow struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Keyset sahifa soʻrovlari. Tartib har doim (created_at, id): id — tie-breaker, created_at bir xil boʻlsa ham
// tartib bir xil. (created_at, id) < ($1, $2) — qator solishtirish: avval created_at, teng boʻlsa id
// (PostgreSQL «Row Constructor Comparison»). Index orders_created_at_id_idx (00012) aynan shu tartibda.
const (
	firstPageSQL = `
		SELECT id, user_id, status, created_at FROM orders
		ORDER BY created_at DESC, id DESC
		LIMIT $1`
	nextPageSQL = `
		SELECT id, user_id, status, created_at FROM orders
		WHERE (created_at, id) < ($1, $2)
		ORDER BY created_at DESC, id DESC
		LIMIT $3`
	// Oldingi sahifa: chegaradan yangiroq qatorlar, chegaraga eng yaqini birinchi (ASC); keyin ular teskari qilinadi.
	prevPageSQL = `
		SELECT id, user_id, status, created_at FROM orders
		WHERE (created_at, id) > ($1, $2)
		ORDER BY created_at, id
		LIMIT $3`
)

// OrdersPage — hamma buyurtmalardan bitta sahifa (yangisi birinchi): c chegarasidan keyingi (c.Prev boʻlsa —
// oldingi) limit ta qator. c.ID == 0 — birinchi sahifa. limit+1 ta oʻqiladi: ortiqchasi faqat «shu yoʻnalishda
// yana bormi?» degan savolga javob (more), u qaytarilmaydi. OFFSET yoʻq: qancha chuqur sahifa boʻlsa ham Postgres
// mos index'da chegarani topib, koʻpi bilan limit+1 qator qaytaradi (bu barcha index murojaatlari soni emas).
func (s *Store) OrdersPage(ctx context.Context, c cursor.Cursor, limit int) (rows []OrderRow, more bool, err error) {
	switch {
	case c.ID == 0:
		rows, err = s.orderRows(ctx, firstPageSQL, limit+1)
	case c.Prev:
		rows, err = s.orderRows(ctx, prevPageSQL, c.CreatedAt, c.ID, limit+1)
	default:
		rows, err = s.orderRows(ctx, nextPageSQL, c.CreatedAt, c.ID, limit+1)
	}
	if err != nil {
		return nil, false, err
	}
	if len(rows) > limit {
		rows, more = rows[:limit], true
	}
	if c.Prev {
		slices.Reverse(rows) // ekranda har doim yangisi birinchi
	}
	return rows, more, nil
}

// orderRows soʻrovni bajaradi va qatorlarni OrderRow'ga oʻqiydi; qator boʻlmasa boʻsh slice (JSON'da []).
func (s *Store) orderRows(ctx context.Context, sql string, args ...any) ([]OrderRow, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []OrderRow{}
	for rows.Next() {
		var o OrderRow
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.CreatedAt = o.CreatedAt.UTC() // JSON'da UTC («…Z»), serverning soat mintaqasidan qatʼi nazar
		list = append(list, o)
	}
	return list, rows.Err()
}

// ErrTask — vazifa hali bajarilmagan (TASK.md).
var ErrTask = errors.New("UserOrdersPage hali yozilmagan (TASK.md)")

// UserOrdersPage — VAZIFA (TASK.md): OrdersPage, lekin faqat userID'ning buyurtmalari (GET /orders).
// Begona buyurtma hech qaysi sahifaga tushmasin: egasi SQL shartida boʻlsin (GB-6.06).
func (s *Store) UserOrdersPage(ctx context.Context, userID int64, c cursor.Cursor, limit int) (rows []OrderRow, more bool, err error) {
	return nil, false, ErrTask
}
