// kesh — ajratilgan sxemada takrorlanadigan cache-aside laboratoriyasi.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/abdurahmon27/bozor"
	"github.com/abdurahmon27/bozor/internal/catalog"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

type counted struct {
	*store.Store
	queries atomic.Int64
}

func (r *counted) Card(ctx context.Context, id int64) (store.Card, error) {
	r.queries.Add(1)
	return r.Store.Card(ctx, id)
}
func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	mode := flag.String("tajriba", "olchov", "olchov, xato, poyga, tolp yoki versiya")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://bozor:bozor-lab@127.0.0.1:5597/bozor"
	}
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer admin.Close()
	if err := admin.Ping(ctx); err != nil {
		return fmt.Errorf("avval docker compose up -d --wait db redis: %w", err)
	}
	schema := fmt.Sprintf("gb907_%d", time.Now().UnixNano())
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	if err != nil {
		return err
	}
	defer func() { _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); check(err) }()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return err
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.MaxConns = 32
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	provider, err := bozor.NewProvider(db)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, bozor.SeedSQL, pgx.QueryExecModeSimpleProtocol)
	if err != nil {
		return err
	}
	st := store.New(pool)
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6397", ContextTimeoutEnabled: true, MaxRetries: -1, DialTimeout: 100 * time.Millisecond, ReadTimeout: 100 * time.Millisecond, WriteTimeout: 100 * time.Millisecond})
	defer client.Close()
	backend := catalog.Redis{Client: client, Prefix: schema + ":"}
	defer backend.Del(context.Background(), catalog.Key(1))
	switch *mode {
	case "olchov":
		check(client.Ping(ctx).Err())
		for _, name := range []string{"DB", "map", "Redis"} {
			r := &counted{Store: st}
			var get func(context.Context, int64) (store.Card, error) = r.Card
			if name != "DB" {
				var b catalog.Backend = catalog.NewMemory()
				if name == "Redis" {
					b = backend
				}
				s := &catalog.Service{Repo: r, Cache: b}
				get = s.Get
			}
			measure(name, get, &r.queries)
		}
	case "xato":
		m := catalog.NewMemory()
		s := &catalog.Service{Repo: st, Cache: m}
		old, err := s.Get(ctx, 1)
		check(err)
		check(st.UpdatePrice(ctx, 1, old.Price+100))
		got, err := s.Get(ctx, 1)
		check(err)
		fmt.Printf("DEL yoq: DB=%d cache=%d\n", old.Price+100, got.Price)
		// Tuzatish DB'dan KEYIN invalidation: aynan videodagi 3 qator.
		s.Invalidate(ctx, 1)
		got, err = s.Get(ctx, 1)
		check(err)
		fmt.Printf("DEL bor: DB=%d cache=%d\n", old.Price+100, got.Price)
	case "poyga":
		m := catalog.NewMemory()
		s := &catalog.Service{Repo: st, Cache: m}
		// Kanal barrier: SELECT tugadi, eski PUT esa hali boshlanmadi.
		read := make(chan store.Card)
		resume := make(chan struct{})
		done := make(chan struct{})
		go func() {
			defer close(done)
			until := time.Now().Add(catalog.MaxAge)
			old, err := st.Card(ctx, 1)
			check(err)
			read <- old
			<-resume
			m.Put(ctx, catalog.Key(1), old, until)
		}()
		old := <-read
		check(st.UpdatePrice(ctx, 1, old.Price+100))
		s.Invalidate(ctx, 1)
		close(resume)
		<-done
		got, err := s.Get(ctx, 1)
		check(err)
		fmt.Printf("SELECT eski -> COMMIT -> DEL -> SET eski\nDB=%d cache=%d\n", old.Price+100, got.Price)
	case "tolp":
		// Muddati tugagan kalit: 32 ta bir vaqtdagi miss. Ikkala tajribada ham haqiqiy SELECT.
		for _, fixed := range []bool{false, true} {
			cache := catalog.NewMemory()
			expiry := time.Now().Add(10 * time.Millisecond)
			cache.Put(ctx, catalog.Key(1), store.Card{ID: 1}, expiry)
			<-time.After(time.Until(expiry))
			if _, ok := cache.Get(ctx, catalog.Key(1)); ok {
				return fmt.Errorf("TTL tugamadi")
			}
			var calls atomic.Int64
			var wg sync.WaitGroup
			start := make(chan struct{})
			release := make(chan struct{})
			var group singleflight.Group
			read := func() (any, error) {
				if c, ok := cache.Get(ctx, catalog.Key(1)); ok {
					return c, nil
				}
				calls.Add(1)
				until := time.Now().Add(catalog.MaxAge)
				c, err := st.Card(ctx, 1)
				wg.Done()
				<-release
				if err == nil {
					cache.Put(ctx, catalog.Key(1), c, until)
				}
				return c, err
			}
			if !fixed {
				wg.Add(32)
				var end sync.WaitGroup
				end.Add(32)
				for i := 0; i < 32; i++ {
					go func() { defer end.Done(); <-start; _, err := read(); check(err) }()
				}
				close(start)
				wg.Wait()
				close(release)
				end.Wait()
			} else {
				wg.Add(1)
				results := make([]<-chan singleflight.Result, 32)
				for i := range results {
					results[i] = group.DoChan(catalog.Key(1), read)
				}
				wg.Wait()
				close(release)
				for _, ch := range results {
					check((<-ch).Err)
				}
			}
			fmt.Printf("singleflight=%t DB=%d\n", fixed, calls.Load())
		}
	case "versiya":
		// Alternativ strategiya: yangi versiya DB'da narx bilan bir COMMIT'da oshadi.
		_, err := pool.Exec(ctx, "ALTER TABLE products ADD COLUMN cache_version bigint NOT NULL DEFAULT 1")
		check(err)
		var old store.Card
		var version int64
		check(pool.QueryRow(ctx, "SELECT id, name, price, cache_version FROM products WHERE id=$1", 1).Scan(&old.ID, &old.Name, &old.Price, &version))
		_, err = pool.Exec(ctx, "UPDATE products SET price=price+100, cache_version=cache_version+1 WHERE id=$1", 1)
		check(err)
		m := catalog.NewMemory()
		m.Put(ctx, fmt.Sprintf("catalog:1:v%d", version), old, time.Now().Add(catalog.MaxAge))
		check(pool.QueryRow(ctx, "SELECT cache_version FROM products WHERE id=$1", 1).Scan(&version))
		_, hit := m.Get(ctx, fmt.Sprintf("catalog:1:v%d", version))
		fmt.Printf("joriy versiya=%d joriy kalit hit=%t\n", version, hit)
	default:
		return fmt.Errorf("tajriba nomi notoʻgʻri")
	}
	return nil
}
func measure(name string, get func(context.Context, int64) (store.Card, error), queries *atomic.Int64) {
	// Mahsulot bir xil; generator va API handler shu jarayonda, TCP loopback orqali.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		card, err := get(r.Context(), 1)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Fprintf(w, "%d %s %d", card.ID, card.Name, card.Price)
	}))
	defer server.Close()
	transport := &http.Transport{MaxIdleConns: 32, MaxIdleConnsPerHost: 32}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second}
	const n = 800
	const concurrency = 16
	times := make([]time.Duration, n)
	var next atomic.Int64
	var failed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				idx := int(next.Add(1)) - 1
				if idx >= n {
					return
				}
				start := time.Now()
				resp, err := client.Get(server.URL + "/catalog/1")
				if err != nil {
					failed.Add(1)
				} else {
					_, err := io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					if err != nil || resp.StatusCode != 200 {
						failed.Add(1)
					}
				}
				times[idx] = time.Since(start)
			}
		}()
	}
	wg.Wait()
	if failed.Load() != 0 {
		panic(fmt.Sprintf("yuk sinovida %d xato", failed.Load()))
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	pct := func(p float64) float64 {
		return float64(times[int(math.Ceil(float64(n)*p))-1]) / float64(time.Millisecond)
	}
	fmt.Printf("%s p50=%.3fms p99=%.3fms DB=%d xato=%d\n", name, pct(.5), pct(.99), queries.Load(), failed.Load())
}
