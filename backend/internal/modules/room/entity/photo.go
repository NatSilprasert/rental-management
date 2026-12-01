package entity

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	// MaxPhotos is how many photos one room may have.
	MaxPhotos = 20
	// MaxPhotoBytes is the largest photo accepted. The web app shrinks photos
	// before uploading, so this only stops mistakes and abuse.
	MaxPhotoBytes = 10 << 20
	// PhotoUploadTTL is how long an upload URL works.
	PhotoUploadTTL = 10 * time.Minute
)

// PhotoTypes are the image formats accepted, with the file extension stored.
var PhotoTypes = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

// PendingPhotoKey is where an upload waits until it has been checked. The
// bucket should delete anything under "pending/" after a day, which clears
// away uploads that were never confirmed.
func PendingPhotoKey(workspaceID, roomID, uploadID uuid.UUID) string {
	return fmt.Sprintf("pending/workspaces/%s/rooms/%s/%s", workspaceID, roomID, uploadID)
}

// PhotoKey is a new, never used place for a checked photo.
func PhotoKey(workspaceID, roomID uuid.UUID, ext string) string {
	return fmt.Sprintf("workspaces/%s/rooms/%s/%s.%s", workspaceID, roomID, uuid.New(), ext)
}

type Photo struct {
	ID          uuid.UUID // the ID of the upload it came from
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
