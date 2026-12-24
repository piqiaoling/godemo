package patterns

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFunctionalOptions(t *testing.T) {
	s := NewServer(":8080", WithTimeout(5*time.Second), WithDebug(true))
	if s.Addr != ":8080" || s.Timeout != 5*time.Second || !s.Debug {
		t.Fatalf("server = %+v", s)
	}
	def := NewServer(":9090")
	if def.Timeout != 30*time.Second || def.Debug {
		t.Fatalf("default = %+v", def)
	}
}

func TestMiddlewareChain(t *testing.T) {
	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), WithHeader("X-A", "1"), WithHeader("X-B", "2"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Header().Get("X-A") != "1" || w.Header().Get("X-B") != "2" {
		t.Fatalf("headers = %v", w.Header())
	}
}

func TestPubSub(t *testing.T) {
	bus := NewBus()
	ch, cancel := bus.Subscribe()
	bus.Publish("hello")
	if msg := <-ch; msg != "hello" {
		t.Fatalf("msg = %q", msg)
	}
	cancel()
	bus.Close()
}
