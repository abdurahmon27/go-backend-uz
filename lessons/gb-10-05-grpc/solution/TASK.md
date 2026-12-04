# Vazifa: deadline va status saqlangan ichki qoldiq klienti

Avval `internal/stockrpc/order_preview.go` ichidagi `OrderPreview(parent, client, id)`ni yozing:
1. `context.WithTimeout(parent, 50*time.Millisecond)` bilan child ctx yarating, `defer cancel()` qiling.
2. `client.GetStock(ctx, &pb.GetStockRequest{ProductId: id})` orqali haqiqiy unary RPC yuboring.
3. Xatoda bo‘sh `StockJSON` va `HTTPStatus(err)`, successda reply getterlaridan `ProductID`/`Stock` va `HTTPStatus(nil)` qaytaring.
`time` importi kerak; parentni `context.Background()` bilan almashtirmang. Bu read-only preview, rezerv emas.

Soʻng `internal/stockrpc/http_status.go` ichidagi `HTTPStatus(err error) int` funksiyasini tugating.
Mavjud `OK`, `InvalidArgument`, `NotFound` va nomaʼlum xatoning `500` holatlari qolsin.

- `codes.Unavailable` → `http.StatusServiceUnavailable` (`503`).
- `codes.DeadlineExceeded` → `http.StatusGatewayTimeout` (`504`).

Xato matnini solishtirmang: `status.Code(err)` transportdagi maʼnoni beradi.
`TestHTTPTaskOrderPreview` haqiqiy localhost gRPC chaqiruvi, 200ms server/50ms limit, bekor qilingan parent va payloadni tekshiradi.
`TestHTTPTask` haqiqiy localhost HTTP soʻrovini yuboradi; oʻralgan manba xatosi ham tekshiriladi.
Bu ichki stock adapterining xaritasi. Mavjud public bozor APIʼsining RFC 9457 xato tanasi oʻzgarmaydi.

Tekshirish (shu papkada):

```sh
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose up -d --wait db
go test ./...
```

Birinchi natijalarda OrderPreview uchun o‘zbekcha `HTTP 200 bo'lishi kerak, hozir 501` xabari va `TASK.md: uzilish uchun HTTP 503 bo'lishi kerak, hozir 500` va
`TASK.md: deadline uchun HTTP 504 bo'lishi kerak, hozir 500`. Done = barcha testlar oʻtadi.
Faqat ushbu mashqning tez tekshiruvi: `go test ./internal/stockrpc -run TestHTTPTask` (Postgres talab qilmaydi).

Ishoralar:
1. `switch`ning tekshiriladigan qiymati allaqachon yozilgan.
2. Har holatda tegishli `http.Status...` konstantasini qaytaring.
3. `nil` xato `codes.OK`: uni oʻzgartirmang. Test fayllarini oʻzgartirmang.
