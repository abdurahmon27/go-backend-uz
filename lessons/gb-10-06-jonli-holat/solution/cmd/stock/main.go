// stock exposes the existing Store.Get as an internal read-only gRPC service.
// Bound to loopback: insecure transport here is for the local lab only.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"github.com/abdurahmon27/bozor/internal/stockrpc"
	"github.com/abdurahmon27/bozor/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type database struct{ store *store.Store }

func (d database) Get(ctx context.Context, id int64) (store.Product, error) {
	product, err := d.store.Get(ctx, id)
	return product, sourceError(err)
}

// Preserve cancellation before classifying a concrete transport failure.
// "SafeToRetry" alone would say nothing about whether a failure is temporary.
func sourceError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var network *net.OpError
	if errors.As(err, &network) {
		return fmt.Errorf("%w: %w", stockrpc.ErrUnavailable, err)
	}
	return err
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	address := flag.String("addr", "127.0.0.1:19165", "faqat lokal listener")
	demo := flag.Bool("demo", false, "bazaga o'rniga o'zgarmas lokal fixture")
	flag.Parse()
	host, _, err := net.SplitHostPort(*address)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return fmt.Errorf("addr loopback IP bo'lsin")
	}
	var reader stockrpc.ProductReader = stockrpc.Fixture{}
	if !*demo {
		url := os.Getenv("DATABASE_URL")
		if url == "" {
			return fmt.Errorf("DATABASE_URL yo'q: README.md dagi lokal manzilni qo'ying yoki -demo ishlating")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pool, err := pgxpool.New(ctx, url)
		if err != nil {
			return err
		}
		defer pool.Close()
		if err := pool.Ping(ctx); err != nil {
			return err
		}
		reader = database{store.New(pool)}
	}
	listener, err := net.Listen("tcp", *address)
	if err != nil {
		return err
	}
	defer listener.Close()
	service := &stockrpc.Server{Reader: reader, Logger: slog.Default()}
	server := grpc.NewServer()
	pb.RegisterInventoryServer(server, service)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		timer := time.AfterFunc(2*time.Second, server.Stop)
		defer timer.Stop()
		server.GracefulStop()
	}()
	fmt.Println("stock", listener.Addr())
	err = server.Serve(listener)
	stop()
	<-done
	return err
}
