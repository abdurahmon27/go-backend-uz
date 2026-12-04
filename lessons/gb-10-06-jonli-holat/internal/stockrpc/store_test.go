package stockrpc

import (
	"context"
	"github.com/abdurahmon27/bozor/internal/pgtest"
	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"github.com/abdurahmon27/bozor/internal/store"
	"testing"
	"time"
)

func TestStoreAdapter(t *testing.T) {
	pool := pgtest.New(t)
	local, err := StartLocal(store.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(local.Close)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	reply, err := local.Client.GetStock(ctx, &pb.GetStockRequest{ProductId: 1})
	if err != nil {
		t.Fatal(err)
	}
	if reply.GetProductId() != 1 || reply.GetStock() != 40 {
		t.Fatalf("haqiqiy bazada olma qoldig'i 40 bo'lsin: %v", reply)
	}
	t.Logf("haqiqiy Postgres: product_id=%d stock=%d", reply.GetProductId(), reply.GetStock())
}
