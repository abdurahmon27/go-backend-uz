// tayyorla — GB-9.04 videosi oldidan laboratoriya bazasini tayyorlaydi: migratsiyalar (goose kutubxonasi, migrate.go)
// va seed.sql; yetkazish servisining jadvallari (deliveries, processed_events) oʻchiriladi — u ularni qayta yaratadi.
// _video/chiqishlar.sh chaqiradi:  go run ./_video/tayyorla
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/abdurahmon27/bozor"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tayyorla:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	p, err := bozor.NewProvider(db)
	if err != nil {
		return err
	}
	if _, err := p.Up(ctx); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, bozor.SeedSQL, pgx.QueryExecModeSimpleProtocol); err != nil {
		return err
	}
	_, err = pool.Exec(ctx, "DROP TABLE IF EXISTS deliveries, processed_events")
	return err
}
