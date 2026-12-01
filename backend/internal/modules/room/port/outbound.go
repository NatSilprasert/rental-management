package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/platform/storage"
)

// Repository stores rooms and their photos. Every method is scoped to
// workspaceID, so an ID from another workspace is simply not found. Lookups,
// updates and deletes by ID return apperr NotFound when nothing matched.
// Room reads and writes return the room with its photos in order.
type Repository interface {
	Create(ctx context.Context, r *entity.Room) (*entity.Room, error)
	List(ctx context.Context, workspaceID uuid.UUID, f Filter) ([]entity.Room, error)
	Get(ctx context.Context, workspaceID, id uuid.UUID) (*entity.Room, error)
	Update(ctx context.Context, workspaceID, id uuid.UUID, d entity.Details) (*entity.Room, error)
	UpdateStatus(ctx context.Context, workspaceID, id uuid.UUID, status entity.RoomStatus, availableFrom *time.Time) (*entity.Room, error)
	Delete(ctx context.Context, workspaceID, id uuid.UUID) error

	// LockRoom holds the room's row until the transaction ends, so photo
	// changes for one room happen one at a time. NotFound if there's no room.
	LockRoom(ctx context.Context, workspaceID, id uuid.UUID) error
	// AddPhoto stores p after the room's last photo.
	AddPhoto(ctx context.Context, p *entity.Photo) error
	// SetPhotoPositions numbers the photos 0, 1, 2… in the order given.
	SetPhotoPositions(ctx context.Context, roomID uuid.UUID, photoIDs []uuid.UUID) error
	// DeletePhoto returns the deleted photo so its file can be removed.
	DeletePhoto(ctx context.Context, workspaceID, roomID, photoID uuid.UUID) (*entity.Photo, error)
}

// PhotoStorage keeps photo files (an S3-compatible bucket such as R2).
// Browsers upload to it directly; missing files are storage.ErrNotFound.
type PhotoStorage interface {
	// PresignPut lets a browser upload exactly size bytes of contentType to key.
	PresignPut(ctx context.Context, key, contentType string, size int64, ttl time.Duration) (storage.Upload, error)
	Stat(ctx context.Context, key string) (storage.Object, error)
	// ReadStart returns up to the first n bytes.
	ReadStart(ctx context.Context, key string, n int) ([]byte, error)
	// Publish copies a file to its long-lived key, or answers
	// storage.ErrChanged if it's no longer at version.
	Publish(ctx context.Context, from, to, contentType, version string) error
	Delete(ctx context.Context, key string) error
	// URL is where a browser can load the file.
	URL(key string) string
}

// TxManager runs fn atomically; repository calls made with fn's ctx join the transaction.
type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
