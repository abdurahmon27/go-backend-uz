package stockrpc

import (
	"context"
	"net/http"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
)

// OrderPreview is the order flow's bounded internal RPC-to-HTTP read-only preview.
// TASK.md: call GetStock with a 50ms child context, then apply HTTPStatus.
func OrderPreview(parent context.Context, client pb.InventoryClient, id int64) (StockJSON, int) {
	return StockJSON{}, http.StatusNotImplemented
}
