// Package conversation is the part of a chat the bot remembers. Nothing here
// calls a service or an AI.
package conversation

import (
	"strings"
	"unicode/utf8"

	"rental-management/backend/internal/modules/chatbot/entity"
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
