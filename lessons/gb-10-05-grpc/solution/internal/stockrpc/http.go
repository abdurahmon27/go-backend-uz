package stockrpc

import (
	"encoding/json"
	"net/http"
	"strconv"

	pb "github.com/abdurahmon27/bozor/internal/stockpb"
)

// StockJSON is deliberately encoding/json, not protobuf's ProtoJSON mapping.
// Both benchmark protocols return exactly the same two int64 values.
type StockJSON struct {
	ProductID int64 `json:"product_id"`
	Stock     int64 `json:"stock"`
}

func (s *Server) HTTP() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /stock/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if parseErr != nil {
			http.Error(w, "ID noto'g'ri", http.StatusBadRequest)
			return
		}
		reply, err := s.GetStock(r.Context(), &pb.GetStockRequest{ProductId: id})
		if err != nil {
			http.Error(w, http.StatusText(HTTPStatus(err)), HTTPStatus(err))
			return
		}
		data, err := json.Marshal(StockJSON{reply.GetProductId(), reply.GetStock()})
		if err != nil {
			http.Error(w, "ichki xato", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	})
	return mux
}
