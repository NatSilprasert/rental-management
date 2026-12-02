package entity

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/platform/apperr"
)

const MaxKnowledge = 5000

// ConfidenceThreshold is how sure the AI must be before the bot acts on what
// it understood. It's the same for every workspace; owners don't set it.
const ConfidenceThreshold = 0.8

// Settings are one workspace's chatbot settings. All have working defaults.
type Settings struct {
	WorkspaceID uuid.UUID
	// Personality is the character the bot speaks as. The three replies below
	// start as that character's own, and are the owner's once they change them.
	Personality  Personality
	GreetingText string // answers hello and thanks
	OffTopicText string // declines what has nothing to do with renting
	HandoffText  string // when the bot can't answer, and a person should
	GoodbyeText  string // when the customer ends the chat
	// Knowledge is what the owner tells the AI about the business that the
	// rooms don't hold: utilities, contract terms, house rules.
	Knowledge string
}

// DefaultSettings apply until a workspace saves its own.
func DefaultSettings(workspaceID uuid.UUID) Settings {
	return WithPersona(Settings{WorkspaceID: workspaceID}, DefaultPersonality)
}

// WithPersona sets the character and its own replies.
func WithPersona(s Settings, key Personality) Settings {
	p, _ := PersonaFor(key)
	s.Personality = p.Key
	s.GreetingText, s.OffTopicText, s.HandoffText, s.GoodbyeText = p.GreetingText, p.OffTopicText, p.HandoffText, p.GoodbyeText
	return s
}

// Persona is the character the settings pick.
func (s Settings) Persona() Persona {
	p, ok := PersonaFor(s.Personality)
	if !ok {
		p, _ = PersonaFor(DefaultPersonality)
	}
	return p
}

func (s *Settings) Normalize() error {
	s.GreetingText = strings.TrimSpace(s.GreetingText)
	s.OffTopicText = strings.TrimSpace(s.OffTopicText)
	s.HandoffText = strings.TrimSpace(s.HandoffText)
	s.GoodbyeText = strings.TrimSpace(s.GoodbyeText)
	s.Knowledge = strings.TrimSpace(s.Knowledge)
	long := func(t string, max int) bool { return utf8.RuneCountInString(t) > max }
	_, known := PersonaFor(s.Personality)
	switch {
	case !known:
		return apperr.Validation("Pick one of the characters")
	case s.GreetingText == "" || s.OffTopicText == "" || s.HandoffText == "" || s.GoodbyeText == "" ||
		long(s.GreetingText, MaxReplyText) || long(s.OffTopicText, MaxReplyText) || long(s.HandoffText, MaxReplyText) || long(s.GoodbyeText, MaxReplyText):
		return apperr.Validation("Write each reply, up to 2,000 characters")
	case long(s.Knowledge, MaxKnowledge):
		return apperr.Validation("The business information can be up to 5,000 characters")
	}
	return nil
}
