// Package entity holds the chatbot's domain types.
package entity

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/platform/apperr"
)

const (
	MaxIntents     = 50
	MaxQuestion    = 1000
	MaxReplyText   = 2000
	MaxMessageText = 500 // characters of a message the bot reads

	// Blank marks a gap in a prepared message that the owner has to fill in.
	Blank = "__"
)

// Intent is a kind of question the owner has set an answer for. It's a custom
// reply: when a message is about it, in any language, the bot sends the owner's
// words, in the customer's language.
type Intent struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	// Key names the intent to the AI and never changes.
	Key string
	IntentDetails
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IntentDetails are the fields people edit.
type IntentDetails struct {
	// Question describes the questions it answers, in the owner's words: what
	// they are about and maybe how people ask.
	Question  string
	ReplyText string // sent as written, with {name} and {business} filled in
	Active    bool   // only active intents are recognised
}

// Normalize tidies the fields and checks them.
func (d *IntentDetails) Normalize() error {
	d.Question = strings.TrimSpace(d.Question)
	d.ReplyText = strings.TrimSpace(d.ReplyText)

	long := func(s string, max int) bool { return utf8.RuneCountInString(s) > max }
	switch {
	case d.Question == "" || long(d.Question, MaxQuestion):
		return apperr.Validation("Describe the questions this reply is for, in up to 1,000 characters")
	case d.ReplyText == "":
		return apperr.Validation("Write the reply to send")
	case long(d.ReplyText, MaxReplyText):
		return apperr.Validation("The reply can be up to 2,000 characters")
	case d.Active && strings.Contains(d.ReplyText, Blank):
		return apperr.Validation("Fill in the blanks (__) in the reply before switching it on")
	}
	return nil
}
