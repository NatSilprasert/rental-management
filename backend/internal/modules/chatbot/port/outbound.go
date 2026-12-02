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

// Planner is the AI: it reads a message, with the chat before it, and decides
// what the bot does and says.
type Planner interface {
	Plan(ctx context.Context, in PlanInput) (Plan, error)
	// Translate writes a message of the shop's in another language (lang is a
	// code, such as "en"), keeping {name}, {bot} and {business} as they are.
	Translate(ctx context.Context, text, lang string) (Translation, error)
}

// Translation is a message in another language, and what it cost.
type Translation struct {
	Text         string
	InputTokens  int
	OutputTokens int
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

// PlanInput is what the AI decides from. Rooms aren't sent room by room, only
// as properties; the AI asks for the rooms whose details it needs, and is asked
// again with them in Details.
type PlanInput struct {
	Message    string
	History    []Turn // what was said before, oldest first
	Business   string
	Knowledge  string          // what the owner says of the business
	Customs    []entity.Intent // the owner's replies that are on
	Properties []Property
	Details    []RoomInfo // the rooms the AI asked about, on its second round
	Settings   entity.Settings
	Today      time.Time
}

// Property is what the AI is told of a property without its rooms' details.
type Property struct {
	Name     string
	Address  string
	Kinds    []string // room types, such as "studio"
	Free     int      // rooms free now
	Total    int      // rooms for rent
	RentLow  *int64   // satang, of the rooms for rent
	RentHigh *int64
	// DepositLow and DepositHigh are the deposits asked, in satang.
	DepositLow  *int64
	DepositHigh *int64
	Rooms       []string // the room numbers
	// Facilities are the property's, such as "pool", from any of its rooms.
	Facilities []string
}

// Plan is what the AI decided.
type Plan struct {
	Action  Action
	Filters Filters // for rooms; Property and RoomNumbers also for photos and location
	// NeedRooms are rooms, by number, whose details the AI needs to answer.
	NeedRooms []string
	Custom    string // the owner's reply to send, by key
	Handoff   Reason // why a person should answer
	Lang      string // the customer's language: "th", "en", ...
	// Text is what the AI says: the answer, or what it adds to the rooms
	// shown. In another language than Thai, it's also the owner's replies in
	// that language.
	Text string

	Model        string
	InputTokens  int
	OutputTokens int
}

// RoomInfo is what the bot knows of a room, and may tell tenants.
type RoomInfo struct {
	ID           uuid.UUID
	PropertyName string
	Address      string
	Latitude     *float64
	Longitude    *float64
	Building     string
	Floor        string
	Number       string

	Type      string // such as "studio"
	SizeSqm   *float64
	Bedrooms  *int
	Bathrooms *int

	Status        string // such as "available"
	AvailableFrom *time.Time
	Rent          *int64 // satang per month
	Deposit       *int64 // satang

	Facilities  []string // of the property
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
