package store

import (
	"context"
	"strings"
	"testing"

	"github.com/abdurahmon27/bozor/internal/pgtest"
)

func TestProductLookupIndex(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	// Kichik seedda planner Seq Scan tanlashi tabiiy. Test tezlikni oʻlchamaydi:
	// SQL id indeksidan foydalana OLISHINI tekshiradi; SET LOCAL faqat shu tx'niki.
	if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan = off"); err != nil {
		t.Fatal(err)
	}
	rows, err := tx.Query(ctx, "EXPLAIN "+productLookup, int64(1))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(line + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.String(), "Index Cond:") {
		t.Fatalf("productLookup: id ustunini cast qilmang, ID indeksi uchun Index Cond kerak.\n%s", plan.String())
	}
}
