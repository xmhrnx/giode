package realtime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestEcho(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		kind, b, err := conn.Read(r.Context())
		if err == nil {
			conn.Write(r.Context(), kind, b)
		}
	}))
	defer s.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	c := Client{URL: "ws" + strings.TrimPrefix(s.URL, "http")}
	c.OnStatus = func(up bool, _ error) {
		if up {
			if err := c.Send(ctx, []byte("hello"), false); err != nil {
				t.Error(err)
			}
		}
	}
	var received string
	c.OnMessage = func(b []byte, _ bool) { received = string(b); cancel() }
	c.Run(ctx)
	if received != "hello" {
		t.Fatal(received)
	}
}
