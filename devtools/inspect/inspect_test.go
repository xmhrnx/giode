package inspect

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xmhrnx/giode/v2/ui/state"
)

func TestInspect(t *testing.T) {
	s := state.New(1)
	close := State("counter", s)
	defer close()
	if err := Fields()[0].Write("2"); err != nil || s.Get() != 2 {
		t.Fatal(err)
	}
	if err := Fields()[0].Write("bad"); err == nil || s.Get() != 2 {
		t.Fatal("invalid edit")
	}
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	c := http.Client{Transport: Transport{}}
	r, err := c.Get(server.URL + "/?secret=abc")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if e := Network()[0]; e.Host != r.Request.URL.Host || e.Status != "404" {
		t.Fatal(e)
	}
	for range 300 {
		Socket("wss://example.org", "receive", false, 2)
	}
	if len(Network()) != 256 {
		t.Fatal("unbounded history")
	}
}
