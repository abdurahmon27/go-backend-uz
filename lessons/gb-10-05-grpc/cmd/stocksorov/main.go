// stocksorov is the order flow's read-only stock preview, not a reservation.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	address := flag.String("addr", "127.0.0.1:19055", "lokal stock manzili")
	id := flag.Int64("id", 150, "mahsulot ID")
	flag.Parse()
	conn, err := grpc.NewClient(*address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	client := pb.NewInventoryClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	reply, err := client.GetStock(ctx, &pb.GetStockRequest{ProductId: *id})
	if err != nil {
		return err
	}
	fmt.Printf("product_id=%d stock=%d\n", reply.GetProductId(), reply.GetStock())
	return nil
}
