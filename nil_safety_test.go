package gotiktoklive

import (
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"testing"

	pb "github.com/steampoweredtaco/gotiktoklive/proto"
	"go.uber.org/ratelimit"
	"google.golang.org/protobuf/proto"
)

type nilSafetyRoundTripFunc func(*http.Request) (*http.Response, error)

func (f nilSafetyRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestLiveCloseNilWSS(t *testing.T) {
	tt := &TikTok{
		mu: &sync.Mutex{},
	}
	l := tt.newLive("123")
	if tt.streams != 1 {
		t.Fatalf("tt.streams = %d, want 1", tt.streams)
	}

	l.Close()
	if tt.streams != 0 {
		t.Fatalf("tt.streams after Close() = %d, want 0", tt.streams)
	}
}

func TestToUserAvatarLargeWithNilAvatarJpg(t *testing.T) {
	got := toUser(&pb.User{
		Id:          123,
		Nickname:    "Avatar Test",
		AvatarLarge: &pb.Image{UrlList: []string{"https://example.com/a.jpg"}},
	})
	if got == nil {
		t.Fatal("toUser() returned nil")
	}
	if got.ProfilePicture != nil {
		t.Fatalf("ProfilePicture = %+v, want nil when AvatarJpg is nil", got.ProfilePicture)
	}
}

func TestIsLiveNilLiveRoomUser(t *testing.T) {
	tt := &TikTok{mu: &sync.Mutex{}}
	alive, err := tt.IsLive(LiveRoomUserInfo{})
	if !errors.Is(err, ErrUserOffline) {
		t.Fatalf("IsLive() error = %v, want ErrUserOffline", err)
	}
	if alive {
		t.Fatal("IsLive() = true, want false")
	}
}

func TestGetUserInfoNilLiveRoomUser(t *testing.T) {
	jar, _ := cookiejar.New(nil)
	tt := &TikTok{
		c: &http.Client{
			Jar: jar,
			Transport: nilSafetyRoundTripFunc(func(req *http.Request) (*http.Response, error) {
				html := `<html><body><script id="SIGI_STATE" type="application/json">{"liveRoom":{"liveRoomUserInfo":{"liveRoom":{"status":4}}}}</script></body></html>`
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(html)),
				}, nil
			}),
		},
		mu:           &sync.Mutex{},
		infoHandler:  func(...interface{}) {},
		warnHandler:  func(...interface{}) {},
		debugHandler: func(...interface{}) {},
		errHandler:   func(...interface{}) {},
		limiter:      ratelimit.NewUnlimited(),
	}

	_, err := tt.GetUserInfo("tester")
	if !errors.Is(err, ErrUserInfoNotFound) {
		t.Fatalf("GetUserInfo() error = %v, want ErrUserInfoNotFound", err)
	}
}

func TestParseMsgNilSubmessages(t *testing.T) {
	tests := []struct {
		name   string
		method string
		msg    proto.Message
	}{
		{
			name:   "WebcastGiftMessage with nil Gift, UserGiftReciever, Common",
			method: "WebcastGiftMessage",
			msg:    &pb.WebcastGiftMessage{GiftId: 1},
		},
		{
			name:   "WebcastQuestionNewMessage with nil Details, Common",
			method: "WebcastQuestionNewMessage",
			msg:    &pb.WebcastQuestionNewMessage{},
		},
		{
			name:   "WebcastLiveGameIntroMessage with nil GameText, Common",
			method: "WebcastLiveGameIntroMessage",
			msg:    &pb.WebcastLiveGameIntroMessage{},
		},
		{
			name:   "WebcastLikeMessage with nil Common",
			method: "WebcastLikeMessage",
			msg:    &pb.WebcastLikeMessage{Count: 5, Total: 10},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := proto.Marshal(tc.msg)
			if err != nil {
				t.Fatalf("proto.Marshal(%T): %v", tc.msg, err)
			}
			ev, err := parseMsg(&pb.WebcastResponse_Message{
				Method:  tc.method,
				Payload: payload,
			}, func(...interface{}) {}, func(...interface{}) {}, false)
			if err != nil {
				t.Fatalf("parseMsg(%s) error = %v", tc.method, err)
			}
			if ev == nil {
				t.Fatalf("parseMsg(%s) returned nil event", tc.method)
			}
		})
	}
}
