package realtime

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

// Echo is a loopback-only protocol example, not an authenticated order endpoint.
// Accept checks browser Origin by default. Never turn off that check to fix a client.
func Echo(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(1024)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	kind, data, err := c.Read(ctx)
	if err != nil {
		return
	}
	if err := c.Write(ctx, kind, data); err != nil {
		return
	}
	_ = c.Close(websocket.StatusNormalClosure, "tamom")
}
