package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
)

func (s *Service) RemovePhoto(ctx context.Context, workspaceID, roomID, photoID uuid.UUID) (*entity.Room, error) {
	photo, err := s.repo.DeletePhoto(ctx, workspaceID, roomID, photoID)
	if err != nil {
		return nil, err
	}
	s.removeFile(ctx, photo.Key)
	return s.withURLs(s.repo.Get(ctx, workspaceID, roomID))
}
