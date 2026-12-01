package gotiktoklive

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"go.uber.org/ratelimit"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newTestTikTokWithTransport(rt roundTripFunc) *TikTok {
	jar, _ := cookiejar.New(nil)
	return &TikTok{
		c: &http.Client{
			Transport: rt,
			Jar:       jar,
		},
		mu:           &sync.Mutex{},
		infoHandler:  func(...interface{}) {},
		warnHandler:  func(...interface{}) {},
		debugHandler: func(...interface{}) {},
		errHandler:   func(...interface{}) {},
		signerUrl:    defaultSignerURL,
		clientName:   clientNameDefault,
		limiter:      ratelimit.NewUnlimited(),
	}
}

func TestTrackUserRejectsOfflineWithoutSigning(t *testing.T) {
	tests := []struct {
		name     string
		sigiJSON string
	}{
		{
			name:     "stale roomId with status 4",
			sigiJSON: `{"liveRoom":{"liveRoomUserInfo":{"user":{"id":"1","uniqueId":"tester","roomId":"12345","status":4},"liveRoom":{"status":4}}}}`,
		},
		{
			name:     "empty roomId",
			sigiJSON: `{"liveRoom":{"liveRoomUserInfo":{"user":{"id":"1","uniqueId":"tester","roomId":"","status":0},"liveRoom":{"status":0}}}}`,
		},
		{
			name:     "stale roomId with status 0",
			sigiJSON: `{"liveRoom":{"liveRoomUserInfo":{"user":{"id":"1","uniqueId":"tester","roomId":"12345","status":0},"liveRoom":{"status":0}}}}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var roomInfoCalls atomic.Int32
			var signerCalls atomic.Int32

			tt := newTestTikTokWithTransport(func(req *http.Request) (*http.Response, error) {
				switch {
				case strings.Contains(req.URL.Host, "eulerstream.com") || strings.Contains(req.URL.Path, urlSignReq):
					signerCalls.Add(1)
					return nil, fmt.Errorf("unexpected signer request: %s", req.URL.String())
				case strings.Contains(req.URL.Path, urlRoomInfo):
					roomInfoCalls.Add(1)
					return nil, fmt.Errorf("unexpected room/info request: %s", req.URL.String())
				case strings.Contains(req.URL.Path, "/live/"):
					html := fmt.Sprintf(`<html><body><script id="SIGI_STATE" type="application/json">%s</script></body></html>`, tc.sigiJSON)
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       io.NopCloser(strings.NewReader(html)),
					}, nil
				default:
					return nil, fmt.Errorf("unexpected request: %s", req.URL.String())
				}
			})

			live, err := tt.TrackUser("tester")
			if !errors.Is(err, ErrUserOffline) {
				t.Fatalf("TrackUser() error = %v, want ErrUserOffline", err)
			}
			if live != nil {
				t.Fatalf("TrackUser() live = %+v, want nil", live)
			}
			if got := signerCalls.Load(); got != 0 {
				t.Fatalf("signerCalls = %d, want 0", got)
			}
			if got := roomInfoCalls.Load(); got != 0 {
				t.Fatalf("roomInfoCalls = %d, want 0", got)
			}
		})
	}
}

func TestTrackRoomRejectsNonLiveStatusWithoutSigning(t *testing.T) {
	tests := []struct {
		name         string
		roomInfoBody string
	}{
		{
			name:         "aged-out room status 0",
			roomInfoBody: `{"data":{"status":0},"status_code":0}`,
		},
		{
			name:         "ended room status 4",
			roomInfoBody: `{"data":{"status":4},"status_code":0}`,
		},
		{
			name:         "nil room data",
			roomInfoBody: `{"data":null,"status_code":0}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var signerCalls atomic.Int32

			tt := newTestTikTokWithTransport(func(req *http.Request) (*http.Response, error) {
				switch {
				case strings.Contains(req.URL.Host, "eulerstream.com") || strings.Contains(req.URL.Path, urlSignReq):
					signerCalls.Add(1)
					return nil, fmt.Errorf("unexpected signer request: %s", req.URL.String())
				case strings.Contains(req.URL.Path, urlRoomInfo):
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       io.NopCloser(strings.NewReader(tc.roomInfoBody)),
					}, nil
				default:
					return nil, fmt.Errorf("unexpected request: %s", req.URL.String())
				}
			})

			live, err := tt.TrackRoom("99999")
			if !errors.Is(err, ErrLiveHasEnded) {
				t.Fatalf("TrackRoom() error = %v, want ErrLiveHasEnded", err)
			}
			if live != nil {
				t.Fatalf("TrackRoom() live = %+v, want nil", live)
			}
			if got := signerCalls.Load(); got != 0 {
				t.Fatalf("signerCalls = %d, want 0", got)
			}
			if tt.streams != 0 {
				t.Fatalf("tt.streams = %d, want 0", tt.streams)
			}
		})
	}
}
