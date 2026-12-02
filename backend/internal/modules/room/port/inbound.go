// Package port declares the room module's boundaries.
//   - inbound.go:  what the module offers (called by adapters such as rest)
//   - outbound.go: what the module needs (implemented by adapters)
package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
)

// Filter narrows ListRooms; zero values match everything.
type Filter struct {
	PropertyName string
	Status       entity.RoomStatus
}

// UseCase is the inbound port. Every call is scoped to one workspace.
type UseCase interface {
	CreateRoom(ctx context.Context, workspaceID uuid.UUID, d entity.Details) (*entity.Room, error)
	ListRooms(ctx context.Context, workspaceID uuid.UUID, f Filter) ([]entity.Room, error)
	GetRoom(ctx context.Context, workspaceID, id uuid.UUID) (*entity.Room, error)
	// UpdateRoom replaces every editable field.
	UpdateRoom(ctx context.Context, workspaceID, id uuid.UUID, d entity.Details) (*entity.Room, error)
	// ChangeRoomStatus is the only room change staff may make.
	ChangeRoomStatus(ctx context.Context, workspaceID, id uuid.UUID, status entity.RoomStatus, availableFrom *time.Time) (*entity.Room, error)
	DeleteRoom(ctx context.Context, workspaceID, id uuid.UUID) error

	// CreatePhotoUpload says where the browser should send an image.
	CreatePhotoUpload(ctx context.Context, workspaceID, roomID uuid.UUID, contentType string, size int64) (*PhotoUpload, error)
	// AddPhoto checks an uploaded image and appends it to the room's photos.
	AddPhoto(ctx context.Context, workspaceID, roomID, uploadID uuid.UUID) (*entity.Room, error)
	// ReorderPhotos puts the room's photos in the given order; the first is the cover.
	ReorderPhotos(ctx context.Context, workspaceID, roomID uuid.UUID, photoIDs []uuid.UUID) (*entity.Room, error)
	RemovePhoto(ctx context.Context, workspaceID, roomID, photoID uuid.UUID) (*entity.Room, error)
}

// PhotoUpload is a short-lived permit to upload one image: PUT the bytes to
// URL with Headers, then pass ID to AddPhoto.
type PhotoUpload struct {
	ID      uuid.UUID
	URL     string
	Headers map[string]string
}
