package stockrpc

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"github.com/abdurahmon27/bozor/internal/store"
	"google.golang.org/grpc"
)

// Fixture makes the elective independent of Postgres. It never mutates stock.
// Delay and Failure are fixed before serving; handlers only read them.
type Fixture struct {
	Delay   time.Duration
	Failure error
}

func (f Fixture) Get(ctx context.Context, id int64) (store.Product, error) {
	if f.Delay > 0 {
		timer := time.NewTimer(f.Delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return store.Product{}, ctx.Err()
		case <-timer.C:
		}
	}
	if f.Failure != nil {
		return store.Product{}, f.Failure
	}
	if id != 150 {
		return store.Product{}, fmt.Errorf("ID %d: %w", id, store.ErrNotFound)
	}
	return store.Product{ID: 150, Name: "olma", Price: 1200000, Stock: 7}, nil
}

// Local owns both real loopback sockets and a reusable client connection.
type Local struct {
	Client     pb.InventoryClient
	Conn       *grpc.ClientConn
	URL        string
	server     *grpc.Server
	httpServer *http.Server
	transport  *http.Transport
	HTTPClient *http.Client
	grpcDone   chan struct{}
	httpDone   chan struct{}
}

func StartLocal(reader ProductReader) (*Local, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	httpListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		listener.Close()
		return nil, err
	}
	service := &Server{Reader: reader}
	server := grpc.NewServer()
	pb.RegisterInventoryServer(server, service)
	httpServer := &http.Server{Handler: service.HTTP(), ReadHeaderTimeout: time.Second}
	transport := &http.Transport{MaxIdleConnsPerHost: 1}
	client, conn, err := Open(listener.Addr().String())
	if err != nil {
		listener.Close()
		httpListener.Close()
		transport.CloseIdleConnections()
		return nil, err
	}
	local := &Local{Client: client, Conn: conn,
		URL: "http://" + httpListener.Addr().String(), server: server, httpServer: httpServer,
		transport: transport, HTTPClient: &http.Client{Transport: transport, Timeout: time.Second},
		grpcDone: make(chan struct{}), httpDone: make(chan struct{})}
	go func() { defer close(local.grpcDone); _ = server.Serve(listener) }()
	go func() { defer close(local.httpDone); _ = httpServer.Serve(httpListener) }()
	return local, nil
}

func (l *Local) Close() {
	_ = l.Conn.Close()
	l.server.Stop()
	_ = l.httpServer.Close()
	l.transport.CloseIdleConnections()
	<-l.grpcDone
	<-l.httpDone
}
