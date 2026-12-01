package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	// MaxPhotos is how many photos one room may have.
	MaxPhotos = 20
	// MaxPhotoBytes is the largest photo accepted. The web app shrinks photos
	// before uploading, so this only stops mistakes and abuse.
	MaxPhotoBytes = 10 << 20
)

// PhotoTypes are the image formats accepted, with the file extension stored.
var PhotoTypes = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

type Photo struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	RoomID      uuid.UUID
	Key         string // where the file is in storage
	ContentType string
	Size        int64
	Position    int
	CreatedAt   time.Time

	// URL is where browsers load it from; filled in by the service.
	URL string
}
