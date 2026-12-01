package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	"rental-management/backend/internal/platform/apperr"
)

func (s *Service) CreatePhotoUpload(ctx context.Context, workspaceID, roomID uuid.UUID, contentType string, size int64) (*port.PhotoUpload, error) {
	switch _, ok := entity.PhotoTypes[contentType]; {
	case !ok:
		return nil, unsupportedPhoto()
	case size <= 0:
		return nil, apperr.Validation("Choose a photo to upload")
	case size > entity.MaxPhotoBytes:
		return nil, photoTooLarge()
	}
	room, err := s.repo.Get(ctx, workspaceID, roomID)
	if err != nil {
		return nil, err
	}
	if len(room.Photos) >= entity.MaxPhotos {
		return nil, tooManyPhotos()
	}

	id := uuid.New()
	target, err := s.photos.PresignPut(ctx, entity.PendingPhotoKey(workspaceID, roomID, id), contentType, size, entity.PhotoUploadTTL)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("presign photo: %w", err))
	}
	return &port.PhotoUpload{ID: id, URL: target.URL, Headers: target.Headers}, nil
}
