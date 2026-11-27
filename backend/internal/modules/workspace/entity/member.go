package entity

import (
	"time"

	"github.com/google/uuid"

	userentity "rental-management/backend/internal/modules/user/entity"
)

// Member is a user's membership in a workspace. Workspace and User are filled
// in only by queries that load them.
type Member struct {
	WorkspaceID uuid.UUID
	UserID      uuid.UUID
	Role        Role
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Workspace Workspace
	User      userentity.User
}

func (m *Member) Can(p Permission) bool { return m.Role.Can(p) }
