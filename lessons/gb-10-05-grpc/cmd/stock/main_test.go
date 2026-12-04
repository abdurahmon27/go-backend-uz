package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"

	"github.com/abdurahmon27/bozor/internal/stockrpc"
)

func TestSourceError(t *testing.T) {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		original := fmt.Errorf("query start: %w", cause)
		got := sourceError(original)
		if !errors.Is(got, cause) || errors.Is(got, stockrpc.ErrUnavailable) {
			t.Fatalf("context sababi saqlansin: %v", got)
		}
	}
	network := &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}
	got := sourceError(network)
	if !errors.Is(got, stockrpc.ErrUnavailable) || !errors.Is(got, network) {
		t.Fatalf("transport sababi va Unavailable saqlansin: %v", got)
	}
	internal := errors.New("SQL bug")
	if got := sourceError(internal); got != internal {
		t.Fatalf("noma'lum SQL xato vaqtinchalik emas: %v", got)
	}
	if sourceError(nil) != nil {
		t.Fatal("nil xato nil qolsin")
	}
}
