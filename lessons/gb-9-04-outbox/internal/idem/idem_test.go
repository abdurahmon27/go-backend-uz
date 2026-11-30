package idem_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abdurahmon27/bozor/internal/idem"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Jasur — seed.sql'dagi ikkinchi foydalanuvchi.
const jasur = 2

var body = []byte(`{"items":[{"product_id":3,"quantity":1}]}`)

// finish — c'ni alohida transaction'da Finish qiladi (commit=false: ROLLBACK).
func finish(t *testing.T, pool *pgxpool.Pool, c idem.Claim, commit bool) error {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	err = c.Finish(ctx, tx, idem.Response{Code: 201, Body: []byte("{\"id\":43}\n")})
	if err == nil && commit {
		err = tx.Commit(ctx)
	}
	return err
}

func TestBeginFinish(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	h := idem.Hash(body)

	c, saved, err := idem.Begin(ctx, pool, jasur, "k1", h)
	if saved != nil || err != nil {
		t.Fatalf("yangi kalit: Begin = %v, %v; kutilgan nil, nil", saved, err)
	}
	// Birinchi soʻrov hali tugamagan: nusxa 409.
	if _, _, err := idem.Begin(ctx, pool, jasur, "k1", h); !errors.Is(err, idem.ErrInProgress) {
		t.Fatalf("jarayondagi kalit: Begin xatosi %v; kutilgan ErrInProgress", err)
	}
	// Natija transaction ichida yoziladi; ROLLBACK boʻlsa, kalit «jarayonda» qoladi.
	if err := finish(t, pool, c, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := idem.Begin(ctx, pool, jasur, "k1", h); !errors.Is(err, idem.ErrInProgress) {
		t.Fatalf("ROLLBACK'dan keyin: %v; kutilgan ErrInProgress (javob saqlanmagan)", err)
	}
	if err := finish(t, pool, c, true); err != nil {
		t.Fatal(err)
	}
	_, saved, err = idem.Begin(ctx, pool, jasur, "k1", h)
	if err != nil || saved == nil || saved.Code != 201 || string(saved.Body) != "{\"id\":43}\n" {
		t.Fatalf("takror: Begin = %+v, %v; kutilgan saqlangan 201 javob", saved, err)
	}
	if _, _, err := idem.Begin(ctx, pool, jasur, "k1", idem.Hash([]byte("boshqa"))); !errors.Is(err, idem.ErrMismatch) {
		t.Fatalf("boshqa body: %v; kutilgan ErrMismatch", err)
	}
	// Release «tayyor» qatorga tegmaydi.
	if err := c.Release(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, saved, _ := idem.Begin(ctx, pool, jasur, "k1", h); saved == nil {
		t.Fatal("Release «tayyor» javobni oʻchirib yubordi")
	}
	// «jarayonda» kalitni esa oʻchiradi: keyin kalit yana yangi.
	c2, _, _ := idem.Begin(ctx, pool, jasur, "k2", h)
	c2.Release(ctx, pool)
	if _, saved, err := idem.Begin(ctx, pool, jasur, "k2", h); saved != nil || err != nil {
		t.Fatalf("Release'dan keyin: %v, %v; kutilgan yangi kalit", saved, err)
	}
}

func TestCleanup(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	idem.Begin(ctx, pool, jasur, "eski", idem.Hash(nil))
	idem.Begin(ctx, pool, jasur, "yangi", idem.Hash(nil))
	age(t, pool, "eski", -time.Second)
	n, err := idem.Cleanup(ctx, pool)
	if err != nil || n != 1 {
		t.Fatalf("Cleanup = %d, %v; kutilgan 1 (faqat muddati oʻtgan)", n, err)
	}
}

// age — kalitning expires_at'ini hozir + d qiladi (d < 0: muddati oʻtgan).
func age(t *testing.T, pool *pgxpool.Pool, key string, d time.Duration) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		"UPDATE idempotency_keys SET expires_at = now() + $2::interval WHERE key = $1", key, d)
	if err != nil {
		t.Fatal(err)
	}
}

// TestBeginExpired — VAZIFA (TASK.md): muddati oʻtgan kalit yoʻq kalit hisoblanadi.
func TestBeginExpired(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	h1 := idem.Hash([]byte("birinchi"))
	h2 := idem.Hash([]byte("ikkinchi"))

	// 1. Jarayon buyurtma oʻrtasida oʻldi: kalit «jarayonda» qoldi, Lease oʻtdi.
	stale, _, _ := idem.Begin(ctx, pool, jasur, "oldi", h1)
	age(t, pool, "oldi", -time.Second)
	fresh, saved, err := idem.Begin(ctx, pool, jasur, "oldi", h1)
	if errors.Is(err, idem.ErrInProgress) {
		t.Fatalf("Lease oʻtgan «jarayonda» kalit: Begin → 409 (ErrInProgress); kutilgan nil, nil — kalitni qaytadan egallash. " +
			"Hozir jarayon oʻlsa, mijoz shu kalit bilan Cleanup'gacha 409 oladi")
	} else if saved != nil || err != nil {
		t.Fatalf("Lease oʻtgan «jarayonda» kalit: Begin = %v, %v; kutilgan nil, nil", saved, err)
	}
	// Kalit endi yangi soʻrovniki: eski soʻrov (kechikib tirilgan) unga tegolmaydi.
	if err := finish(t, pool, stale, true); !errors.Is(err, idem.ErrLost) {
		t.Errorf("eski egasining Finish'i: %v; kutilgan ErrLost (claim = excluded.claim yangilanmagan)", err)
	}
	if err := stale.Release(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := finish(t, pool, fresh, true); err != nil {
		t.Errorf("yangi egasining Finish'i: %v; kutilgan nil (eski egasining Release'i uni oʻchirmasligi kerak)", err)
	}

	// 2. Tayyor javobning TTL'i oʻtdi: kalit yangi soʻrovniki (Stripe: «We generate a new request if a key is reused
	// after the original is pruned»), boshqa body bilan ham — 422 emas.
	c, _, _ := idem.Begin(ctx, pool, jasur, "eski", h1)
	finish(t, pool, c, true)
	age(t, pool, "eski", -time.Second)
	_, saved, err = idem.Begin(ctx, pool, jasur, "eski", h2)
	if saved != nil || err != nil {
		t.Errorf("TTL oʻtgan kalit, boshqa body: Begin = %v, %v; kutilgan nil, nil (yangi soʻrov)", saved, err)
	}

	// Egallangan qator yangilangan boʻlishi kerak: yangi hash, «jarayonda», javobsiz, muddati oldinda.
	var (
		status string
		hash   []byte
		code   *int
		alive  bool
	)
	err = pool.QueryRow(ctx, `
		SELECT status, request_hash, response_code, expires_at > now()
		FROM idempotency_keys WHERE user_id = $1 AND key = 'eski'`, jasur).Scan(&status, &hash, &code, &alive)
	if err != nil {
		t.Fatal(err)
	}
	if status != "jarayonda" || string(hash) != string(h2) || code != nil || !alive {
		t.Errorf("egallangan kalit: status %q, yangi hash %v, response_code NULL %v, muddati oldinda %v; "+
			"kutilgan «jarayonda», true, true, true (ON CONFLICT … DO UPDATE SET … hammasini yangilasin)",
			status, string(hash) == string(h2), code == nil, alive)
	}

	// 3. Muddati oʻtmagan kalitlar avvalgidek: «jarayonda» → 409.
	idem.Begin(ctx, pool, jasur, "tirik", h1)
	if _, _, err := idem.Begin(ctx, pool, jasur, "tirik", h1); !errors.Is(err, idem.ErrInProgress) {
		t.Errorf("muddati oʻtmagan «jarayonda» kalit: %v; kutilgan ErrInProgress — tirik soʻrovni egallab boʻlmaydi", err)
	}
}
