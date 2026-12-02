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
	history = recent(history)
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
	name := func(text string) string { return port.Fill(text, business, port.Contact, persona.ThaiName) }
	out := &port.Outcome{Understanding: u}
	sure := func(p port.Pick) bool { return p.Value != "" && p.Confidence >= entity.ConfidenceThreshold }
	route := port.Route(u.Route.Value)

	switch custom := slices.IndexFunc(customs, func(i entity.Intent) bool { return i.Key == u.Custom.Value }); {
	case custom >= 0 && sure(u.Custom):
		out.Path, out.CustomName = port.PathCustom, customs[custom].Name
		out.Reply = port.Reply{Text: name(customs[custom].ReplyText)}
	// Hello opens a chat. Part-way through one, thanks or goodbye is answered in
	// kind (and the sale pushed on) rather than by introducing the bot again.
	case sure(u.Route) && route == port.RouteGreeting && (len(history) == 0 || s.answerer == nil):
		out.Path, out.Reply = port.PathGreeting, port.Reply{Text: name(settings.GreetingText)}
	case sure(u.Route) && route == port.RouteOffTopic:
		out.Path, out.Reply = port.PathOffTopic, port.Reply{Text: name(settings.OffTopicText)}
	case sure(u.Route) && route == port.RouteRoomSearch:
		out.Path = port.PathSearch
		out.Filters = roomsearch.ReadFilters(message, rooms)
		// The AI names the project when it's sure; failing that, a place in the
		// message (คอนโดที่สาทร) that only one project's address has will do,
		// and failing that, the project the conversation was about.
		before := recall(message, history, rooms, forRent)
		switch {
		case sure(u.Project):
			out.Filters.Project = u.Project.Value
		case roomsearch.ProjectAt(message, forRent) != "":
			out.Filters.Project = roomsearch.ProjectAt(message, forRent)
		default:
			out.Filters.Project = before.project
		}
		// "ห้องนั้น" and "ขอดูรายละเอียด" mean the room last talked about, unless
		// the message names another project.
		if len(out.Filters.RoomNumbers) == 0 && before.back && (out.Filters.Project == "" || out.Filters.Project == before.project) {
			out.Filters.RoomNumbers = before.rooms
		}
		out.Reply, out.Filters.Relaxed, out.Reason = roomsearch.Search(rooms, out.Filters, time.Now(), roomsearch.VoiceOf(persona))
	default:
		// A question about renting, or one the AI wasn't sure of: Gemini decides.
		if !sure(u.Route) {
			out.Reason = port.ReasonUnsure
		}
		s.answer(ctx, out, answerRequest{message: message, history: history, recalled: recall(message, history, rooms, forRent), business: business, settings: *settings, customs: customs, rooms: forRent, project: project(u, sure)})
	}
	out.Latency = time.Since(start)
	return out, nil
}

// project is the project the AI picked, if it was sure.
func project(u port.Understanding, sure func(port.Pick) bool) string {
	if sure(u.Project) {
		return u.Project.Value
	}
	return ""
}
