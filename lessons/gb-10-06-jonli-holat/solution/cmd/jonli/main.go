// jonli is a loopback lab around the existing bozor Store and PostgreSQL outbox.
// Fixed user 1 / order 41 is a local fixture, never a replacement for session middleware.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	bozor "github.com/abdurahmon27/bozor"
	"github.com/abdurahmon27/bozor/internal/realtime"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	mode := flag.String("mode", "serve", "init, serve, pay, ship, ws")
	addr := flag.String("addr", "127.0.0.1:19166", "loopback listener")
	idle := flag.Bool("idle", false, "faqat SSE ulanish narxi: bazasiz fixture")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *mode == "ws" {
		c, _, err := websocket.Dial(ctx, "ws://"+*addr+"/ws", nil)
		if err != nil {
			return err
		}
		defer c.CloseNow()
		if err := c.Write(ctx, websocket.MessageText, []byte("holat?")); err != nil {
			return err
		}
		_, data, err := c.Read(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("echo: %s\n", data)
		return nil
	}
	var source realtime.Source = realtime.EmptySource{}
	if !*idle {
		url := os.Getenv("DATABASE_URL")
		if url == "" {
			return fmt.Errorf("DATABASE_URL yo'q: ./jonli.sh up ishlating")
		}
		pool, err := pgxpool.New(ctx, url)
		if err != nil {
			return err
		}
		defer pool.Close()
		if err := pool.Ping(ctx); err != nil {
			return err
		}
		s := store.New(pool)
		switch *mode {
		case "init":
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
			fmt.Println("tayyor: order 41, user 1")
			return nil
		case "pay":
			if err := s.MarkPaid(ctx, 41, 3600000); err != nil {
				return err
			}
			fmt.Println("holat: tolandi")
			return nil
		case "ship":
			if err := s.DispatchOrder(ctx, 41, 1); err != nil {
				return err
			}
			fmt.Println("holat: yuborildi")
			return nil
		}
		source = realtime.Postgres{Pool: pool}
	}
	host, _, err := net.SplitHostPort(*addr)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return fmt.Errorf("addr faqat loopback IP bo'lsin")
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	feed := realtime.NewFeed()
	go feed.Run(ctx, source, 41)
	mux := http.NewServeMux()
	mux.Handle("GET /orders/41/events", realtime.Handler{Source: source, Feed: feed, OrderID: 41, UserID: 1})
	mux.Handle("GET /broken", realtime.Handler{Source: source, Feed: feed, OrderID: 41, UserID: 1, Broken: true})
	mux.HandleFunc("GET /ws", realtime.Echo)
	if *idle {
		mux.HandleFunc("GET /cost", func(w http.ResponseWriter, r *http.Request) {
			runtime.GC() // measurement protocol: both baseline and loaded samples after GC
			json.NewEncoder(w).Encode(map[string]int{"goroutines": runtime.NumGoroutine(), "pid": os.Getpid()})
		})
	}
	server := http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
		_ = server.Close()
	}()
	fmt.Printf("jonli %s pid=%d\n", listener.Addr(), os.Getpid())
	err = server.Serve(listener)
	stop()
	<-done
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
