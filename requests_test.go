package gotiktoklive

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestSendRequestReusesHTTPConnections(t *testing.T) {
	var mu sync.Mutex
	var remoteAddrs []string
	var connHeaders []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		remoteAddrs = append(remoteAddrs, r.RemoteAddr)
		connHeaders = append(connHeaders, r.Header.Get("Connection"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	tt := &TikTok{
		c:            srv.Client(),
		infoHandler:  func(...interface{}) {},
		warnHandler:  func(...interface{}) {},
		debugHandler: func(...interface{}) {},
		errHandler:   func(...interface{}) {},
	}

	for i := range 2 {
		body, _, err := tt.sendRequest(&reqOptions{
			URI:      srv.URL,
			Endpoint: "/ping",
		}, nil)
		if err != nil {
			t.Fatalf("call %d sendRequest() error = %v", i+1, err)
		}
		if string(body) != "ok" {
			t.Fatalf("call %d body = %q, want %q", i+1, string(body), "ok")
		}
	}

	mu.Lock()
	defer mu.Unlock()
	if len(remoteAddrs) != 2 {
		t.Fatalf("got %d requests, want 2", len(remoteAddrs))
	}
	for i, h := range connHeaders {
		if strings.EqualFold(h, "close") {
			t.Fatalf("request %d sent Connection: %q, want reuse", i+1, h)
		}
	}
	if remoteAddrs[0] != remoteAddrs[1] {
		t.Fatalf("expected connection reuse (same RemoteAddr), got %q then %q", remoteAddrs[0], remoteAddrs[1])
	}
}
