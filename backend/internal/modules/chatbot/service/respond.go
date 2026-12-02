package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/lib/conversation"
	"rental-management/backend/internal/modules/chatbot/lib/roomsearch"
	"rental-management/backend/internal/modules/chatbot/lib/thaitext"
	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/apperr"
)

// maxDetails is how many rooms' details the AI may ask for at once.
const maxDetails = 10

// Respond decides how to answer a message. The AI reads it, with the chat
// before it, and decides what to do (show rooms, answer, send photos or a
// map, hand over to a person) and what to say. The code does it: rooms,
// photos and pins come from the database, the sentences about rooms are the
// code's own, and nothing the AI says is sent with a figure that isn't in the
// facts.
//
// The AI is told of the rooms only as properties. When it needs a room's
// details to answer, it asks, and is asked again with them: a second round.
func (s *Service) Respond(ctx context.Context, workspaceID uuid.UUID, business, message string, history []port.Turn) (*port.Outcome, error) {
	message = strings.TrimSpace(message)
	if message == "" || utf8.RuneCountInString(message) > entity.MaxMessageText {
		return nil, apperr.Validation("Type a message of up to 500 characters")
	}
	if s.planner == nil {
		return nil, apperr.Validation("The chatbot's AI isn't set up yet")
	}
	all, err := s.repo.ListIntents(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	customs := slices.DeleteFunc(all, func(i entity.Intent) bool { return !i.Active })
	settings, err := s.GetSettings(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	rooms, err := s.rooms.AllRooms(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	in := port.PlanInput{
		Message: message, History: conversation.Recent(history), Business: business, Knowledge: settings.Knowledge,
		Customs: customs, Properties: roomsearch.Properties(rooms), Settings: *settings, Today: start,
	}
	t := turn{out: &port.Outcome{}, in: in, rooms: rooms, customs: customs, settings: *settings}
	defer func() { t.out.Latency = time.Since(start) }()

	plan, ok := s.plan(ctx, &t)
	if ok && (plan.Action == port.ActionReply || plan.Action == port.ActionRooms) && len(plan.NeedRooms) > 0 {
		if t.in.Details = details(rooms, plan.NeedRooms, plan.Filters.Property); len(t.in.Details) == 0 {
			// Rooms nobody has: say so, as a search for them would.
			plan.Action, plan.Filters.RoomNumbers, plan.Text = port.ActionRooms, plan.NeedRooms, ""
		} else {
			plan, ok = s.plan(ctx, &t)
		}
	}
	if !ok {
		t.handoff(port.ReasonAIFails)
		return t.out, nil
	}
	t.out.Plan = plan
	t.act(plan)
	return t.out, nil
}

// turn is one message being answered.
type turn struct {
	out      *port.Outcome
	in       port.PlanInput
	rooms    []port.RoomInfo // every room, those not for rent too
	customs  []entity.Intent
	settings entity.Settings
	voice    roomsearch.Voice
	plan     port.Plan
}

// plan asks the AI, adding up what each round costs. ok is false when it
// couldn't be asked.
func (s *Service) plan(ctx context.Context, t *turn) (port.Plan, bool) {
	plan, err := s.planner.Plan(ctx, t.in)
	t.out.Rounds++
	if err != nil {
		slog.WarnContext(ctx, "couldn't plan a reply", "round", t.out.Rounds, "error", err)
		return port.Plan{}, false
	}
	t.out.Model = plan.Model
	t.out.InputTokens += plan.InputTokens
	t.out.OutputTokens += plan.OutputTokens
	return plan, true
}

// details are the rooms the AI asked about, by number: in the property it
// named if they're there, and anywhere if not.
func details(rooms []port.RoomInfo, numbers []string, property string) []port.RoomInfo {
	named := func(property string) []port.RoomInfo {
		return slices.DeleteFunc(slices.Clone(rooms), func(r port.RoomInfo) bool {
			return !r.ForRent() || !slices.Contains(numbers, strings.ToUpper(r.Number)) || (property != "" && r.PropertyName != property)
		})
	}
	found := named(property)
	if len(found) == 0 && property != "" {
		found = named("")
	}
	return found[:min(len(found), maxDetails)]
}

// act does what the AI decided.
func (t *turn) act(plan port.Plan) {
	t.plan = plan
	t.voice = roomsearch.VoiceOf(t.settings.Persona(), plan.Lang)
	out := t.out
	out.Action, out.Filters = plan.Action, plan.Filters

	switch plan.Action {
	case port.ActionCustom:
		at := slices.IndexFunc(t.customs, func(i entity.Intent) bool { return i.Key == plan.Custom })
		if at < 0 {
			t.handoff(port.ReasonNoAnswer)
			return
		}
		out.Reply = port.Reply{Text: t.fixed(t.customs[at].ReplyText)}
	case port.ActionGreeting, port.ActionOffTopic, port.ActionGoodbye:
		out.Reply = port.Reply{Text: t.fixed(map[port.Action]string{
			port.ActionGreeting: t.settings.GreetingText, port.ActionOffTopic: t.settings.OffTopicText, port.ActionGoodbye: t.settings.GoodbyeText,
		}[plan.Action])}
	case port.ActionHandoff:
		reason := plan.Handoff
		if !slices.Contains(port.HandoffReasons, reason) {
			reason = port.ReasonNoAnswer
		}
		t.handoff(reason)
	case port.ActionLocation:
		var reason port.Reason
		out.Reply, reason = roomsearch.Where(t.voice, t.rooms, plan.Filters.Property)
		if reason != port.ReasonNone {
			out.Action, out.Reason = port.ActionHandoff, reason
		}
	case port.ActionPhotos:
		reply, reason, found := roomsearch.Photos(t.voice, t.rooms, plan.Filters)
		if !found {
			// No room named: the cards carry a photo each.
			out.Action = port.ActionRooms
			t.showRooms()
			return
		}
		out.Reply = reply
		if reason != port.ReasonNone {
			out.Action, out.Reason = port.ActionHandoff, reason
		}
	case port.ActionRooms:
		t.showRooms()
	default: // reply
		if plan.Text == "" {
			t.handoff(port.ReasonNoAnswer)
			return
		}
		if t.madeUp(plan.Text) {
			t.handoff(port.ReasonMadeUp)
			return
		}
		out.Reply = port.Reply{Text: t.name(plan.Text)}
	}
}

// showRooms searches for the rooms the AI described, and adds what it said
// of anything else asked; or, without that, a push for a viewing.
func (t *turn) showRooms() {
	f, out := t.plan.Filters, t.out
	if f.ExceptProperty != "" && f.Property == "" && len(f.RoomNumbers) == 0 {
		out.Reply = roomsearch.Others(t.voice, t.rooms, f.ExceptProperty, f.MoveIn)
	} else {
		out.Reply, out.Filters.Relaxed, out.Reason = roomsearch.Search(t.rooms, f, t.in.Today, t.voice)
	}
	if text := t.plan.Text; text != "" && !t.madeUp(text) {
		out.Reply.Text += "\n" + t.name(text)
		return
	}
	out.Reply = roomsearch.Close(t.voice, out.Reply, f.MoveIn)
}

// handoff hands the message to a person, with the character's words for it.
func (t *turn) handoff(reason port.Reason) {
	text := t.name(t.settings.HandoffText)
	switch {
	case t.voice.English && t.plan.Action == port.ActionHandoff && translated(t.plan.Text):
		text = t.name(t.plan.Text)
	case t.voice.English:
		text = t.name(english[port.ActionHandoff])
	}
	t.out.Action, t.out.Reason, t.out.Reply = port.ActionHandoff, reason, port.Reply{Text: text}
}

// fixed is a reply written in advance, by the owner or the character: as
// written, or in the AI's translation to someone writing in another language.
func (t *turn) fixed(text string) string {
	switch {
	case t.voice.English && translated(t.plan.Text):
		return t.name(t.plan.Text)
	// The shop wrote it in another language than Thai, and a Thai customer asked.
	case !t.voice.English && hasThai(t.plan.Text) && !hasThai(text):
		return t.name(t.plan.Text)
	case t.voice.English && english[t.plan.Action] != "":
		return t.name(english[t.plan.Action])
	}
	return t.name(text)
}

// translated is whether the AI gave a translation: some text, and no Thai.
func translated(text string) bool { return text != "" && !hasThai(text) }

func hasThai(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool { return r >= 0x0E00 && r <= 0x0E7F })
}

// english stand in for the owner's replies when the AI gave no translation.
var english = map[port.Action]string{
	port.ActionGreeting: "Hello! I'm {bot}, {business}'s assistant. Ask me anything about our rooms.",
	port.ActionOffTopic: "Sorry, I can only help with renting a room at {business}.",
	port.ActionGoodbye:  "You're welcome! Message us any time if you'd like to see a room.",
	port.ActionHandoff:  "Let me pass this to our staff. They'll get back to you shortly.",
}

func (t *turn) name(text string) string {
	text = port.Fill(text, t.in.Business, port.Contact, t.settings.Persona().ThaiName)
	if t.voice.English {
		text = thaiParticle.ReplaceAllString(text, "$1")
	}
	return text
}

// thaiParticle is a Thai ending the character's style slips onto English
// ("170,000 THBค่ะ"): one not inside Thai words, such as a property's name.
var thaiParticle = regexp.MustCompile(`([^\x{0E00}-\x{0E7F}])(?:นะคะ|นะครับ|ค่ะ|ครับ|คะ|ค่า|น้า|จ้า)`)

// madeUp is whether what the AI says has a figure that's in none of the facts
// it was given, nor in the chat.
func (t *turn) madeUp(text string) bool {
	sources := []string{t.in.Message, t.in.Knowledge}
	for _, c := range t.customs {
		sources = append(sources, c.ReplyText)
	}
	for _, turn := range t.in.History {
		sources = append(sources, turn.Text)
	}
	for _, p := range t.in.Properties {
		sources = append(sources, fmt.Sprint(p.Free, " ", p.Total, " ", p.Address, " ", strings.Join(p.Rooms, " ")))
		if p.RentLow != nil {
			sources = append(sources, fmt.Sprint(*p.RentLow/100, " ", *p.RentHigh/100))
		}
		if p.DepositLow != nil {
			sources = append(sources, fmt.Sprint(*p.DepositLow/100, " ", *p.DepositHigh/100))
		}
	}
	for _, r := range t.in.Details {
		sources = append(sources, r.Figures())
	}
	if figure, made := thaitext.UnverifiedFigure(text, sources...); made {
		slog.Warn("dropped what the AI said: a figure not in the facts", "figure", figure)
		return true
	}
	return false
}
