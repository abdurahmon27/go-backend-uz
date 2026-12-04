// rpclab runs the optional stock lab with real TCP sockets and no database.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"github.com/abdurahmon27/bozor/internal/stockrpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	mode := "call"
	if len(os.Args) == 2 {
		mode = os.Args[1]
	}
	if mode == "wire" {
		message := &pb.GetStockResponse{ProductId: 150, Stock: 7}
		data, err := proto.Marshal(message)
		if err != nil {
			return err
		}
		jsonData, err := json.Marshal(stockrpc.StockJSON{ProductID: 150, Stock: 7})
		if err != nil {
			return err
		}
		fmt.Printf("hex: % x\nprotobuf: %d B\nJSON: %s\nJSON: %d B\n", data, len(data), jsonData, len(jsonData))
		return nil
	}
	if mode != "call" && mode != "deadline" && mode != "codes" {
		return fmt.Errorf("rejim: call, deadline, codes yoki wire")
	}
	fixture := stockrpc.Fixture{}
	if mode == "deadline" {
		fixture.Delay = 200 * time.Millisecond
	}
	local, err := stockrpc.StartLocal(fixture)
	if err != nil {
		return err
	}
	defer local.Close()
	if mode == "codes" {
		for _, id := range []int64{0, 999} {
			_, err := call(local.Client, id, time.Second)
			fmt.Printf("id=%d %s\n", id, status.Code(err))
		}
		offline, err := stockrpc.StartLocal(stockrpc.Fixture{Failure: stockrpc.ErrUnavailable})
		if err != nil {
			return err
		}
		defer offline.Close()
		_, err = call(offline.Client, 150, time.Second)
		fmt.Println("offline", status.Code(err))
		if status.Code(err) != codes.Unavailable {
			return fmt.Errorf("Unavailable kutilgan edi: %v", err)
		}
		return nil
	}
	// Warm the connection separately. An expired request must reach a live service.
	_, err = call(local.Client, 150, time.Second)
	if err != nil {
		return err
	}
	limit := time.Second
	if mode == "deadline" {
		limit = 20 * time.Millisecond
	}
	if mode == "call" {
		_, invalidErr := call(local.Client, 0, time.Second)
		if status.Code(invalidErr) != codes.InvalidArgument {
			return fmt.Errorf("InvalidArgument kutilgan: %v", invalidErr)
		}
		fmt.Println(status.Code(invalidErr))
	}
	reply, err := call(local.Client, 150, limit)
	if mode == "deadline" {
		if status.Code(err) != codes.DeadlineExceeded {
			return fmt.Errorf("DeadlineExceeded kutilgan edi: %v", err)
		}
		fmt.Println("DEADLINE_EXCEEDED")
		fmt.Println("server 200ms; client 20ms")
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Printf("product_id=%d stock=%d\n", reply.GetProductId(), reply.GetStock())
	return nil
}
func call(client pb.InventoryClient, id int64, limit time.Duration) (*pb.GetStockResponse, error) {
	return stockrpc.Call(context.Background(), client, id, limit)
}
