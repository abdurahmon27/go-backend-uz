package main

// «api migrate» (GB-8.06): migratsiyalar serverda, deploy paytida, yangi versiya ishga tushishidan OLDIN.
// Migratsiya fayllari binary ichida (go:embed, migrate.go): serverga faqat image boradi, goose buyrugʻi kerak emas.
// Baza manzili DATABASE_URL'dan, lekin serverdagi compose.yaml'da migrate servisi uchun u boshqa rol: jadvallar egasi
// (bozor). Ilovaning oʻzi (api servisi) oddiy rol bilan ishlaydi: u jadval yarata ham, oʻchira ham olmaydi.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/abdurahmon27/bozor"
	_ "github.com/jackc/pgx/v5/stdlib" // database/sql uchun "pgx" drayveri (goose database/sql bilan ishlaydi)
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// migrate — hali qoʻllanmagan migratsiyalarni tartib bilan qoʻllaydi. Postgres sessiya qulfi (advisory lock):
// bir vaqtda ikkinchi «api migrate» ishga tushsa, u birinchisi tugashini kutadi (goose standarti: har 5 s'da
// urinadi, ~5 daqiqadan keyin xato bilan voz kechadi). Har migratsiya oʻz tranzaksiyasida
// (goose standarti): xato bergan migratsiya hech narsani oʻzgartirmaydi, keyingilari ishlamaydi.
func migrate(ctx context.Context) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL qoʻyilmagan: migratsiya qaysi bazaga?")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer db.Close()
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	p, err := bozor.NewProvider(db, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	results, err := p.Up(ctx)
	for _, r := range results {
		fmt.Printf("migratsiya %s: %s\n", r.Source.Path, r.Duration.Round(time.Millisecond))
	}
	if err != nil {
		return err
	}
	v, err := p.GetDBVersion(ctx)
	if err != nil {
		return err
	}
	fmt.Println("migratsiya versiyasi:", v)
	return nil
}
