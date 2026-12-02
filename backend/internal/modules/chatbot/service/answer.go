package service

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"strings"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/lib/conversation"
	"rental-management/backend/internal/modules/chatbot/lib/roomsearch"
	"rental-management/backend/internal/modules/chatbot/lib/thaitext"
	"rental-management/backend/internal/modules/chatbot/port"
)

// maxFacts is how many rooms Gemini is told about.
const maxFacts = 60

type answerRequest struct {
	message, business string
	history           []port.Turn
	recalled          conversation.Recalled
	settings          entity.Settings
	customs           []entity.Intent
	rooms             []port.RoomInfo
	project           string
	shown             string // what the bot already says, when Gemini answers the rest
}

// answer has Gemini answer from the facts, or hands over to a person when it
// can't. Nothing Gemini says is sent unless it says it can answer and every
// figure in it comes from the facts.
func (s *Service) answer(ctx context.Context, out *port.Outcome, req answerRequest) {
	persona := req.settings.Persona()
	handoff := func(reason port.Reason) {
		out.Path, out.Reason = port.PathHandoff, reason
		out.Reply = port.Reply{Text: port.Fill(req.settings.HandoffText, req.business, port.Contact, persona.ThaiName)}
	}
	if s.answerer == nil {
		handoff(port.ReasonNoAnswerer)
		return
	}

	project := cmp.Or(req.project, req.recalled.Project)
	facts := narrow(req.rooms, project, req.message)
	got, err := s.answerer.Answer(ctx, port.AnswerInput{
		Message: req.message, History: req.history, Focus: req.recalled.Rooms, Shown: req.shown, Business: req.business, Knowledge: req.settings.Knowledge, Customs: req.customs, Rooms: facts, Persona: persona,
	})
	if err != nil {
		slog.WarnContext(ctx, "couldn't get an answer", "error", err)
		handoff(port.ReasonAnswerFails)
		return
	}
	out.AnswerModel = got.Model

	if got.OffTopic {
		out.Path = port.PathOffTopic
		out.Reply = port.Reply{Text: port.Fill(req.settings.OffTopicText, req.business, port.Contact, persona.ThaiName)}
		return
	}
	text := strings.TrimSpace(got.Text)
	if !got.Answerable || text == "" {
		handoff(port.ReasonNoAnswer)
		return
	}
	sources := []string{req.message, req.settings.Knowledge}
	for _, t := range req.history {
		sources = append(sources, t.Text)
	}
	for _, c := range req.customs {
		sources = append(sources, c.ReplyText)
	}
	for _, r := range facts {
		sources = append(sources, r.Figures())
	}
	if figure, made := thaitext.UnverifiedFigure(text, sources...); made {
		slog.WarnContext(ctx, "dropped an answer with a figure not in the facts", "figure", figure)
		handoff(port.ReasonMadeUp)
		return
	}

	out.Path = port.PathAnswer
	out.Reply = port.Reply{Text: port.Fill(text, req.business, port.Contact, persona.ThaiName)}
}

// narrow picks the rooms worth telling Gemini about: those of the project the
// AI picked, or the rooms the message names, or the conversation did. With nothing to go on, or nothing
// found, it's every room up to a limit.
func narrow(rooms []port.RoomInfo, project, message string) []port.RoomInfo {
	picked := slices.Clone(rooms)
	keep := func(match func(port.RoomInfo) bool) {
		if narrowed := slices.DeleteFunc(slices.Clone(picked), func(r port.RoomInfo) bool { return !match(r) }); len(narrowed) > 0 {
			picked = narrowed
		}
	}
	if project != "" {
		keep(func(r port.RoomInfo) bool { return r.ProjectName == project })
	}
	numbers := roomsearch.ParseRoomNumbers(strings.ToLower(message), rooms)
	if len(numbers) > 0 {
		keep(func(r port.RoomInfo) bool { return slices.Contains(numbers, strings.ToUpper(r.Number)) })
	}
	return picked[:min(len(picked), maxFacts)]
}

// answerRest has Gemini answer what a message asks besides the rooms already
// shown. ok is false when it can't, and the rooms alone are sent.
func (s *Service) answerRest(ctx context.Context, out *port.Outcome, req answerRequest) (string, bool) {
	part := &port.Outcome{}
	s.answer(ctx, part, req)
	out.AnswerModel = part.AnswerModel
	if part.Path != port.PathAnswer {
		return "", false
	}
	return part.Reply.Text, true
}

// translate puts a reply into the customer's language when they didn't write
// in Thai. Gemini's own answers already are. A translation that changes a
// figure isn't used.
func (s *Service) translate(ctx context.Context, out *port.Outcome, message string) {
	if s.answerer == nil || out.Path == port.PathAnswer || !thaitext.Foreign(message) {
		return
	}
	text, err := s.answerer.Translate(ctx, out.Reply.Text, message)
	if err != nil {
		slog.WarnContext(ctx, "couldn't translate a reply", "error", err)
		return
	}
	if figure, changed := thaitext.UnverifiedFigure(text, out.Reply.Text, message); changed {
		slog.WarnContext(ctx, "dropped a translation that changed a figure", "figure", figure)
		return
	}
	out.Reply.Text = text
}
