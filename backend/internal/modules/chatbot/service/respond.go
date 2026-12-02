package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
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
	t := turn{out: &port.Outcome{}, in: in, rooms: rooms, customs: customs, settings: *settings, ai: s.planner}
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
		// Without the AI there's no telling the language, so it's read from the message.
		if !hasThai(t.in.Message) && strings.ContainsFunc(t.in.Message, unicode.IsLetter) {
			t.voice = roomsearch.VoiceOf(t.settings.Persona(), "en")
		}
		t.ai = nil
		t.handoff(ctx, port.ReasonAIFails)
		return t.out, nil
	}
	t.out.Plan = plan
	t.act(ctx, plan)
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
	ai       port.Planner // translates; nil when the AI couldn't be reached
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
func (t *turn) act(ctx context.Context, plan port.Plan) {
	t.plan = plan
	t.voice = roomsearch.VoiceOf(t.settings.Persona(), plan.Lang)
	out := t.out
	out.Action, out.Filters = plan.Action, plan.Filters

	switch plan.Action {
	case port.ActionCustom:
		at := slices.IndexFunc(t.customs, func(i entity.Intent) bool { return i.Key == plan.Custom })
		if at < 0 {
			t.handoff(ctx, port.ReasonNoAnswer)
			return
		}
		out.Reply = port.Reply{Text: t.say(ctx, port.ActionCustom, t.customs[at].ReplyText)}
	case port.ActionGreeting, port.ActionOffTopic, port.ActionGoodbye:
		out.Reply = port.Reply{Text: t.say(ctx, plan.Action, map[port.Action]string{
			port.ActionGreeting: t.settings.GreetingText, port.ActionOffTopic: t.settings.OffTopicText, port.ActionGoodbye: t.settings.GoodbyeText,
		}[plan.Action])}
	case port.ActionHandoff:
		reason := plan.Handoff
		if !slices.Contains(port.HandoffReasons, reason) {
			reason = port.ReasonNoAnswer
		}
		t.handoff(ctx, reason)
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
			t.handoff(ctx, port.ReasonNoAnswer)
			return
		}
		if t.madeUp(plan.Text) {
			t.handoff(ctx, port.ReasonMadeUp)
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
func (t *turn) handoff(ctx context.Context, reason port.Reason) {
	text := t.say(ctx, port.ActionHandoff, t.settings.HandoffText)
	t.out.Action, t.out.Reason, t.out.Reply = port.ActionHandoff, reason, port.Reply{Text: text}
}

// say is a reply written in advance, by the owner or the character. A
// customer writing in another language than it's written in gets it
// translated; if that can't be done, or can't be trusted, they get the
// character's own English for the usual replies, and the owner's words as
// written for the rest.
func (t *turn) say(ctx context.Context, action port.Action, text string) string {
	if !t.voice.English {
		// A Thai customer, and a reply the owner wrote in another language.
		if !hasThai(text) {
			if tr, ok := t.translate(ctx, text, "th"); ok && hasThai(tr) {
				return t.name(tr)
			}
		}
		return t.name(text)
	}
	// The character's own replies have an English version, which needs no asking.
	if standard, ok := english[action]; ok && t.settings.Persona().Says(string(action), text) {
		return t.name(standard)
	}
	if tr, ok := t.translate(ctx, text, t.plan.Lang); ok && translated(tr) {
		return t.name(tr)
	}
	if standard, ok := english[action]; ok {
		return t.name(standard)
	}
	return t.name(text)
}

// translate asks the AI for text in another language. It isn't trusted if
// it's the customer's own message sent back, or has a figure the text hasn't.
func (t *turn) translate(ctx context.Context, text, lang string) (string, bool) {
	if t.ai == nil {
		return "", false
	}
	tr, err := t.ai.Translate(ctx, text, lang)
	if err != nil {
		slog.WarnContext(ctx, "couldn't translate a reply", "lang", lang, "error", err)
		return "", false
	}
	t.out.InputTokens += tr.InputTokens
	t.out.OutputTokens += tr.OutputTokens
	switch {
	case tr.Text == "" || strings.EqualFold(tr.Text, strings.TrimSpace(t.in.Message)):
		return "", false
	}
	if figure, bad := thaitext.UnverifiedFigure(tr.Text, text); bad {
		slog.WarnContext(ctx, "dropped a translation: a figure not in the text", "figure", figure)
		return "", false
	}
	return tr.Text, true
}

// translated is whether text is written in English: a Thai place or business
// name in it is fine, but a Thai sentence isn't.
func translated(text string) bool {
	var thai, letters int
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsMark(r) {
			letters++
			if r >= 0x0E00 && r <= 0x0E7F {
				thai++
			}
		}
	}
	return letters > 0 && thai*2 <= letters
}

func hasThai(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool { return r >= 0x0E00 && r <= 0x0E7F })
}

// english is the character's own replies in English.
var english = map[port.Action]string{
	port.ActionGreeting: "Hello! I'm {bot}, {business}'s assistant. Ask me anything about our rooms.",
	port.ActionOffTopic: "Sorry, I can only help with renting a room at {business}.",
	port.ActionGoodbye:  "You're welcome! Message us any time if you'd like to see a room.",
	port.ActionHandoff:  "Let me pass this to our staff. They'll get back to you shortly.",
}

func (t *turn) name(text string) string {
	persona := t.settings.Persona()
	// A text in Thai names people as Thai does, whoever's asking.
	if !translated(text) {
		return port.Fill(text, t.in.Business, port.Contact, persona.ThaiName)
	}
	// English has no "คุณลูกค้า": the customer isn't named, and the character
	// goes by its English name.
	text = contactSlot.ReplaceAllString(text, "")
	text = strings.NewReplacer(" ,", ",", ",!", "!", ",.", ".", ",?", "?").Replace(text)
	text = port.Fill(text, t.in.Business, "", persona.Name)
	return thaiParticle.ReplaceAllString(text, "$1")
}

// contactSlot is a {name} in a sentence, with the space and comma before it.
var contactSlot = regexp.MustCompile(`\s*,?\s*\{name\}`)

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
