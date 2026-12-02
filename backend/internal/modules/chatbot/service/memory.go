package service

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/lib/roomsearch"
	"rental-management/backend/internal/modules/chatbot/port"
)

// recent is the part of the conversation the bot remembers: the latest turns,
// each cut to the length of a message.
func recent(history []port.Turn) []port.Turn {
	var out []port.Turn
	for _, t := range history {
		text := strings.TrimSpace(t.Text)
		if text == "" {
			continue
		}
		if utf8.RuneCountInString(text) > entity.MaxMessageText {
			text = string([]rune(text)[:entity.MaxMessageText])
		}
		out = append(out, port.Turn{FromTenant: t.FromTenant, Text: text})
	}
	if len(out) > port.MaxHistory {
		out = out[len(out)-port.MaxHistory:]
	}
	return out
}

// pointsBack is a message that says "that room" without naming it.
var pointsBack = regexp.MustCompile(`นั้น|นี้|เมื่อกี้|ที่ว่า|ที่คุย|ห้องเดิม|ตัวเดิม|อันเดิม|รายละเอียด|ขอดูรูป|ส่งรูป`)

// recalled is what an earlier turn settles for a message that doesn't say it.
type recalled struct {
	project string   // the project being talked about
	rooms   []string // the rooms last talked about
	back    bool     // the message points back to them ("ห้องนั้น")
}

// recall looks back, newest first, for the project and the rooms being talked
// about, and says whether the message points back to them ("ห้องนั้น").
func recall(message string, history []port.Turn, all, forRent []port.RoomInfo) recalled {
	var r recalled
	for i := len(history) - 1; i >= 0 && r.project == ""; i-- {
		r.project = roomsearch.ProjectAt(history[i].Text, forRent)
	}
	r.back = pointsBack.MatchString(message)
	for i := len(history) - 1; i >= 0 && len(r.rooms) == 0; i-- {
		r.rooms = roomsearch.ReadFilters(history[i].Text, all).RoomNumbers
	}
	return r
}
