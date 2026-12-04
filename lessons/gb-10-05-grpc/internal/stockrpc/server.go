// Package stockrpc adds a read-only internal stock contract to the existing bozor.
// The public order transaction still owns validation and the final stock decrement.
package stockrpc

import (
	"context"
	"errors"
	"log/slog"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"github.com/abdurahmon27/bozor/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ProductReader is implemented by the existing *store.Store and the local fixture.
type ProductReader interface {
	Get(context.Context, int64) (store.Product, error)
}

// ErrUnavailable means the adapter knows that its dependency is temporarily down.
// Unknown errors stay Internal, and their details are never sent to the client.
var ErrUnavailable = errors.New("qoldiq manbasi vaqtincha ishlamayapti")

type Server struct {
	pb.UnimplementedInventoryServer
	Reader ProductReader
	// Logger is configured by the long-running stock process; local demos stay quiet.
	Logger *slog.Logger
}

func (s *Server) GetStock(ctx context.Context, req *pb.GetStockRequest) (*pb.GetStockResponse, error) {
	if req.GetProductId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "product_id musbat bo'lsin")
	}
	product, err := s.Reader.Get(ctx, req.GetProductId())
	if err != nil {
		if s.Logger != nil {
			s.Logger.ErrorContext(ctx, "stock manbasi xatosi", "method", "GetStock", "product_id", req.GetProductId(), "err", err)
		}
		return nil, rpcError(err)
	}
	return &pb.GetStockResponse{ProductId: product.ID, Stock: int64(product.Stock)}, nil
}

func rpcError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "kutish muddati tugadi")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "chaqiruv bekor qilindi")
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "mahsulot topilmadi")
	case errors.Is(err, ErrUnavailable):
		return status.Error(codes.Unavailable, "qoldiq manbasi vaqtincha ishlamayapti")
	default:
		return status.Error(codes.Internal, "ichki xato")
	}
}
