package main

import (
	"github.com/abdurahmon27/bozor/internal/catalog"
	"github.com/abdurahmon27/bozor/internal/store"
	"net/http"
)

// newMuxCached bir xil route va auth zanjiri, faqat ommaviy Card keshdan.
func newMux(st *store.Store, tolov ...[]byte) *http.ServeMux {
	return newMuxCached(st, &catalog.Service{Repo: st, Cache: catalog.NewMemory()}, tolov...)
}
func (a *api) catalogCard(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	card, err := a.catalog.Get(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, card)
}

type priceInput struct {
	Price int64 `json:"price"`
}

func (a *api) changePrice(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in priceInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if err := a.catalog.ChangePrice(r.Context(), id, in.Price); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
