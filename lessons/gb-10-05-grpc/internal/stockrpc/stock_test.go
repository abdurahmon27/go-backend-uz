package stockrpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
	"github.com/abdurahmon27/bozor/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func TestUnary(t *testing.T) {
	local, err := StartLocal(Fixture{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(local.Close)
	for _, tc := range []struct {
		id   int64
		code codes.Code
	}{{150, codes.OK}, {0, codes.InvalidArgument}, {-1, codes.InvalidArgument}, {999, codes.NotFound}} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		reply, err := local.Client.GetStock(ctx, &pb.GetStockRequest{ProductId: tc.id})
		cancel()
		if status.Code(err) != tc.code {
			t.Fatalf("id=%d: %s kerak, hozir %v", tc.id, tc.code, err)
		}
		if err == nil && (reply.GetProductId() != 150 || reply.GetStock() != 7) {
			t.Fatalf("qoldiq javobi noto'g'ri: %v", reply)
		}
	}
}
func TestDeadline(t *testing.T) {
	local, err := StartLocal(Fixture{Delay: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(local.Close)
	// Warm the transport with a generous limit so this checks handler cancellation.
	warm, done := context.WithTimeout(context.Background(), time.Second)
	_, err = local.Client.GetStock(warm, &pb.GetStockRequest{ProductId: 150})
	done()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = local.Client.GetStock(ctx, &pb.GetStockRequest{ProductId: 150})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("muddat tugaganda DeadlineExceeded kerak: %v", err)
	}
}
func TestWire(t *testing.T) {
	message := &pb.GetStockResponse{ProductId: 150, Stock: 7}
	data, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("% x", data) != "08 96 01 10 07" {
		t.Fatalf("besh bayt kutilgan: % x", data)
	}
	var old pb.GetStockResponse
	if err := proto.Unmarshal([]byte{0x08, 0x96, 0x01, 0x10, 0x07}, &old); err != nil {
		t.Fatal(err)
	}
	if old.GetProductId() != 150 || old.GetStock() != 7 {
		t.Fatal("raqamlar bilan o'qish buzildi")
	}
}
func TestRPCError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code codes.Code
	}{
		{fmt.Errorf("wrapped: %w", store.ErrNotFound), codes.NotFound},
		{fmt.Errorf("wrapped: %w", ErrUnavailable), codes.Unavailable},
		{fmt.Errorf("wrapped: %w", context.DeadlineExceeded), codes.DeadlineExceeded},
		{context.Canceled, codes.Canceled}, {fmt.Errorf("SQL secret detail"), codes.Internal},
	} {
		err := rpcError(tc.err)
		if status.Code(err) != tc.code {
			t.Fatalf("%s kerak: %v", tc.code, err)
		}
		if status.Convert(err).Message() == tc.err.Error() && tc.code == codes.Internal {
			t.Fatal("ichki tafsilot chiqmasin")
		}
	}
}
func TestHTTPTask(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure error
		code    int
	}{
		{"uzilish", fmt.Errorf("wrapped: %w", ErrUnavailable), http.StatusServiceUnavailable},
		{"deadline", context.DeadlineExceeded, http.StatusGatewayTimeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local, err := StartLocal(Fixture{Failure: tc.failure})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(local.Close)
			response, err := local.HTTPClient.Get(local.URL + "/stock/150")
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tc.code {
				t.Errorf("TASK.md: %s uchun HTTP %d bo'lishi kerak, hozir %d", tc.name, tc.code, response.StatusCode)
			}
		})
	}
}
func TestHTTPParity(t *testing.T) {
	local, err := StartLocal(Fixture{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(local.Close)
	response, err := local.HTTPClient.Get(local.URL + "/stock/150")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var got StockJSON
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got != (StockJSON{150, 7}) {
		t.Fatalf("JSON va RPC bir xil bo'lsin: %+v", got)
	}
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Fatal(err)
	}
}

func TestRenumberOldReader(t *testing.T) {
	var old pb.GetStockResponse
	// Same product_id but stock now has tag 3. The old schema ignores field 3.
	if err := proto.Unmarshal([]byte{0x08, 0x96, 0x01, 0x18, 0x07}, &old); err != nil {
		t.Fatal(err)
	}
	if old.GetStock() != 0 {
		t.Fatalf("eski reader stockni nol ko'rishi kerak: %d", old.GetStock())
	}
}
func TestUnknownTextStaysInternal(t *testing.T) {
	err := fmt.Errorf("Unavailable, DeadlineExceeded: faqat matn")
	if got := HTTPStatus(err); got != http.StatusInternalServerError {
		t.Fatalf("noma'lum matn HTTP 500 bo'lsin, hozir %d", got)
	}
}

func TestHTTPStatusPreserves(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{nil, http.StatusOK},
		{status.Error(codes.InvalidArgument, "id xato"), http.StatusBadRequest},
		{fmt.Errorf("wrapped: %w", status.Error(codes.NotFound, "yo'q")), http.StatusNotFound},
		{status.Error(codes.Internal, "ichki tafsilot"), http.StatusInternalServerError},
		{status.Error(codes.PermissionDenied, "ruxsat yo'q"), http.StatusInternalServerError},
	} {
		if got := HTTPStatus(tc.err); got != tc.want {
			t.Errorf("mavjud xarita saqlansin: HTTP %d kerak, hozir %d", tc.want, got)
		}
	}
}
func TestContextDetailsStayPrivate(t *testing.T) {
	for _, cause := range []error{context.DeadlineExceeded, context.Canceled} {
		local, err := StartLocal(Fixture{Failure: fmt.Errorf("SQL private_table secret-token=example: %w", cause)})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_, callErr := local.Client.GetStock(ctx, &pb.GetStockRequest{ProductId: 150})
		cancel()
		local.Close()
		want := codes.DeadlineExceeded
		if cause == context.Canceled {
			want = codes.Canceled
		}
		if status.Code(callErr) != want {
			t.Fatalf("context kodi saqlansin: %v", callErr)
		}
		if strings.Contains(callErr.Error(), "private_table") || strings.Contains(callErr.Error(), "secret-token") {
			t.Fatalf("ichki tafsilot mijozga chiqmasin: %v", callErr)
		}
	}
}

type observedReader struct{ stopped chan struct{} }

func (r observedReader) Get(ctx context.Context, id int64) (store.Product, error) {
	if id == 150 {
		return (Fixture{}).Get(ctx, id)
	}
	product, err := (Fixture{Delay: 200 * time.Millisecond}).Get(ctx, id)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		close(r.stopped)
	}
	return product, err
}
func TestServerObservesCancellation(t *testing.T) {
	stopped := make(chan struct{})
	local, err := StartLocal(observedReader{stopped})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(local.Close)
	warm, done := context.WithTimeout(context.Background(), time.Second)
	_, err = local.Client.GetStock(warm, &pb.GetStockRequest{ProductId: 150})
	done()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = local.Client.GetStock(ctx, &pb.GetStockRequest{ProductId: 151})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("DeadlineExceeded kerak: %v", err)
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("server Reader ctx.Done signaliga javob berishi kerak")
	}
}

func TestHTTPTaskOrderPreview(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fixture Fixture
		id      int64
		want    int
	}{
		{"qoldiq", Fixture{}, 150, http.StatusOK},
		{"id", Fixture{}, 0, http.StatusBadRequest},
		{"topilmadi", Fixture{}, 999, http.StatusNotFound},
		{"uzilish", Fixture{Failure: ErrUnavailable}, 150, http.StatusServiceUnavailable},
		{"deadline", Fixture{Delay: 200 * time.Millisecond}, 150, http.StatusGatewayTimeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local, err := StartLocal(tc.fixture)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(local.Close)
			warm, done := context.WithTimeout(context.Background(), time.Second)
			_, err = local.Client.GetStock(warm, &pb.GetStockRequest{ProductId: 150})
			done()
			// An unavailable fixture deliberately fails warmup, but opens the transport.
			if err != nil && tc.fixture.Failure == nil {
				t.Fatal(err)
			}
			got, code := OrderPreview(context.Background(), local.Client, tc.id)
			if code != tc.want {
				t.Fatalf("TASK.md: OrderPreview %s uchun HTTP %d bo'lishi kerak, hozir %d", tc.name, tc.want, code)
			}
			if code == http.StatusOK && got != (StockJSON{150, 7}) {
				t.Fatalf("TASK.md: OrderPreview haqiqiy RPC qoldig'ini qaytarsin, hozir %+v", got)
			}
		})
	}
	local, err := StartLocal(Fixture{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(local.Close)
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	_, code := OrderPreview(parent, local.Client, 150)
	if code != http.StatusInternalServerError {
		t.Fatalf("TASK.md: OrderPreview bekor qilingan parentni saqlasin, hozir HTTP %d", code)
	}
}
