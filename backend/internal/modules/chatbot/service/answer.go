package service

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"strings"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/lib/roomsearch"
	"rental-management/backend/internal/modules/chatbot/lib/thaitext"
	"rental-management/backend/internal/modules/chatbot/port"
)

// maxFacts is how many rooms Gemini is told about.
const maxFacts = 60

type answerRequest struct {
	message, business string
	history           []port.Turn
	recalled          recalled
	settings          entity.Settings
	customs           []entity.Intent
	rooms             []port.RoomInfo
	project           string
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

	project := cmp.Or(req.project, req.recalled.project)
	facts := narrow(req.rooms, project, req.message, req.recalled.rooms)
	got, err := s.answerer.Answer(ctx, port.AnswerInput{
		Message: req.message, History: req.history, Business: req.business, Knowledge: req.settings.Knowledge, Customs: req.customs, Rooms: facts, Persona: persona,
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
func narrow(rooms []port.RoomInfo, project, message string, earlier []string) []port.RoomInfo {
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
	if len(numbers) == 0 {
		numbers = earlier
	}
	if len(numbers) > 0 {
		keep(func(r port.RoomInfo) bool { return slices.Contains(numbers, strings.ToUpper(r.Number)) })
	}
	return picked[:min(len(picked), maxFacts)]
}
