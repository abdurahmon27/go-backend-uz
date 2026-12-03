// olchov — GB-9.06: bir xil chuqurlikdagi sahifani ikki usulda oʻlchaydi — LIMIT/OFFSET va keyset
// (WHERE (created_at, id) < …). Har soʻrov -n marta bajariladi, mediana chiqadi (bitta sekin yoki tez
// yugurish natijani buzmasin). Vaqt — Go'dan koʻrinadigani: soʻrov + tarmoq + qatorlarni oʻqish.
//
//	go run ./cmd/olchov            (buyurtmalar.sql'dan keyin: 2 mln buyurtma)
package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	offsetSQL = `SELECT id, user_id, status, created_at FROM orders
		ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2`
	keysetSQL = `SELECT id, user_id, status, created_at FROM orders
		WHERE (created_at, id) < ($2, $3)
		ORDER BY created_at DESC, id DESC LIMIT $1`
)

func main() {
	n := flag.Int("n", 21, "har soʻrov necha marta bajariladi")
	limit := flag.Int("limit", 20, "sahifa hajmi")
	usul := flag.String("usul", "ikkalasi", "offset, keyset yoki ikkalasi")
	flag.Parse()
	if err := run(*n, *limit, *usul); err != nil {
		fmt.Fprintln(os.Stderr, "olchov:", err)
		os.Exit(1)
	}
}

func run(n, limit int, usul string) error {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	switch usul {
	case "offset":
		fmt.Printf("%10s %10s\n", "chuqurlik", "OFFSET")
	case "keyset":
		fmt.Printf("%10s %10s\n", "chuqurlik", "keyset")
	case "ikkalasi":
		fmt.Printf("%10s %10s %10s\n", "chuqurlik", "OFFSET", "keyset")
	default:
		return fmt.Errorf("-usul %q: offset, keyset yoki ikkalasi", usul)
	}
	for _, depth := range []int{0, 10_000, 500_000, 1_000_000} {
		var off, key time.Duration
		if usul != "keyset" {
			if off, err = median(n, func() error { return page(ctx, pool, offsetSQL, limit, depth) }); err != nil {
				return err
			}
		}
		if usul == "offset" {
			fmt.Printf("%10d %10s\n", depth, ms(off))
			continue
		}
		// Keyset uchun chegara — oldingi sahifaning oxirgi qatori (depth-qator). Uni bir marta topamiz, oʻlchamaymiz:
		// haqiqiy mijoz uni next havolasidan oladi.
		// 0 chuqurlik: chegara hamma qatordan «keyin» (9999-yil, eng katta id) — WHERE hamma qatorni oʻtkazadi,
		// soʻrov esa boshqa chuqurliklardagi bilan bir xil boʻlib qoladi.
		at, id := time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), int64(math.MaxInt64)
		if depth > 0 {
			err := pool.QueryRow(ctx, `SELECT created_at, id FROM orders
				ORDER BY created_at DESC, id DESC LIMIT 1 OFFSET $1`, depth-1).Scan(&at, &id)
			if err != nil {
				return err
			}
		}
		if key, err = median(n, func() error { return page(ctx, pool, keysetSQL, limit, at, id) }); err != nil {
			return err
		}
		if usul == "keyset" {
			fmt.Printf("%10d %10s\n", depth, ms(key))
		} else {
			fmt.Printf("%10d %10s %10s\n", depth, ms(off), ms(key))
		}
	}
	return nil
}

// page soʻrovni bajaradi va hamma qatorlarni oʻqiydi (Go tomonida ham ish boʻlsin).
func page(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) error {
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	_, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) ([]any, error) { return r.Values() })
	return err
}

// median f'ni n marta bajaradi va vaqtlarning medianasini qaytaradi.
func median(n int, f func() error) (time.Duration, error) {
	d := make([]time.Duration, 0, n)
	for range n {
		start := time.Now()
		if err := f(); err != nil {
			return 0, err
		}
		d = append(d, time.Since(start))
	}
	slices.Sort(d)
	return d[len(d)/2], nil
}

func ms(d time.Duration) string { return fmt.Sprintf("%.2f ms", float64(d.Microseconds())/1000) }
