package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	"rental-management/backend/internal/platform/apperr"
)

func (s *Service) ListRooms(ctx context.Context, workspaceID uuid.UUID, f port.Filter) ([]entity.Room, error) {
	if f.Status != "" && !f.Status.Valid() {
		return nil, apperr.Validation("Invalid room status")
	}
	f.PropertyName = strings.TrimSpace(f.PropertyName)
	rooms, err := s.repo.List(ctx, workspaceID, f)
	if err != nil {
		return nil, err
	}
	for i := range rooms {
		_, _ = s.withURLs(&rooms[i], nil)
	}
	return rooms, nil
}
