package service

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/platform/apperr"
)

// ReorderPhotos needs every photo of the room exactly once.
func (s *Service) ReorderPhotos(ctx context.Context, workspaceID, roomID uuid.UUID, photoIDs []uuid.UUID) (*entity.Room, error) {
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.repo.LockRoom(ctx, workspaceID, roomID); err != nil {
			return err
		}
		room, err := s.repo.Get(ctx, workspaceID, roomID)
		if err != nil {
			return err
		}
		current := make([]uuid.UUID, len(room.Photos))
		for i, p := range room.Photos {
			current[i] = p.ID
		}
		given := slices.Clone(photoIDs)
		slices.SortFunc(current, compareIDs)
		slices.SortFunc(given, compareIDs)
		if !slices.Equal(current, given) {
			return apperr.Validation("The photos changed, reload and try again")
		}
		return s.repo.SetPhotoPositions(ctx, roomID, photoIDs)
	})
	if err != nil {
		return nil, err
	}
	return s.withURLs(s.repo.Get(ctx, workspaceID, roomID))
}

func compareIDs(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) }
