package main

import (
	"github.com/abdurahmon27/bozor/internal/admission"
	"github.com/abdurahmon27/bozor/internal/notice"
	"net/http"
	"time"
)

// previewUnavailable avval sarlavha, keyin avvalgi problem+json kontraktini yozadi.
func previewUnavailable(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Retry-After", "1")
	writeProblem(w, newProblem(http.StatusServiceUnavailable, "Bildirishnoma xizmati vaqtincha band"))
}

func previewWork(client *notice.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := client.Preview(r.Context()); err != nil {
			previewUnavailable(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// protectPreview — TASK.md: shu next handler'ni umumiy sigʻim va muddat bilan oʻrang.
func protectPreview(next http.Handler, limit int, timeout time.Duration) http.Handler {
	return admission.New(limit, timeout, http.HandlerFunc(previewUnavailable)).Wrap(next)
}
