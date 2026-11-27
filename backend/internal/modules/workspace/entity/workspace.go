// Package entity is the workspace domain model: workspaces, members,
// invitations, and the role/permission rules. No GORM or HTTP here.
package entity

import (
	"time"

	"github.com/google/uuid"
)

type Workspace struct {
	ID        uuid.UUID
	Name      string
	OwnerID   uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}
