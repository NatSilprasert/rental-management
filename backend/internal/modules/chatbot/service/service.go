// Package service implements the chatbot use cases.
package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
)

type Service struct {
	repo  port.Repository
	rooms port.Rooms
	tx    port.TxManager

	// planner is nil when no AI is set up.
	planner port.Planner
	model   string // the planner's model, to say which AI is set up
}

var _ port.UseCase = (*Service)(nil)

// New takes a nil planner (and empty model) when no AI is set up: everything
// but answering messages still works.
func New(repo port.Repository, rooms port.Rooms, tx port.TxManager, planner port.Planner, model string) *Service {
	return &Service{repo: repo, rooms: rooms, tx: tx, planner: planner, model: model}
}

func (s *Service) Capabilities() port.Capabilities { return port.Capabilities{AI: s.model} }

func (s *Service) ListIntents(ctx context.Context, workspaceID uuid.UUID) ([]entity.Intent, error) {
	return s.repo.ListIntents(ctx, workspaceID)
}
