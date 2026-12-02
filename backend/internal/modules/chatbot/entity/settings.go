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
	WorkspaceID  uuid.UUID
	GreetingText string // answers hello and thanks
	OffTopicText string // declines what has nothing to do with renting
	HandoffText  string // when the bot can't answer, and a person should
	// Knowledge is what the owner tells the AI about the business that the
	// rooms don't hold: utilities, contract terms, house rules.
	Knowledge string
}

// DefaultSettings apply until a workspace saves its own.
func DefaultSettings(workspaceID uuid.UUID) Settings {
	return Settings{
		WorkspaceID:  workspaceID,
		GreetingText: "สวัสดีค่ะ {name} ยินดีต้อนรับสู่ {business} สอบถามเรื่องห้องเช่าได้เลยนะคะ",
		OffTopicText: "ขออภัยค่ะ ตอบได้เฉพาะเรื่องห้องเช่าของ {business} เท่านั้นนะคะ",
		HandoffText:  "เรื่องนี้ขอให้เจ้าหน้าที่ตอบกลับนะคะ รอสักครู่ค่ะ",
	}
}

func (s *Settings) Normalize() error {
	s.GreetingText = strings.TrimSpace(s.GreetingText)
	s.OffTopicText = strings.TrimSpace(s.OffTopicText)
	s.HandoffText = strings.TrimSpace(s.HandoffText)
	s.Knowledge = strings.TrimSpace(s.Knowledge)
	long := func(t string, max int) bool { return utf8.RuneCountInString(t) > max }
	switch {
	case s.GreetingText == "" || s.OffTopicText == "" || s.HandoffText == "" ||
		long(s.GreetingText, MaxReplyText) || long(s.OffTopicText, MaxReplyText) || long(s.HandoffText, MaxReplyText):
		return apperr.Validation("Write each reply, up to 2,000 characters")
	case long(s.Knowledge, MaxKnowledge):
		return apperr.Validation("The business information can be up to 5,000 characters")
	}
	return nil
}
