package rest

import (
	"time"

	"rental-management/backend/internal/modules/chatbot/adapter/flex"
	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
)

// IntentFields are shared by the request and response, so they can't drift
// apart. `validate:"required"` only tells swag the key is always sent.
type IntentFields struct {
	Name      string   `json:"name" binding:"required,max=200" validate:"required" example:"สัตว์เลี้ยง"`
	Examples  []string `json:"examples" binding:"required,max=100,dive,max=1000" validate:"required"`
	ReplyText string   `json:"replyText" binding:"required,max=10000" validate:"required"`
	Active    bool     `json:"active" validate:"required"`
} //	@name	IntentFields

type IntentRequest struct {
	IntentFields
} //	@name	IntentRequest

type IntentResponse struct {
	ID string `json:"id" binding:"required"`
	IntentFields
} //	@name	Intent

type SettingsFields struct {
	// Personality is the character the bot speaks as.
	Personality  string `json:"personality" binding:"required,oneof=friendly_female friendly_male professional_female professional_male" enums:"friendly_female,friendly_male,professional_female,professional_male"`
	GreetingText string `json:"greetingText" binding:"required,max=10000" validate:"required"`
	OffTopicText string `json:"offTopicText" binding:"required,max=10000" validate:"required"`
	HandoffText  string `json:"handoffText" binding:"required,max=10000" validate:"required"`
	GoodbyeText  string `json:"goodbyeText" binding:"required,max=10000" validate:"required"`
	Knowledge    string `json:"knowledge" binding:"max=20000" validate:"required"`
} //	@name	ChatbotSettingsFields

type SettingsRequest struct {
	SettingsFields
} //	@name	ChatbotSettingsRequest

// PersonalityInfo is a character the bot can speak as, with the replies it
// starts with.
type PersonalityInfo struct {
	Key          string `json:"key" binding:"required" enums:"friendly_female,friendly_male,professional_female,professional_male"`
	Name         string `json:"name" binding:"required"`
	ThaiName     string `json:"thaiName" binding:"required"`
	Female       bool   `json:"female" validate:"required"`
	Friendly     bool   `json:"friendly" validate:"required"`
	GreetingText string `json:"greetingText" binding:"required"`
	OffTopicText string `json:"offTopicText" binding:"required"`
	HandoffText  string `json:"handoffText" binding:"required"`
	GoodbyeText  string `json:"goodbyeText" binding:"required"`
} //	@name	ChatbotPersonality

type SettingsResponse struct {
	SettingsFields
	// Personalities are the characters to pick from.
	Personalities []PersonalityInfo `json:"personalities" binding:"required"`
	// AIModel is the model that reads and answers messages; empty when none
	// is set up, so messages can't be tested.
	AIModel string `json:"aiModel" binding:"required"`
} //	@name	ChatbotSettings

// HistoryTurn is a message earlier in the test chat.
type HistoryTurn struct {
	Role string `json:"role" binding:"required,oneof=tenant bot" enums:"tenant,bot"`
	Text string `json:"text" binding:"required,max=2000"`
} //	@name	ChatbotHistoryTurn

type TestRequest struct {
	Message string `json:"message" binding:"required,max=2000" example:"มีห้องว่างไหม"`
	// History is the chat so far, oldest first, so the bot can follow it. Only
	// the latest turns are used.
	History []HistoryTurn `json:"history" binding:"max=100,dive" validate:"required"`
} //	@name	ChatbotTestRequest

func (r TestRequest) turns() []port.Turn {
	out := make([]port.Turn, len(r.History))
	for i, t := range r.History {
		out[i] = port.Turn{FromTenant: t.Role == "tenant", Text: t.Text}
	}
	return out
}

type ReplyRoom struct {
	ID            string   `json:"id" binding:"required"`
	PropertyName  string   `json:"propertyName" binding:"required"`
	Building      string   `json:"building" binding:"required"`
	Floor         string   `json:"floor" binding:"required"`
	Number        string   `json:"number" binding:"required"`
	Type          string   `json:"type" binding:"required" enums:"studio,one_bedroom,two_bedroom,three_bedroom,duplex,penthouse"`
	Status        string   `json:"status" binding:"required" enums:"available,reserved,occupied,maintenance,unlisted"`
	SizeSqm       *float64 `json:"sizeSqm" validate:"required" extensions:"x-nullable"`
	Rent          *int64   `json:"rent" validate:"required" extensions:"x-nullable"`
	AvailableFrom *string  `json:"availableFrom" validate:"required" format:"date" extensions:"x-nullable"`
	PhotoURL      string   `json:"photoUrl" binding:"required"`
} //	@name	ChatbotReplyRoom

// QuickReply is a button under a reply that sends Text back.
type QuickReply struct {
	Label string `json:"label" binding:"required"`
	Text  string `json:"text" binding:"required"`
} //	@name	ChatbotQuickReply

// Location is a map pin the bot would send.
type Location struct {
	Title     string  `json:"title" binding:"required"`
	Address   string  `json:"address" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
} //	@name	ChatbotLocation

type Reply struct {
	Text         string       `json:"text" binding:"required"`
	Rooms        []ReplyRoom  `json:"rooms" binding:"required"`
	TotalRooms   int          `json:"totalRooms" binding:"required"`
	QuickReplies []QuickReply `json:"quickReplies" binding:"required"`
	// Photos are pictures sent after the text.
	Photos []string `json:"photos" binding:"required"`
	// Location is a map pin sent after the text, if any.
	Location *Location `json:"location" validate:"required" extensions:"x-nullable"`
} //	@name	ChatbotReply

type TestResponse struct {
	// Action is what the bot did: the AI's pick, or handoff when it couldn't.
	Action string `json:"action" binding:"required" enums:"rooms,reply,photos,location,custom,greeting,off_topic,goodbye,handoff"`
	// Reason says why it handed over or fell back.
	Reason string `json:"reason" binding:"required" enums:"negotiate,asked_person,no_answer,made_up,ai_fails,room_not_found,no_photos,no_location,"`
	// CustomName is the owner's reply used, for action custom.
	CustomName string `json:"customName" binding:"required"`
	// PlanAction is what the AI picked, on its last round.
	PlanAction string `json:"planAction" binding:"required"`
	// Lang is the language the AI says the customer wrote in.
	Lang string `json:"lang" binding:"required"`
	// NeedRooms are the rooms whose details the AI asked for.
	NeedRooms []string `json:"needRooms" binding:"required"`
	// What the AI looked for, for rooms, photos and location. Rent is in satang.
	FilterProperty       string   `json:"filterProperty" binding:"required"`
	FilterExceptProperty string   `json:"filterExceptProperty" binding:"required"`
	FilterRooms          []string `json:"filterRooms" binding:"required"`
	FilterRoomType       string   `json:"filterRoomType" binding:"required"`
	FilterBedrooms       *int     `json:"filterBedrooms" validate:"required" extensions:"x-nullable"`
	FilterSizeSqm        *float64 `json:"filterSizeSqm" validate:"required" extensions:"x-nullable"`
	FilterFloorMin       *int     `json:"filterFloorMin" validate:"required" extensions:"x-nullable"`
	FilterFloorMax       *int     `json:"filterFloorMax" validate:"required" extensions:"x-nullable"`
	FilterRentMin        *int64   `json:"filterRentMin" validate:"required" extensions:"x-nullable"`
	FilterRentMax        *int64   `json:"filterRentMax" validate:"required" extensions:"x-nullable"`
	FilterRentAbout      *int64   `json:"filterRentAbout" validate:"required" extensions:"x-nullable"`
	FilterMoveIn         *string  `json:"filterMoveIn" validate:"required" format:"date" extensions:"x-nullable"`
	// FilterRelaxed are the conditions dropped to find the nearest rooms.
	FilterRelaxed []string `json:"filterRelaxed" binding:"required" enums:"rent,size,floor,bedrooms"`
	// Rounds is how many times the AI was asked: 2 when it needed rooms' details.
	Rounds       int    `json:"rounds" binding:"required"`
	Model        string `json:"model" binding:"required"`
	InputTokens  int    `json:"inputTokens" binding:"required"`
	OutputTokens int    `json:"outputTokens" binding:"required"`
	LatencyMs    int64  `json:"latencyMs" binding:"required"`
	Reply        Reply  `json:"reply" binding:"required"`
	// FlexJSON is the LINE message that would carry the room cards; empty when
	// there are none. Paste it into LINE's Flex Message Simulator to see it.
	FlexJSON string `json:"flexJson" binding:"required"`
} //	@name	ChatbotTestResult

// --- mappers ---

func (f IntentFields) details() entity.IntentDetails {
	return entity.IntentDetails{Name: f.Name, Examples: f.Examples, ReplyText: f.ReplyText, Active: f.Active}
}

func toIntentResponse(i entity.Intent) IntentResponse {
	return IntentResponse{ID: i.ID.String(), IntentFields: IntentFields{
		Name: i.Name, Examples: nonNil(i.Examples), ReplyText: i.ReplyText, Active: i.Active,
	}}
}

func toIntentResponses(intents []entity.Intent) []IntentResponse {
	out := make([]IntentResponse, len(intents))
	for n, i := range intents {
		out[n] = toIntentResponse(i)
	}
	return out
}

func toSettingsFields(s *entity.Settings) SettingsFields {
	return SettingsFields{
		Personality: string(s.Personality), GreetingText: s.GreetingText, OffTopicText: s.OffTopicText,
		HandoffText: s.HandoffText, GoodbyeText: s.GoodbyeText, Knowledge: s.Knowledge,
	}
}

func toPersonalities() []PersonalityInfo {
	out := make([]PersonalityInfo, 0, len(entity.Personas))
	for _, p := range entity.Personas {
		out = append(out, PersonalityInfo{
			Key: string(p.Key), Name: p.Name, ThaiName: p.ThaiName, Female: p.Female, Friendly: p.Friendly,
			GreetingText: p.GreetingText, OffTopicText: p.OffTopicText, HandoffText: p.HandoffText, GoodbyeText: p.GoodbyeText,
		})
	}
	return out
}

func (f SettingsFields) settings() entity.Settings {
	return entity.Settings{
		Personality: entity.Personality(f.Personality), GreetingText: f.GreetingText, OffTopicText: f.OffTopicText,
		HandoffText: f.HandoffText, GoodbyeText: f.GoodbyeText, Knowledge: f.Knowledge,
	}
}

func toTestResponse(o *port.Outcome) (TestResponse, error) {
	reply := Reply{Text: o.Reply.Text, TotalRooms: o.Reply.TotalRooms, Rooms: []ReplyRoom{}, QuickReplies: []QuickReply{}, Photos: nonNil(o.Reply.Photos)}
	if l := o.Reply.Location; l != nil {
		reply.Location = &Location{Title: l.Title, Address: l.Address, Latitude: l.Latitude, Longitude: l.Longitude}
	}
	var moveIn *string
	if o.Filters.MoveIn != nil {
		s := o.Filters.MoveIn.Format(time.DateOnly)
		moveIn = &s
	}
	for _, q := range o.Reply.QuickReplies {
		reply.QuickReplies = append(reply.QuickReplies, QuickReply{Label: q.Label, Text: q.Text})
	}
	for _, room := range o.Reply.Rooms {
		var from *string
		if room.AvailableFrom != nil {
			s := room.AvailableFrom.Format(time.DateOnly)
			from = &s
		}
		reply.Rooms = append(reply.Rooms, ReplyRoom{
			ID: room.ID.String(), PropertyName: room.PropertyName, Building: room.Building, Floor: room.Floor, Number: room.Number,
			Type: room.Type, Status: room.Status, SizeSqm: room.SizeSqm, Rent: room.Rent, AvailableFrom: from, PhotoURL: room.PhotoURL,
		})
	}
	flexJSON, err := flex.Rooms(o.Reply)
	if err != nil {
		return TestResponse{}, err
	}
	f := o.Filters
	return TestResponse{
		Action: string(o.Action), Reason: string(o.Reason), CustomName: o.CustomName,
		PlanAction: string(o.Plan.Action), Lang: o.Plan.Lang, NeedRooms: nonNil(o.Plan.NeedRooms),
		FilterProperty: f.Property, FilterExceptProperty: f.ExceptProperty, FilterRooms: nonNil(f.RoomNumbers), FilterRoomType: f.RoomType,
		FilterBedrooms: f.Bedrooms, FilterSizeSqm: f.SizeSqm, FilterFloorMin: f.FloorMin, FilterFloorMax: f.FloorMax,
		FilterRentMin: f.RentMin, FilterRentMax: f.RentMax, FilterRentAbout: f.RentAbout, FilterMoveIn: moveIn, FilterRelaxed: nonNil(f.Relaxed),
		Rounds: o.Rounds, Model: o.Model, InputTokens: o.InputTokens, OutputTokens: o.OutputTokens,
		LatencyMs: o.Latency.Milliseconds(), Reply: reply, FlexJSON: flexJSON,
	}, nil
}

// nonNil makes an empty list encode as [] rather than null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
