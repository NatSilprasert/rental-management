package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
)

func (s *Service) UpdateRoom(ctx context.Context, workspaceID, id uuid.UUID, d entity.Details) (*entity.Room, error) {
	if err := d.Normalize(); err != nil {
		return nil, err
	}
	return s.withURLs(explainConflict(s.repo.Update(ctx, workspaceID, id, d)))
}
