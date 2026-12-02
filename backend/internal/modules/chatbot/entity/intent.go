// Package entity holds the chatbot's domain types.
package entity

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/platform/apperr"
)

const (
	MaxIntents     = 50
	MaxIntentName  = 60
	MaxExamples    = 20
	MaxExample     = 200
	MaxReplyText   = 2000
	MaxMessageText = 500 // characters of a message the bot reads

	// Blank marks a gap in a prepared message that the owner has to fill in.
	Blank = "__"
)

// Intent is a question the owner has set an exact answer for. It's a custom
// reply: when a message is about it, the bot sends the owner's words.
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
	Name      string
	Examples  []string // how people ask it
	ReplyText string   // sent as written, with {name} and {business} filled in
	Active    bool     // only active intents are recognised
}

// Normalize tidies the fields and checks them.
func (d *IntentDetails) Normalize() error {
	d.Name = strings.TrimSpace(d.Name)
	d.ReplyText = strings.TrimSpace(d.ReplyText)
	examples := []string{}
	for _, e := range d.Examples {
		if e = strings.TrimSpace(e); e != "" && !slices.Contains(examples, e) {
			examples = append(examples, e)
		}
	}
	d.Examples = examples

	long := func(s string, max int) bool { return utf8.RuneCountInString(s) > max }
	switch {
	case d.Name == "" || long(d.Name, MaxIntentName):
		return apperr.Validation("Give the reply a name of up to 60 characters")
	case len(d.Examples) == 0 || len(d.Examples) > MaxExamples || slices.ContainsFunc(d.Examples, func(e string) bool { return long(e, MaxExample) }):
		return apperr.Validation("Give 1 to 20 example questions of up to 200 characters each")
	case d.ReplyText == "":
		return apperr.Validation("Write the reply to send")
	case long(d.ReplyText, MaxReplyText):
		return apperr.Validation("The reply can be up to 2,000 characters")
	case d.Active && strings.Contains(d.ReplyText, Blank):
		return apperr.Validation("Fill in the blanks (__) in the reply before switching it on")
	}
	return nil
}

// Criteria is what the AI is told about the intent.
func (i Intent) Criteria() string {
	return i.Name + " ตัวอย่าง: " + strings.Join(i.Examples, " | ")
}
