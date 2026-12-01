package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	"rental-management/backend/internal/platform/apperr"
)

func (s *Service) AddPhoto(ctx context.Context, workspaceID, roomID uuid.UUID, upload port.PhotoUpload) (*entity.Room, error) {
	ext, ok := entity.PhotoTypes[upload.ContentType]
	switch {
	case !ok:
		return nil, apperr.Validation("Upload a JPEG, PNG or WebP image")
	case upload.Size > entity.MaxPhotoBytes:
		return nil, apperr.Validation("The photo is larger than 10 MB")
	}
	room, err := s.repo.Get(ctx, workspaceID, roomID)
	if err != nil {
		return nil, err
	}
	if len(room.Photos) >= entity.MaxPhotos {
		return nil, tooManyPhotos()
	}

	// The file goes up first; if the row can't be saved, it's removed again.
	photo := &entity.Photo{
		ID: uuid.New(), WorkspaceID: workspaceID, RoomID: roomID,
		ContentType: upload.ContentType, Size: upload.Size,
	}
	photo.Key = fmt.Sprintf("workspaces/%s/rooms/%s/%s.%s", workspaceID, roomID, photo.ID, ext)
	if err := s.photos.Put(ctx, photo.Key, photo.ContentType, upload.Body, upload.Size); err != nil {
		return nil, apperr.Internal(fmt.Errorf("store photo: %w", err))
	}

	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		// Checked again under the lock, in case two uploads raced.
		if err := s.repo.LockRoom(ctx, workspaceID, roomID); err != nil {
			return err
		}
		n, err := s.repo.CountPhotos(ctx, roomID)
		if err != nil {
			return err
		}
		if n >= entity.MaxPhotos {
			return tooManyPhotos()
		}
		return s.repo.AddPhoto(ctx, photo)
	})
	if err != nil {
		s.removeFile(ctx, photo.Key)
		return nil, err
	}
	return s.withURLs(s.repo.Get(ctx, workspaceID, roomID))
}

func tooManyPhotos() error {
	return apperr.Validation(fmt.Sprintf("A room can have up to %d photos", entity.MaxPhotos))
}

// removeFile deletes a stored file. A failure only leaves an unused file
// behind, so it's logged rather than returned.
func (s *Service) removeFile(ctx context.Context, key string) {
	if err := s.photos.Delete(ctx, key); err != nil {
		slog.WarnContext(ctx, "couldn't delete photo file", "key", key, "error", err)
	}
}
