package stockrpc

import (
	"context"
	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"time"
)

// Open creates a reusable local-lab channel. No network I/O until the first RPC.
func Open(addr string) (pb.InventoryClient, *grpc.ClientConn, error) {
	creds := insecure.NewCredentials()
	opts := grpc.WithTransportCredentials(creds)
	conn, err := grpc.NewClient(addr, opts)
	if err != nil {
		return nil, nil, err
	}
	client := pb.NewInventoryClient(conn)
	return client, conn, nil
}

// Call passes the parent's earlier deadline through to the server.
func Call(parent context.Context, client pb.InventoryClient, id int64, limit time.Duration) (*pb.GetStockResponse, error) {
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	reply, err := client.GetStock(ctx, &pb.GetStockRequest{ProductId: id})
	return reply, err
}
