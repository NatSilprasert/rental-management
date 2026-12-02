package port

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
)

// Capabilities say which AI services are set up.
type Capabilities struct {
	Understander string // "jev" or "gemini"; empty when messages can't be read
	Answerer     bool   // whether Gemini can answer other questions
}

// UseCase is the inbound port. Every call is scoped to one workspace.
type UseCase interface {
	ListIntents(ctx context.Context, workspaceID uuid.UUID) ([]entity.Intent, error)
	CreateIntent(ctx context.Context, workspaceID uuid.UUID, d entity.IntentDetails) (*entity.Intent, error)
	// UpdateIntent replaces every editable field.
	UpdateIntent(ctx context.Context, workspaceID, id uuid.UUID, d entity.IntentDetails) (*entity.Intent, error)
	DeleteIntent(ctx context.Context, workspaceID, id uuid.UUID) error

	GetSettings(ctx context.Context, workspaceID uuid.UUID) (*entity.Settings, error)
	UpdateSettings(ctx context.Context, s entity.Settings) (*entity.Settings, error)
	Capabilities() Capabilities

	// Respond says what the bot would reply to a tenant's message, and why.
	// History is what was said before, oldest first, so a short reply such as
	// "ได้เลย" is read as the answer to the bot's last question.
	Respond(ctx context.Context, workspaceID uuid.UUID, business, message string, history []Turn) (*Outcome, error)
}

// MaxListed is how many rooms one reply shows (a LINE carousel holds 12).
const MaxListed = 10

// Contact is what the bot calls someone whose name it doesn't know.
const Contact = "คุณลูกค้า"

// Fill puts the names into a prepared message: {business}, {name} and {bot}.
func Fill(text, business, contact, bot string) string {
	return strings.NewReplacer("{business}", business, "{name}", contact, "{bot}", bot).Replace(text)
}

// Path is how the bot came to its reply.
type Path string

const (
	PathCustom   Path = "custom"    // the owner's own reply to a question they set
	PathGreeting Path = "greeting"  // hello or thanks
	PathSearch   Path = "search"    // rooms found in the database, shown as cards
	PathAnswer   Path = "ai_answer" // Gemini answered from the facts it was given
	PathOffTopic Path = "off_topic" // declined: nothing to do with renting
	PathHandoff  Path = "handoff"   // the bot can't answer; a person should
	PathGoodbye  Path = "goodbye"   // the customer ended the chat
	PathLocation Path = "location"  // where a project is, with a map pin
	PathPhotos   Path = "photos"    // a room's photos
)

// Reason says why a message took the path it did, where that isn't obvious.
type Reason string

const (
	ReasonNone        Reason = ""
	ReasonUnsure      Reason = "unsure"         // the AI wasn't sure enough, so Gemini was asked
	ReasonNoAnswerer  Reason = "no_answerer"    // there's no Gemini to ask
	ReasonAnswerFails Reason = "answer_fails"   // Gemini couldn't be reached
	ReasonNoAnswer    Reason = "no_answer"      // the facts don't hold the answer
	ReasonMadeUp      Reason = "made_up"        // the answer had a figure not in the facts
	ReasonNotFound    Reason = "room_not_found" // the room asked about isn't known; a person should check
	ReasonNegotiate   Reason = "negotiate"      // prices are agreed by a person
	ReasonAskedPerson Reason = "asked_person"   // the customer asked for a person
	ReasonNoPhotos    Reason = "no_photos"      // the room has no more photos to send
	ReasonNoLocation  Reason = "no_location"    // the project has no address or map pin
)

// Filters are what a room search looked for: the project the AI picked, and
// what the code read from the message.
type Filters struct {
	Project     string
	RoomNumbers []string
	RoomType    string // studio, duplex or penthouse; bedrooms say the rest
	Bedrooms    *int
	SizeSqm     *float64 // about this size
	FloorMin    *int
	FloorMax    *int
	RentMin     *int64 // satang per month
	RentMax     *int64
	// RentAbout is a price someone gave: rooms near it fit, and rooms at it
	// exactly are preferred.
	RentAbout *int64
	// MoveIn is when they want to move in: rooms free by then count as free.
	MoveIn *time.Time
	// Relaxed are the conditions dropped to find the nearest rooms, when
	// none fitted them all: "rent", "size", "floor", "bedrooms".
	Relaxed []string
}

// Any is whether the message described the room: its kind, size, floor or rent.
func (f Filters) Any() bool {
	return f.RoomType != "" || f.Bedrooms != nil || f.SizeSqm != nil || f.FloorMin != nil || f.FloorMax != nil || f.RentMin != nil || f.RentMax != nil
}

// Reply is what the bot would send.
type Reply struct {
	Text       string
	Rooms      []RoomInfo
	TotalRooms int // rooms that matched, including any beyond MaxListed
	// QuickReplies are buttons that send a message back, to narrow a search.
	QuickReplies []QuickReply
	// Photos are pictures to send after the text, for a room's photos.
	Photos []string
	// Location is a map pin to send, for where a project is.
	Location *Location
}

// Location is a place to send as a map pin.
type Location struct {
	Title     string
	Address   string
	Latitude  float64
	Longitude float64
}

// QuickReply is a button under a reply. LINE shows up to 13, labelled with up
// to 20 characters.
type QuickReply struct {
	Label string
	Text  string
}

// Outcome is what the bot would do with a message, and why.
type Outcome struct {
	Path          Path
	Reason        Reason
	Understanding Understanding
	CustomName    string  // the custom reply used, for PathCustom
	Filters       Filters // for PathSearch
	Reply         Reply
	// AnswerModel is Gemini's model, when it was asked.
	AnswerModel string
	Latency     time.Duration
}

// Turn is one message earlier in the conversation.
type Turn struct {
	FromTenant bool // false when the bot said it
	Text       string
}

// MaxHistory is how many earlier messages the bot remembers.
const MaxHistory = 12

// Transcript writes earlier turns as lines, for an AI to read.
func Transcript(history []Turn) string {
	var b strings.Builder
	for _, t := range history {
		who := "บอท"
		if t.FromTenant {
			who = "ลูกค้า"
		}
		b.WriteString(who + ": " + t.Text + "\n")
	}
	return b.String()
}

// AnswerInput is what Gemini is asked to answer from.
type AnswerInput struct {
	Message string
	History []Turn   // what was said before, oldest first
	Focus   []string // the rooms last talked about, by number
	// Shown is what the bot already says about the rooms, when Gemini answers
	// the rest of a message.
	Shown     string
	Business  string
	Knowledge string
	Customs   []entity.Intent // the owner's own answers, as further facts
	Rooms     []RoomInfo
	Persona   entity.Persona // who is answering
}

// Answer is Gemini's reply.
type Answer struct {
	// Answerable is false when the facts don't hold the answer.
	Answerable bool
	OffTopic   bool
	Text       string
	Model      string
}
