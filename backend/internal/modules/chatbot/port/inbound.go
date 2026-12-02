package port

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
)

// Capabilities say whether the AI is set up.
type Capabilities struct {
	AI string // the model that reads and answers messages; empty when there's none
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

// Action is what the bot does with a message. The AI picks it; the code does it.
type Action string

const (
	ActionRooms    Action = "rooms"     // show rooms as cards: whether they're free, or which fit
	ActionReply    Action = "reply"     // answer in words, from the facts
	ActionPhotos   Action = "photos"    // send a room's photos
	ActionLocation Action = "location"  // send where a property is, with a map pin
	ActionCustom   Action = "custom"    // send a reply the owner wrote
	ActionGreeting Action = "greeting"  // the greeting, at the start of a chat
	ActionOffTopic Action = "off_topic" // decline: nothing to do with renting
	ActionGoodbye  Action = "goodbye"   // the customer ends the chat
	ActionHandoff  Action = "handoff"   // a person should answer
)

// Actions are every action, in the order the AI is told of them.
var Actions = []Action{ActionRooms, ActionReply, ActionPhotos, ActionLocation, ActionCustom, ActionGreeting, ActionOffTopic, ActionGoodbye, ActionHandoff}

// Reason says why the bot handed a message to a person, or fell back.
type Reason string

const (
	ReasonNone        Reason = ""
	ReasonNegotiate   Reason = "negotiate"      // prices are agreed by a person
	ReasonAskedPerson Reason = "asked_person"   // the customer asked for a person
	ReasonNoAnswer    Reason = "no_answer"      // the facts don't hold the answer
	ReasonMadeUp      Reason = "made_up"        // the answer had a figure not in the facts
	ReasonAIFails     Reason = "ai_fails"       // the AI couldn't be reached
	ReasonNotFound    Reason = "room_not_found" // the room asked about isn't known; a person should check
	ReasonNoPhotos    Reason = "no_photos"      // the room has no photos to send
	ReasonNoLocation  Reason = "no_location"    // the property has no address or map pin
)

// HandoffReasons are the reasons the AI may give for handing over.
var HandoffReasons = []Reason{ReasonNegotiate, ReasonAskedPerson, ReasonNoAnswer}

// Filters are what a room search looks for, as the AI read them.
type Filters struct {
	Property    string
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
	// ExceptProperty is a property already talked about, when others are wanted.
	ExceptProperty string
	// MoveIn is when they want to move in: rooms free by then count as free.
	MoveIn *time.Time
	// Relaxed are the conditions dropped to find the nearest rooms, when
	// none fitted them all: "rent", "size", "floor", "bedrooms".
	Relaxed []string
}

// Any is whether the message described the room: its kind, size, floor or rent.
func (f Filters) Any() bool {
	return f.RoomType != "" || f.Bedrooms != nil || f.SizeSqm != nil || f.FloorMin != nil || f.FloorMax != nil || f.RentMin != nil || f.RentMax != nil || f.RentAbout != nil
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
	// Location is a map pin to send, for where a property is.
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
	// Action is what the bot did: the AI's pick, or handoff when it couldn't.
	Action       Action
	Reason       Reason
	Plan         Plan   // what the AI decided, on its last round
	Rounds       int    // AI calls made: 2 when it asked for rooms' details
	CustomName   string // the owner's reply used, for ActionCustom
	Filters      Filters
	Reply        Reply
	Model        string
	InputTokens  int // over every round
	OutputTokens int
	Latency      time.Duration
}

// Turn is one message earlier in the conversation.
type Turn struct {
	FromTenant bool // false when the bot said it
	Text       string
}

// MaxHistory is how many earlier messages the bot remembers.
const MaxHistory = 12
