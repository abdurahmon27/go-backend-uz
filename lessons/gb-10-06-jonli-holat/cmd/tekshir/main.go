// tekshir — tiklash mashqining isboti (GB-8.07): tiklangan bazani asl baza bilan solishtiradi.
// Zaxira fayli borligi hech narsani isbotlamaydi; isbot — undan tiklangan bazada maʼlumot borligi.
//
//	DATABASE_URL  asl baza (bozor ishlayotgan Postgres)
//	TIKLASH_URL   tiklangan baza (tiklash mashqidagi yangi server)
//
//	go run ./cmd/tekshir   → har jadvaldagi qatorlar soni va migratsiya versiyasi, ikki bazada yonma-yon;
//	                         farq boʻlsa «FARQ: …» qatorlari va 1 kodi, boʻlmasa «tiklash toʻgʻri» va 0.
//
// Ikkala manzil ham muhitdan (GB-8.01): ichida parol bor, buyruq qatori esa ps'da hammaga koʻrinadi.
// Sonlar teng boʻlishi uchun asl bazaga tekshiruv paytida yozilmasin (laboratoriyada shunday). Ishlab turgan
// bozor'da zaxiradan keyin kelgan buyurtmalar ham farq beradi: README, «Ishlab turgan bazada».
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// tables — bozor'ning maʼlumot jadvallari (migrations/). goose_db_version alohida: Version maydoni.
// Nomlar SQL matniga qoʻshiladi, shuning uchun faqat shu roʻyxatdan keladi, hech qachon tashqaridan emas.
var tables = []string{"users", "products", "orders", "order_items", "sessions", "jobs", "idempotency_keys", "outbox", "processed_webhooks"} // jobs: GB-9.01, idempotency_keys: GB-9.03, outbox: GB-9.04, processed_webhooks: GB-9.05

// snapshot — bitta bazaning holati.
type snapshot struct {
	Rows    map[string]int64 // jadval → qatorlar soni; jadval bazada yoʻq boʻlsa, kaliti ham yoʻq
	Version int64            // goose_db_version'dagi oxirgi qoʻllangan migratsiya (GB-5.06)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "xato:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	srcURL, dstURL := os.Getenv("DATABASE_URL"), os.Getenv("TIKLASH_URL")
	if srcURL == "" || dstURL == "" {
		return errors.New("DATABASE_URL va TIKLASH_URL kerak: avval set -a; . ./.env; set +a")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	src, err := snapshotOf(ctx, srcURL)
	if err != nil {
		return fmt.Errorf("asl baza: %w", err)
	}
	dst, err := snapshotOf(ctx, dstURL)
	if err != nil {
		return fmt.Errorf("tiklangan baza: %w", err)
	}
	for _, t := range tables {
		fmt.Fprintf(w, "%-12s %8s %8s\n", t, rows(src, t), rows(dst, t))
	}
	fmt.Fprintf(w, "%-12s %8d %8d\n", "migratsiya", src.Version, dst.Version)
	if diffs := compare(src, dst); len(diffs) > 0 {
		for _, d := range diffs {
			fmt.Fprintln(w, "FARQ:", d)
		}
		return fmt.Errorf("tiklash toʻliq emas: %d ta farq", len(diffs))
	}
	fmt.Fprintln(w, "tiklash toʻgʻri")
	return nil
}

// rows — jadvaldagi qatorlar soni matn sifatida; jadval yoʻq boʻlsa «yoʻq».
func rows(s snapshot, table string) string {
	n, ok := s.Rows[table]
	if !ok {
		return "yoʻq"
	}
	return fmt.Sprint(n)
}

// snapshotOf url'dagi bazaga ulanadi va takeSnapshot'ni chaqiradi.
func snapshotOf(ctx context.Context, url string) (snapshot, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return snapshot{}, err
	}
	defer pool.Close()
	return takeSnapshot(ctx, pool)
}

// takeSnapshot har jadvaldagi qatorlarni sanaydi va oxirgi migratsiyani oʻqiydi. Hamma soʻrov bitta read-only
// tranzaksiyada (REPEATABLE READ): sonlar bazaning bir lahzadagi holati, soʻrovlar orasida yozilgan qator aralashmaydi.
func takeSnapshot(ctx context.Context, pool *pgxpool.Pool) (snapshot, error) {
	s := snapshot{Rows: map[string]int64{}}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return s, err
	}
	defer tx.Rollback(ctx) // faqat oʻqidik: Commit kerak emas
	exists, err := existingTables(ctx, tx)
	if err != nil {
		return s, err
	}
	for _, t := range tables {
		if !exists[t] {
			continue // jadval bazada yoʻq: Rows'da kaliti ham yoʻq
		}
		var n int64
		// Jadval nomi SQL matniga qoʻshiladi: Identifier uni qoʻshtirnoqqa olib, xavfsiz qiladi.
		q := "SELECT count(*) FROM " + pgx.Identifier{t}.Sanitize()
		if err := tx.QueryRow(ctx, q).Scan(&n); err != nil {
			return s, fmt.Errorf("%s: %w", t, err)
		}
		s.Rows[t] = n
	}
	err = tx.QueryRow(ctx,
		"SELECT max(version_id) FROM goose_db_version WHERE is_applied").Scan(&s.Version)
	if err != nil {
		return s, fmt.Errorf("goose_db_version: %w", err)
	}
	return s, nil
}

// existingTables — joriy sxemadagi (odatda public; testlarda pgtest sxemasi) jadvallar nomlari. pg_tables katalogi
// huquqqa qaramay hamma jadvalni koʻrsatadi (information_schema.tables esa faqat huquqi borlarini): oddiy rol bilan
// ulanganda ham «yoʻq» faqat haqiqatan yoʻq jadvalga chiqadi. Yoʻq jadvalni count(*) bilan sinab koʻrish boʻlmaydi:
// tranzaksiya ichida xato bergan soʻrov butun tranzaksiyani toʻxtatadi (keyingi soʻrovlar ham xato beradi).
func existingTables(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	rows, err := tx.Query(ctx,
		"SELECT tablename FROM pg_tables WHERE schemaname = current_schema()")
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m, nil
}

// compare src (asl) va dst (tiklangan) holatlarini solishtiradi va farqlar roʻyxatini qaytaradi.
// Boʻsh roʻyxat — tiklash toʻgʻri. Har farq bitta qator, tables tartibida, migratsiya oxirida:
//
//	"orders: asl 200002, tiklangan 41"     — qatorlar soni boshqa
//	"orders: tiklangan bazada yoʻq"        — jadval aslida bor, tiklanganda yoʻq
//	"migratsiya: asl 7, tiklangan 6"       — sxema boshqa versiyada
func compare(src, dst snapshot) []string {
	var diffs []string
	for _, t := range tables {
		n, ok := src.Rows[t]
		if !ok {
			continue // aslida ham yoʻq: solishtiradigan narsa yoʻq
		}
		m, ok := dst.Rows[t]
		if !ok {
			diffs = append(diffs, fmt.Sprintf("%s: tiklangan bazada yoʻq", t))
			continue
		}
		if n != m {
			diffs = append(diffs, fmt.Sprintf("%s: asl %d, tiklangan %d", t, n, m))
		}
	}
	if src.Version != dst.Version {
		diffs = append(diffs, fmt.Sprintf("migratsiya: asl %d, tiklangan %d", src.Version, dst.Version))
	}
	return diffs
}
