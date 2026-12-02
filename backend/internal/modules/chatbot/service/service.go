// Package service implements the chatbot use cases.
package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/apperr"
)

type Service struct {
	repo  port.Repository
	rooms port.Rooms
	tx    port.TxManager

	// understander is nil when no AI is set up; answerer when there's no Gemini.
	understander port.Understander
	provider     string // names the understander: "jev" or "gemini"
	answerer     port.Answerer
}

var _ port.UseCase = (*Service)(nil)

// New takes a nil understander (and empty provider) when no AI is set up, and
// a nil answerer when there's no Gemini: everything but reading messages
// still works, and questions the bot can't answer go to a person.
func New(repo port.Repository, rooms port.Rooms, tx port.TxManager, understander port.Understander, provider string, answerer port.Answerer) *Service {
	return &Service{repo: repo, rooms: rooms, tx: tx, understander: understander, provider: provider, answerer: answerer}
}

func (s *Service) Capabilities() port.Capabilities {
	return port.Capabilities{Understander: s.provider, Answerer: s.answerer != nil}
}

func (s *Service) ListIntents(ctx context.Context, workspaceID uuid.UUID) ([]entity.Intent, error) {
	return s.repo.ListIntents(ctx, workspaceID)
}

// explainConflict names the unique name rule.
func explainConflict(i *entity.Intent, err error) (*entity.Intent, error) {
	if errors.Is(err, apperr.ErrConflict) {
		return nil, apperr.Conflict("There is already a reply with that name")
	}
	return i, err
}
