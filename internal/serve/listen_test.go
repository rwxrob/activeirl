package serve

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func get(t *testing.T, url string) string {
	t.Helper()
	var last error
	for i := 0; i < 50; i++ {
		resp, err := http.Get(url)
		if err == nil {
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			return string(b)
		}
		last = err
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("GET %s: %v", url, last)
	return ""
}

var hello = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "hello") })

func TestListenAllPrivate(t *testing.T) {
	port := freePort(t)
	go listenAll(fmt.Sprintf("private:%d", port), hello)
	if got := get(t, fmt.Sprintf("http://127.0.0.1:%d/", port)); got != "hello" {
		t.Errorf("got %q", got)
	}
}

func TestListenAllExplicit(t *testing.T) {
	port := freePort(t)
	go listenAll(fmt.Sprintf("127.0.0.1:%d", port), hello)
	if got := get(t, fmt.Sprintf("http://127.0.0.1:%d/", port)); got != "hello" {
		t.Errorf("got %q", got)
	}
}

func TestListenAllRefusesWildcardAndPublic(t *testing.T) {
	for _, spec := range []string{"0.0.0.0:18999", "[::]:18999", "8.8.8.8:18999"} {
		if err := listenAll(spec, hello); err == nil {
			t.Errorf("listenAll(%q) = nil, want an error", spec)
		}
	}
}
