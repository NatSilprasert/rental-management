package service

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/lib/conversation"
	"rental-management/backend/internal/modules/chatbot/lib/roomsearch"
	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/apperr"
)

// understandTimeout keeps whoever is testing from waiting through every retry.
const understandTimeout = 20 * time.Second

// Respond decides how to answer a message:
//
//  1. a custom reply the owner set, sent as written
//  2. a question about a room, or whether one is free, answered from the
//     database as a sentence and cards
//  3. any other question about renting, answered by Gemini from the facts
//  4. anything else is declined, or handed to a person
//
// The AI reads the message once; the code decides the path.
func (s *Service) Respond(ctx context.Context, workspaceID uuid.UUID, business, message string, history []port.Turn) (*port.Outcome, error) {
	message = strings.TrimSpace(message)
	history = conversation.Recent(history)
	if message == "" || utf8.RuneCountInString(message) > entity.MaxMessageText {
		return nil, apperr.Validation("Type a message of up to 500 characters")
	}
	if s.understander == nil {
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

	forRent := slices.DeleteFunc(slices.Clone(rooms), func(r port.RoomInfo) bool { return !r.ForRent() })

	understandCtx, cancel := context.WithTimeout(ctx, understandTimeout)
	defer cancel()
	start := time.Now()
	u, err := s.understander.Understand(understandCtx, port.UnderstandInput{Message: message, History: history, Customs: customs, Rooms: forRent})
	if err != nil {
		slog.WarnContext(ctx, "couldn't understand a message", "provider", s.provider, "error", err)
		return nil, apperr.Validation("Couldn't reach the AI, try again")
	}

	persona := settings.Persona()
	voice := roomsearch.VoiceOf(persona)
	name := func(text string) string { return port.Fill(text, business, port.Contact, persona.ThaiName) }
	out := &port.Outcome{Understanding: u}
	sure := func(p port.Pick) bool { return p.Value != "" && p.Confidence >= entity.ConfidenceThreshold }
	route := port.Route(u.Route.Value)
	if !sure(u.Route) {
		route = ""
	}
	// A message sure to ask about rooms and something else is a room search
	// first, whichever kind the AI leaned to.
	if sure(u.Also) && (route == "" || route == port.RouteRentalQuestion) {
		route = port.RouteRoomSearch
	}
	now := time.Now()
	before := conversation.Recall(message, history, rooms, forRent, now)
	handoff := func(reason port.Reason) {
		out.Path, out.Reason, out.Reply = port.PathHandoff, reason, port.Reply{Text: name(settings.HandoffText)}
	}
	ask := answerRequest{message: message, history: history, recalled: before, business: business, settings: *settings, customs: customs, rooms: forRent, project: project(u, sure)}

	switch custom := slices.IndexFunc(customs, func(i entity.Intent) bool { return i.Key == u.Custom.Value }); {
	case custom >= 0 && sure(u.Custom):
		out.Path, out.CustomName = port.PathCustom, customs[custom].Name
		out.Reply = port.Reply{Text: name(customs[custom].ReplyText)}
	// Hello opens a chat. Part-way through one, it's answered in kind (and the
	// sale pushed on) rather than by introducing the bot again.
	case route == port.RouteGreeting && (len(history) == 0 || s.answerer == nil):
		out.Path, out.Reply = port.PathGreeting, port.Reply{Text: name(settings.GreetingText)}
	case route == port.RouteGoodbye:
		out.Path, out.Reply = port.PathGoodbye, port.Reply{Text: name(settings.GoodbyeText)}
	case route == port.RouteOffTopic:
		out.Path, out.Reply = port.PathOffTopic, port.Reply{Text: name(settings.OffTopicText)}
	// Prices are agreed by a person, and someone asking for one gets one.
	case route == port.RouteNegotiate:
		handoff(port.ReasonNegotiate)
	case route == port.RouteAskPerson:
		handoff(port.ReasonAskedPerson)
	case route == port.RouteLocation:
		out.Path = port.PathLocation
		out.Filters.Project = s.projectOf(u, sure, message, forRent, before)
		if out.Reply, out.Reason = roomsearch.Where(voice, rooms, out.Filters.Project); out.Reason == port.ReasonNoLocation {
			out.Path = port.PathHandoff
		}
	case route == port.RoutePhotos || route == port.RouteRoomSearch:
		out.Filters = s.searchFilters(u, sure, message, rooms, forRent, before, now)
		if route == port.RoutePhotos {
			if reply, reason, ok := roomsearch.Photos(voice, rooms, out.Filters); ok {
				out.Path, out.Reply, out.Reason = port.PathPhotos, reply, reason
				if reason == port.ReasonNoPhotos {
					out.Path = port.PathHandoff
				}
				break
			}
			// No room named: the cards show a photo of each.
		}
		out.Path = port.PathSearch
		out.Reply, out.Filters.Relaxed, out.Reason = roomsearch.Search(rooms, out.Filters, now, voice)
		// A message that asks something else too has Gemini answer the rest,
		// and close the sale; otherwise the bot closes it.
		// What Gemini can't answer of the rest goes to a person.
		if sure(u.Also) && s.answerer != nil {
			ask.shown = out.Reply.Text
			if rest, ok := s.answerRest(ctx, out, ask); ok {
				out.Reply.Text += "\n" + rest
				break
			}
			out.Reply = roomsearch.Close(voice, out.Reply, out.Filters.MoveIn)
			out.Reply.Text += "\n" + name(settings.HandoffText)
			break
		}
		out.Reply = roomsearch.Close(voice, out.Reply, out.Filters.MoveIn)
	default:
		// A question about renting, or one the AI wasn't sure of: Gemini decides.
		if !sure(u.Route) {
			out.Reason = port.ReasonUnsure
		}
		s.answer(ctx, out, ask)
	}
	s.translate(ctx, out, message)
	out.Latency = time.Since(start)
	return out, nil
}

// projectOf is the project a message is about: the one the AI picked if it's
// sure; failing that, a place in the message (คอนโดที่สาทร) only one project's
// address has; and failing that, the project the conversation was about.
func (s *Service) projectOf(u port.Understanding, sure func(port.Pick) bool, message string, forRent []port.RoomInfo, before conversation.Recalled) string {
	switch {
	case sure(u.Project):
		return u.Project.Value
	case roomsearch.ProjectAt(message, forRent) != "":
		return roomsearch.ProjectAt(message, forRent)
	}
	return before.Project
}

// searchFilters are what a message looks for, with what the conversation
// settled filled in.
func (s *Service) searchFilters(u port.Understanding, sure func(port.Pick) bool, message string, rooms, forRent []port.RoomInfo, before conversation.Recalled, now time.Time) port.Filters {
	f := roomsearch.ReadFilters(message, rooms, now)
	f.Project = s.projectOf(u, sure, message, forRent, before)
	// "ห้องนั้น" and "ขอดูรายละเอียด" mean the room last talked about, unless
	// the message names another project.
	if len(f.RoomNumbers) == 0 && before.Back && (f.Project == "" || f.Project == before.Project) {
		f.RoomNumbers = before.Rooms
	}
	return f
}

// project is the project the AI picked, if it was sure.
func project(u port.Understanding, sure func(port.Pick) bool) string {
	if sure(u.Project) {
		return u.Project.Value
	}
	return ""
}
