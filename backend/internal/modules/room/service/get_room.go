package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
)

func (s *Service) GetRoom(ctx context.Context, workspaceID, id uuid.UUID) (*entity.Room, error) {
	return s.withURLs(s.repo.Get(ctx, workspaceID, id))
}
