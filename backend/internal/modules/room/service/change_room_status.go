package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/platform/apperr"
)

func (s *Service) ChangeRoomStatus(ctx context.Context, workspaceID, id uuid.UUID, status entity.RoomStatus, availableFrom *time.Time) (*entity.Room, error) {
	if !status.Valid() {
		return nil, apperr.Validation("Invalid room status")
	}
	if !status.TakesDate() {
		availableFrom = nil
	}
	return s.withURLs(s.repo.UpdateStatus(ctx, workspaceID, id, status, availableFrom))
}
