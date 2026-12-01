package gotiktoklive

import (
	"testing"

	pb "github.com/steampoweredtaco/gotiktoklive/proto"
	"google.golang.org/protobuf/proto"
)

func mustParseProtoMessage(t *testing.T, method string, msg proto.Message, isHistory bool) Event {
	t.Helper()
	payload, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("proto.Marshal(%T): %v", msg, err)
	}
	ev, err := parseMsg(&pb.WebcastResponse_Message{
		Method:    method,
		Payload:   payload,
		IsHistory: isHistory,
	}, func(...interface{}) {}, func(...interface{}) {}, false)
	if err != nil {
		t.Fatalf("parseMsg(%s): %v", method, err)
	}
	return ev
}

func TestParseEmoteChatMessage(t *testing.T) {
	msg := &pb.WebcastEmoteChatMessage{
		Common: &pb.Common{
			MsgId:      910001,
			CreateTime: 1700000100000,
		},
		User: &pb.User{
			Id:        42,
			IdStr:     "42",
			DisplayId: "emote_fan",
			Nickname:  "Emote Fan",
		},
		UserIdentity: &pb.UserIdentity{
			IsSubscriberOfAnchor: true,
			IsModeratorOfAnchor:  true,
		},
		EmoteList: []*pb.Emote{
			nil,
			{
				EmoteId: "em1",
				Uuid:    "uuid-1",
				Image:   &pb.Image{UrlList: []string{"https://example.com/em1.png"}},
			},
			{
				EmoteId: "em2",
				Uuid:    "uuid-2",
				Image:   &pb.Image{UrlList: []string{"https://example.com/em2.png"}},
			},
		},
	}

	ev := mustParseProtoMessage(t, "WebcastEmoteChatMessage", msg, false)
	emoteEv, ok := ev.(EmoteChatEvent)
	if !ok {
		t.Fatalf("event type = %T, want EmoteChatEvent", ev)
	}
	if emoteEv.MessageID != 910001 || emoteEv.CreatedTimestamp() != 1700000100000 {
		t.Fatalf("unexpected metadata: %+v", emoteEv)
	}
	if emoteEv.IsHistory() {
		t.Fatal("first occurrence IsHistory() = true, want false")
	}
	if emoteEv.User == nil || emoteEv.User.ID != 42 || emoteEv.User.Nickname != "Emote Fan" {
		t.Fatalf("unexpected user: %+v", emoteEv.User)
	}
	if emoteEv.UserIdentity == nil || !emoteEv.UserIdentity.IsSubscriber || !emoteEv.UserIdentity.IsModerator {
		t.Fatalf("unexpected user identity: %+v", emoteEv.UserIdentity)
	}
	if len(emoteEv.Emotes) != 2 {
		t.Fatalf("len(Emotes) = %d, want 2", len(emoteEv.Emotes))
	}
	if emoteEv.Emotes[0].ID != "em1" || emoteEv.Emotes[0].UUID != "uuid-1" || len(emoteEv.Emotes[0].ImageURLs) != 1 {
		t.Fatalf("unexpected Emotes[0]: %+v", emoteEv.Emotes[0])
	}

	ev2 := mustParseProtoMessage(t, "WebcastEmoteChatMessage", msg, false)
	emoteEv2 := ev2.(EmoteChatEvent)
	if !emoteEv2.IsHistory() {
		t.Fatal("duplicate MsgId IsHistory() = false, want true")
	}
}

func TestParseSubNotifyMessage(t *testing.T) {
	t.Run("full sub notify", func(t *testing.T) {
		msg := &pb.WebcastSubNotifyMessage{
			Common: &pb.Common{
				MsgId:      920001,
				CreateTime: 1700000200000,
			},
			User: &pb.User{
				Id:       77,
				IdStr:    "77",
				Nickname: "Sub User",
			},
			SubMonth:           6,
			SubscribeType:      pb.SubscribeType_SUBSCRIBETYPE_AUTO,
			OldSubscribeStatus: pb.OldSubscribeStatus_OLDSUBSCRIBESTATUS_RESUB,
			SubscribingStatus:  pb.SubscribingStatus_SUBSCRIBINGSTATUS_CIRCLE,
			IsSend:             true,
			IsCustom:           true,
		}

		ev := mustParseProtoMessage(t, "WebcastSubNotifyMessage", msg, false)
		subEv, ok := ev.(SubNotifyEvent)
		if !ok {
			t.Fatalf("event type = %T, want SubNotifyEvent", ev)
		}
		if subEv.MessageID != 920001 || subEv.CreatedTimestamp() != 1700000200000 {
			t.Fatalf("unexpected metadata: %+v", subEv)
		}
		if subEv.SubMonth != 6 || !subEv.IsSend || !subEv.IsCustom {
			t.Fatalf("unexpected sub fields: %+v", subEv)
		}
		if subEv.SubscribeType != "SUBSCRIBETYPE_AUTO" ||
			subEv.OldSubscribeStatus != "OLDSUBSCRIBESTATUS_RESUB" ||
			subEv.SubscribingStatus != "SUBSCRIBINGSTATUS_CIRCLE" {
			t.Fatalf("unexpected enum strings: %+v", subEv)
		}
		if subEv.User == nil || subEv.User.ID != 77 {
			t.Fatalf("unexpected user: %+v", subEv.User)
		}
	})

	t.Run("nil common safety", func(t *testing.T) {
		ev := mustParseProtoMessage(t, "WebcastSubNotifyMessage", &pb.WebcastSubNotifyMessage{}, false)
		subEv, ok := ev.(SubNotifyEvent)
		if !ok {
			t.Fatalf("event type = %T, want SubNotifyEvent", ev)
		}
		if subEv.MessageID != 0 || subEv.IsHistory() {
			t.Fatalf("unexpected nil common result: %+v", subEv)
		}
	})
}

func TestParseBarrageMessage(t *testing.T) {
	t.Run("FANSLEVELUPGRADE", func(t *testing.T) {
		msg := &pb.WebcastBarrageMessage{
			Common:  &pb.Common{MsgId: 930001, CreateTime: 1700000300000},
			Event:   &pb.WebcastBarrageMessage_BarrageEvent{EventName: "fans_level_up"},
			MsgType: pb.WebcastBarrageMessage_FANSLEVELUPGRADE,
			Icon:    &pb.Image{UrlList: []string{"https://example.com/heartme.png"}},
			Content: &pb.Text{DefaultPattern: "{user} upgraded"},
			FansLevelParam: &pb.WebcastBarrageMessage_BarrageTypeFansLevelParam{
				CurrentGrade: 5,
				User: &pb.User{
					Id:       101,
					IdStr:    "101",
					Nickname: "Heart Fan",
				},
			},
		}

		ev := mustParseProtoMessage(t, "WebcastBarrageMessage", msg, false)
		bEv, ok := ev.(BarrageEvent)
		if !ok {
			t.Fatalf("event type = %T, want BarrageEvent", ev)
		}
		if bEv.Type != "FANSLEVELUPGRADE" || bEv.MsgType != int32(pb.WebcastBarrageMessage_FANSLEVELUPGRADE) {
			t.Fatalf("unexpected type: %+v", bEv)
		}
		if bEv.EventName != "fans_level_up" || bEv.CurrentGrade != 5 || bEv.Content != "{user} upgraded" {
			t.Fatalf("unexpected barrage fields: %+v", bEv)
		}
		if bEv.User == nil || bEv.User.ID != 101 || len(bEv.IconURLs) != 1 {
			t.Fatalf("unexpected user/icons: %+v", bEv)
		}
	})

	t.Run("SUBSCRIBE from Content PiecesList", func(t *testing.T) {
		msg := &pb.WebcastBarrageMessage{
			Common:  &pb.Common{MsgId: 930002, CreateTime: 1700000300001},
			MsgType: pb.WebcastBarrageMessage_SUBSCRIBE,
			Content: &pb.Text{
				DefaultPattern: "{user} subscribed",
				PiecesList: []*pb.Text_TextPiece{
					{
						TextPieceType: &pb.Text_TextPiece_UserValue{
							UserValue: &pb.Text_TextPieceUser{
								User: &pb.User{Id: 202, IdStr: "202", Nickname: "New Sub"},
							},
						},
					},
				},
			},
		}

		ev := mustParseProtoMessage(t, "WebcastBarrageMessage", msg, false)
		bEv := ev.(BarrageEvent)
		if bEv.Type != "SUBSCRIBE" || bEv.User == nil || bEv.User.ID != 202 {
			t.Fatalf("unexpected SUBSCRIBE barrage: %+v", bEv)
		}
	})

	t.Run("SUBSCRIBEGIFT", func(t *testing.T) {
		msg := &pb.WebcastBarrageMessage{
			Common:  &pb.Common{MsgId: 930003, CreateTime: 1700000300002},
			MsgType: pb.WebcastBarrageMessage_SUBSCRIBEGIFT,
			Content: &pb.Text{
				PiecesList: []*pb.Text_TextPiece{
					{
						TextPieceType: &pb.Text_TextPiece_UserValue{
							UserValue: &pb.Text_TextPieceUser{
								User: &pb.User{Id: 303, IdStr: "303", Nickname: "Gift Giver"},
							},
						},
					},
				},
			},
			SubscribeGiftParam: &pb.WebcastBarrageMessage_BarrageTypeSubscribeGiftParam{
				GiftSubCount: 5,
			},
		}

		ev := mustParseProtoMessage(t, "WebcastBarrageMessage", msg, false)
		bEv := ev.(BarrageEvent)
		if bEv.Type != "SUBSCRIBEGIFT" || bEv.GiftSubCount != 5 || bEv.User == nil || bEv.User.ID != 303 {
			t.Fatalf("unexpected SUBSCRIBEGIFT barrage: %+v", bEv)
		}
	})

	t.Run("USERUPGRADE", func(t *testing.T) {
		msg := &pb.WebcastBarrageMessage{
			Common:  &pb.Common{MsgId: 930004, CreateTime: 1700000300003},
			MsgType: pb.WebcastBarrageMessage_USERUPGRADE,
			UserGradeParam: &pb.WebcastBarrageMessage_BarrageTypeUserGradeParam{
				CurrentGrade: 12,
				User:         &pb.User{Id: 404, IdStr: "404", Nickname: "Level Up"},
			},
		}

		ev := mustParseProtoMessage(t, "WebcastBarrageMessage", msg, false)
		bEv := ev.(BarrageEvent)
		if bEv.Type != "USERUPGRADE" || bEv.CurrentGrade != 12 || bEv.User == nil || bEv.User.ID != 404 {
			t.Fatalf("unexpected USERUPGRADE barrage: %+v", bEv)
		}
	})

	t.Run("minimal empty message", func(t *testing.T) {
		ev := mustParseProtoMessage(t, "WebcastBarrageMessage", &pb.WebcastBarrageMessage{}, false)
		bEv, ok := ev.(BarrageEvent)
		if !ok {
			t.Fatalf("event type = %T, want BarrageEvent", ev)
		}
		if bEv.Type != "UNKNOWN" || bEv.User == nil {
			t.Fatalf("unexpected empty barrage: %+v", bEv)
		}
	})
}
