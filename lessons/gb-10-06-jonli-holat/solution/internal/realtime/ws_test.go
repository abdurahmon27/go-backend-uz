package realtime

import (
	"context"
	"github.com/coder/websocket"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestActualWebSocket(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(Echo))
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+s.URL[4:], nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	if err := c.Write(ctx, websocket.MessageText, []byte("holat?")); err != nil {
		t.Fatal(err)
	}
	kind, data, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if kind != websocket.MessageText || string(data) != "holat?" {
		t.Fatalf("echo xabarni qaytarishi kerak: %q", data)
	}
	opts := &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{"https://begona.test"}}}
	bad, res, err := websocket.Dial(ctx, "ws"+s.URL[4:], opts)
	if bad != nil {
		bad.CloseNow()
	}
	if res != nil && res.Body != nil {
		res.Body.Close()
	}
	if err == nil {
		t.Fatal("begona Origin rad etilsin")
	}
}
