// tayyorla — GB-9.06 videosi oldidan laboratoriya bazasini GB-9.05 oxiridagi holatga keltiradi: sxema tozalanadi,
// migratsiyalar 11-gacha (00012'ni videoda goose up qoʻllaydi) va seed.sql. _video/chiqishlar.sh chaqiradi:
//
//	go run ./_video/tayyorla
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
	// Toza boshlash: oldingi yugurishdagi 2 mln buyurtma va 00012 qolmasin.
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public", pgx.QueryExecModeSimpleProtocol); err != nil {
		return err
	}
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	p, err := bozor.NewProvider(db)
	if err != nil {
		return err
	}
	if _, err := p.UpTo(ctx, 11); err != nil {
		return err
	}
	_, err = pool.Exec(ctx, bozor.SeedSQL, pgx.QueryExecModeSimpleProtocol)
	return err
}
