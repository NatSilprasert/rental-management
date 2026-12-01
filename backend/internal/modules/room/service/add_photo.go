package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/storage"
)

// sniffBytes is how much of a file http.DetectContentType looks at.
const sniffBytes = 512

// AddPhoto checks a finished upload and appends it to the room's photos.
// Asking again for an upload already added just returns the room.
func (s *Service) AddPhoto(ctx context.Context, workspaceID, roomID, uploadID uuid.UUID) (*entity.Room, error) {
	room, err := s.repo.Get(ctx, workspaceID, roomID)
	if err != nil {
		return nil, err
	}
	if hasPhoto(room, uploadID) {
		return s.withURLs(room, nil)
	}

	pending := entity.PendingPhotoKey(workspaceID, roomID, uploadID)
	file, err := s.photos.Stat(ctx, pending)
	if err != nil {
		return nil, uploadError("stat", err)
	}
	// reject removes an upload that will never be accepted.
	reject := func(reason error) (*entity.Room, error) {
		s.removeFile(ctx, pending)
		return nil, reason
	}
	if file.Size > entity.MaxPhotoBytes {
		return reject(photoTooLarge())
	}
	if len(room.Photos) >= entity.MaxPhotos {
		return reject(tooManyPhotos())
	}
	// Trust the bytes, not what the browser said they are.
	head, err := s.photos.ReadStart(ctx, pending, sniffBytes)
	if err != nil {
		return nil, uploadError("read", err)
	}
	contentType := http.DetectContentType(head)
	ext, ok := entity.PhotoTypes[contentType]
	if !ok {
		return reject(unsupportedPhoto())
	}

	// The upload URL still works, so the checked bytes move to a key it can't
	// write to; this fails if they changed since the check.
	photo := &entity.Photo{
		ID: uploadID, WorkspaceID: workspaceID, RoomID: roomID,
		Key: entity.PhotoKey(workspaceID, roomID, ext), ContentType: contentType, Size: file.Size,
	}
	if err := s.photos.Publish(ctx, pending, photo.Key, contentType, file.Version); err != nil {
		return nil, uploadError("publish", err)
	}

	added := false
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		// Checked again under the lock, in case two requests raced.
		if err := s.repo.LockRoom(ctx, workspaceID, roomID); err != nil {
			return err
		}
		current, err := s.repo.Get(ctx, workspaceID, roomID)
		if err != nil || hasPhoto(current, uploadID) {
			return err
		}
		if len(current.Photos) >= entity.MaxPhotos {
			return tooManyPhotos()
		}
		added = true
		return s.repo.AddPhoto(ctx, photo)
	})
	if err != nil || !added {
		s.removeFile(ctx, photo.Key)
	}
	if err != nil {
		return nil, err
	}
	s.removeFile(ctx, pending)
	return s.withURLs(s.repo.Get(ctx, workspaceID, roomID))
}

func hasPhoto(r *entity.Room, id uuid.UUID) bool {
	return slices.ContainsFunc(r.Photos, func(p entity.Photo) bool { return p.ID == id })
}

// uploadError explains a missing or replaced upload; anything else is our fault.
func uploadError(op string, err error) error {
	if errors.Is(err, storage.ErrNotFound) || errors.Is(err, storage.ErrChanged) {
		return apperr.Validation("The upload didn't finish, try again")
	}
	return apperr.Internal(fmt.Errorf("%s photo: %w", op, err))
}

func tooManyPhotos() error {
	return apperr.Validation(fmt.Sprintf("A room can have up to %d photos", entity.MaxPhotos))
}

func photoTooLarge() error { return apperr.Validation("The photo is larger than 10 MB") }

func unsupportedPhoto() error { return apperr.Validation("Upload a JPEG, PNG or WebP image") }

// removeFile deletes a stored file. A failure only leaves an unused file
// behind, so it's logged rather than returned.
func (s *Service) removeFile(ctx context.Context, key string) {
	if err := s.photos.Delete(ctx, key); err != nil {
		slog.WarnContext(ctx, "couldn't delete photo file", "key", key, "error", err)
	}
}
