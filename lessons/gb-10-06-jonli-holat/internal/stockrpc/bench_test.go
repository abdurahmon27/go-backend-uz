package stockrpc

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
)

// One common benchmark name enables paired benchstat comparisons across files.
// Sequential, warmed, reused connections; both client+server allocations counted.
// No TLS, Postgres, compression, tracing, concurrency, p99 or cross-host claim.
func BenchmarkUnary(b *testing.B) {
	mode := os.Getenv("RPC_BENCH")
	if mode != "grpc" && mode != "http" {
		b.Fatal("RPC_BENCH grpc yoki http bo'lsin")
	}
	local, err := StartLocal(Fixture{})
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(local.Close)
	invoke := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if mode == "grpc" {
			reply, err := local.Client.GetStock(ctx, &pb.GetStockRequest{ProductId: 150})
			if err != nil {
				return err
			}
			if reply.GetProductId() != 150 || reply.GetStock() != 7 {
				b.Fatal("RPC javobi noto'g'ri")
			}
			return nil
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, local.URL+"/stock/150", nil)
		if err != nil {
			return err
		}
		response, err := local.HTTPClient.Do(req)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode != 200 {
			b.Fatalf("HTTP %d", response.StatusCode)
		}
		var reply StockJSON
		if err := json.NewDecoder(response.Body).Decode(&reply); err != nil {
			return err
		}
		if reply != (StockJSON{150, 7}) {
			b.Fatal("JSON javobi noto'g'ri")
		}
		_, err = io.Copy(io.Discard, response.Body)
		return err
	}
	for range 50 {
		if err := invoke(); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := invoke(); err != nil {
			b.Fatal(err)
		}
	}
}
