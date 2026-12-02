// Package conversation is what the bot remembers of a chat: the latest turns,
// and what they settle (the project and the room being talked about) for a
// message that doesn't say it again. Nothing here calls a service or an AI.
package conversation

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/lib/roomsearch"
	"rental-management/backend/internal/modules/chatbot/port"
)

// Recent is the part of the conversation the bot remembers: the latest turns,
// each cut to the length of a message.
func Recent(history []port.Turn) []port.Turn {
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

// Recalled is what earlier turns settle for a message that doesn't say it.
type Recalled struct {
	Project string   // the project being talked about
	Rooms   []string // the rooms last talked about, by number
	Back    bool     // the message points back to them ("ห้องนั้น")
}

// Recall looks back, newest first, for the project and the rooms being talked
// about, and says whether the message points back to them ("ห้องนั้น"). all
// are every room, forRent those for rent.
func Recall(message string, history []port.Turn, all, forRent []port.RoomInfo, today time.Time) Recalled {
	var r Recalled
	for i := len(history) - 1; i >= 0 && r.Project == ""; i-- {
		r.Project = roomsearch.ProjectAt(history[i].Text, forRent)
	}
	r.Back = pointsBack.MatchString(message)
	for i := len(history) - 1; i >= 0 && len(r.Rooms) == 0; i-- {
		r.Rooms = roomsearch.ReadFilters(history[i].Text, all, today).RoomNumbers
	}
	return r
}
