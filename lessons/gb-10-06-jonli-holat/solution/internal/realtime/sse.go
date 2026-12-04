package realtime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/abdurahmon27/bozor/internal/store"
)

// ParseCursor is the TASK.md exercise. The server calls this before writing headers.
func ParseCursor(text string) (int64, error) {
	if text == "" {
		return 0, nil
	}
	for _, ch := range text {
		if ch < '0' || ch > '9' {
			return 0, ErrCursor
		}
	}
	id, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, ErrCursor
	}
	return id, nil
}

// WriteEvent emits a compact, one-line JSON payload taken from PostgreSQL jsonb.
// Event names are fixed, IDs are numeric: neither can inject an extra SSE field.
func WriteEvent(w http.ResponseWriter, e Event) error {
	_, err := fmt.Fprintf(w, "id: %d\nevent: order.status\ndata: %s\n\n", e.ID, e.Data)
	return err
}

type Handler struct {
	Source          Source
	Feed            *Feed
	OrderID, UserID int64 // lab identity, fixed by server; never taken from URL/query
	// Broken is an explicit local demonstration: omit Content-Type, not production configuration.
	Broken bool
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h.Source.Authorize(r.Context(), h.OrderID, h.UserID); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, store.ErrOrderNotFound) {
			status = http.StatusNotFound
		}
		http.Error(w, "buyurtma ochilmadi", status)
		return
	}
	after, err := ParseCursor(r.Header.Get("Last-Event-ID"))
	if err != nil {
		http.Error(w, "Last-Event-ID noto'g'ri", http.StatusBadRequest)
		return
	}
	if err := h.Source.ValidCursor(r.Context(), h.OrderID, after); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrCursor) {
			status = http.StatusConflict
		}
		http.Error(w, "cursor eskirgan yoki begona: holatni qayta o'qing", status)
		return
	}
	if !h.Broken {
		w.Header().Set("Content-Type", "text/event-stream")
	}
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)
	// A streaming handler uses per-write deadlines, not one absolute server WriteTimeout.
	send := func(write func() error) error {
		if err := rc.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return err
		}
		if err := write(); err != nil {
			return err
		}
		if err := rc.Flush(); err != nil {
			return err
		}
		return rc.SetWriteDeadline(time.Time{})
	}
	if err := send(func() error { _, err := fmt.Fprint(w, "retry: 1000\n\n"); return err }); err != nil {
		return
	}
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		changed := h.Feed.Changed()
		batch, err := h.Source.After(r.Context(), h.OrderID, after)
		if err != nil {
			return
		} // status already sent; close and let client replay
		for _, e := range batch {
			if err := send(func() error { return WriteEvent(w, e) }); err != nil {
				return
			}
			after = e.ID
		}
		if len(batch) == 64 {
			continue
		}
		select {
		case <-r.Context().Done():
			return
		case <-changed:
		case <-heartbeat.C:
			if err := send(func() error { _, err := fmt.Fprint(w, ": keepalive\n\n"); return err }); err != nil {
				return
			}
		}
	}
}

// EmptySource is only the connection-cost fixture: real SSE, no database workload.
type EmptySource struct{}

func (EmptySource) Authorize(context.Context, int64, int64) error        { return nil }
func (EmptySource) After(context.Context, int64, int64) ([]Event, error) { return nil, nil }
func (EmptySource) ValidCursor(_ context.Context, _ int64, id int64) error {
	if id != 0 {
		return ErrCursor
	}
	return nil
}
