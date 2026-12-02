// Package port declares the chatbot module's boundaries.
//   - inbound.go:  what the module offers (called by adapters such as rest)
//   - outbound.go: what the module needs (implemented by adapters)
package port

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
)

// Understander works out what a tenant's message is about.
type Understander interface {
	Understand(ctx context.Context, in UnderstandInput) (Understanding, error)
}

// Answerer answers a question from the facts it's given and nothing else.
type Answerer interface {
	Answer(ctx context.Context, in AnswerInput) (Answer, error)
	// Translate puts a reply into the language the customer wrote in.
	Translate(ctx context.Context, reply, message string) (string, error)
}

// Repository stores intents and settings. Every method is scoped to a
// workspace; lookups, updates and deletes by ID return apperr NotFound when
// nothing matched, and a repeated intent name is apperr Conflict.
type Repository interface {
	// ListIntents returns them oldest first.
	ListIntents(ctx context.Context, workspaceID uuid.UUID) ([]entity.Intent, error)
	CreateIntent(ctx context.Context, i *entity.Intent) (*entity.Intent, error)
	UpdateIntent(ctx context.Context, workspaceID, id uuid.UUID, d entity.IntentDetails) (*entity.Intent, error)
	DeleteIntent(ctx context.Context, workspaceID, id uuid.UUID) error
	// LockWorkspace makes changes to one workspace's intent list wait for each
	// other until the transaction ends.
	LockWorkspace(ctx context.Context, workspaceID uuid.UUID) error

	// GetSettings is apperr NotFound until settings are saved.
	GetSettings(ctx context.Context, workspaceID uuid.UUID) (*entity.Settings, error)
	SaveSettings(ctx context.Context, s entity.Settings) (*entity.Settings, error)
}

// Rooms is what the bot knows of the workspace's rooms.
type Rooms interface {
	// AllRooms returns every room, those marked not for rent too: the bot
	// names them only when asked about that very room.
	AllRooms(ctx context.Context, workspaceID uuid.UUID) ([]RoomInfo, error)
}

// TxManager runs fn atomically; repository calls made with fn's ctx join the transaction.
type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Route is what kind of message it is, apart from any custom reply.
type Route string

const (
	RouteGreeting       Route = "greeting"        // hello, thanks, goodbye
	RouteRoomSearch     Route = "room_search"     // wants to find or see rooms
	RouteRentalQuestion Route = "rental_question" // any other question about renting
	RouteOffTopic       Route = "off_topic"       // nothing to do with renting
	RouteGoodbye        Route = "goodbye"         // ends the chat: no thanks, that's all
	RouteNegotiate      Route = "negotiate"       // haggles over the price
	RouteAskPerson      Route = "ask_person"      // wants to talk to a person
	RouteLocation       Route = "location"        // where a project is
	RoutePhotos         Route = "photos"          // more photos of a room
)

var Routes = []Route{RouteGreeting, RouteRoomSearch, RouteRentalQuestion, RouteOffTopic, RouteGoodbye, RouteNegotiate, RouteAskPerson, RouteLocation, RoutePhotos}

// Pick is one choice the AI made. Value is empty when it chose none of the
// offered options (no custom reply, no project, no room type).
type Pick struct {
	Value      string
	Confidence float64
}

// Understanding is what the AI made of a message.
type Understanding struct {
	Custom  Pick // an Intent's Key
	Route   Pick // a Route
	Project Pick // a project's name
	// Also is "yes" when a message asking about rooms asks something else
	// too ("3001 ว่างไหม ค่าไฟเท่าไหร่"), which Gemini then answers.
	Also Pick

	Model        string
	InputTokens  int
	OutputTokens int
}

// UnderstandInput is a message and what it can be matched against.
type UnderstandInput struct {
	Message string
	History []Turn          // what was said before, oldest first
	Customs []entity.Intent // the active custom replies
	Rooms   []RoomInfo      // the rooms for rent, whose projects it may be about
}

// RoomInfo is what the bot knows of a room, and may tell tenants.
type RoomInfo struct {
	ID          uuid.UUID
	ProjectName string
	Address     string
	Latitude    *float64
	Longitude   *float64
	Building    string
	Floor       string
	Number      string

	Type      string // such as "studio"
	SizeSqm   *float64
	Bedrooms  *int
	Bathrooms *int

	Status        string // such as "available"
	AvailableFrom *time.Time
	Rent          *int64 // satang per month
	Deposit       *int64 // satang

	Facilities  []string // of the project
	Amenities   []string // of the room
	Description string
	// PhotoURL is the cover, if it's an image LINE can show (JPEG or PNG).
	PhotoURL string
	// Photos are all its photos LINE can show, cover first.
	Photos []string
}

func (r RoomInfo) Available() bool { return r.Status == "available" }

// ForRent is false for a room the owner marked not for rent.
func (r RoomInfo) ForRent() bool { return r.Status != "unlisted" }

// Figures lists every number the room's details contain, as text. A reply
// may only quote numbers that are found here, in the owner's own words or in
// the tenant's question.
func (r RoomInfo) Figures() string {
	var b strings.Builder
	fmt.Fprint(&b, r.Building, " ", r.Floor, " ", r.Number, " ", r.Description, " ", r.Address, " ")
	if r.SizeSqm != nil {
		fmt.Fprint(&b, *r.SizeSqm, " ")
	}
	if r.Bedrooms != nil {
		fmt.Fprint(&b, *r.Bedrooms, " ")
	}
	if r.Bathrooms != nil {
		fmt.Fprint(&b, *r.Bathrooms, " ")
	}
	if r.Rent != nil {
		fmt.Fprint(&b, *r.Rent/100, " ")
	}
	if r.Deposit != nil {
		fmt.Fprint(&b, *r.Deposit/100, " ")
	}
	if r.AvailableFrom != nil {
		fmt.Fprint(&b, r.AvailableFrom.Format(time.DateOnly), " ", entity.ThaiDate(*r.AvailableFrom), " ")
	}
	return b.String()
}
