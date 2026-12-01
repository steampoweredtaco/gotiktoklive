package gotiktoklive

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newOfflineTestProxy(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDisableInterruptHandlerAndClose(t *testing.T) {
	srv := newOfflineTestProxy(t)

	tt, err := NewTikTok(
		DisableSigningLimitsValidation,
		DisableInterruptHandler,
		Proxy(srv.URL, true),
	)
	if err != nil {
		t.Fatalf("NewTikTok() error = %v", err)
	}

	if tt.sigChan != nil {
		t.Fatalf("tt.sigChan = %v, want nil when DisableInterruptHandler is set", tt.sigChan)
	}

	select {
	case <-tt.done():
		t.Fatal("tt.done() closed before Close()")
	default:
	}

	tt.Close()
	tt.Close() // idempotent

	select {
	case <-tt.done():
	case <-time.After(time.Second):
		t.Fatal("tt.done() did not close after Close()")
	}
}

func TestDefaultInterruptHandlerCleanedUpOnClose(t *testing.T) {
	srv := newOfflineTestProxy(t)

	tt, err := NewTikTok(
		DisableSigningLimitsValidation,
		Proxy(srv.URL, true),
	)
	if err != nil {
		t.Fatalf("NewTikTok() error = %v", err)
	}

	if tt.sigChan == nil {
		t.Fatal("tt.sigChan = nil, want non-nil by default")
	}
	if cap(tt.sigChan) < 1 {
		t.Fatalf("cap(tt.sigChan) = %d, want >= 1", cap(tt.sigChan))
	}

	tt.Close()

	select {
	case <-tt.done():
	case <-time.After(time.Second):
		t.Fatal("tt.done() did not close after Close()")
	}
}
