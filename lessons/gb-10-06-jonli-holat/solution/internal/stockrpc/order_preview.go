package stockrpc

import (
	"context"
	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"time"
)

func OrderPreview(parent context.Context, client pb.InventoryClient, id int64) (StockJSON, int) {
	ctx, cancel := context.WithTimeout(parent, 50*time.Millisecond)
	defer cancel()
	reply, err := client.GetStock(ctx, &pb.GetStockRequest{ProductId: id})
	if err != nil {
		return StockJSON{}, HTTPStatus(err)
	}
	return StockJSON{ProductID: reply.GetProductId(), Stock: reply.GetStock()}, HTTPStatus(nil)
}
