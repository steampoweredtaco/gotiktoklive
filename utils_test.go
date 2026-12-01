package gotiktoklive

import (
	"testing"

	pb "github.com/steampoweredtaco/gotiktoklive/proto"
)

func TestToUser(t *testing.T) {
	t.Run("prefers DisplayId over IdStr and Nickname", func(t *testing.T) {
		got := toUser(&pb.User{
			Id:        9876543210,
			IdStr:     "9876543210",
			DisplayId: "real_handle",
			Nickname:  "Cool Display ✨",
		})
		if got.ID != 9876543210 {
			t.Errorf("ID = %d, want 9876543210", got.ID)
		}
		if got.Username != "real_handle" {
			t.Errorf("Username = %q, want %q", got.Username, "real_handle")
		}
		if got.Nickname != "Cool Display ✨" {
			t.Errorf("Nickname = %q, want %q", got.Nickname, "Cool Display ✨")
		}
	})

	t.Run("falls back to Nickname when DisplayId is empty", func(t *testing.T) {
		got := toUser(&pb.User{
			Id:       12345,
			IdStr:    "12345",
			Nickname: "Fallback Nick",
		})
		if got.Username != "Fallback Nick" {
			t.Errorf("Username = %q, want %q", got.Username, "Fallback Nick")
		}
	})

	t.Run("falls back to IdStr when DisplayId and Nickname are empty", func(t *testing.T) {
		got := toUser(&pb.User{
			Id:    12345,
			IdStr: "12345",
		})
		if got.Username != "12345" {
			t.Errorf("Username = %q, want %q", got.Username, "12345")
		}
	})

	t.Run("nil user returns empty User", func(t *testing.T) {
		got := toUser(nil)
		if got == nil || got.ID != 0 || got.Username != "" || got.Nickname != "" {
			t.Errorf("toUser(nil) = %+v, want empty User", got)
		}
	})
}
