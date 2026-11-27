// Package postgres is the workspace module's database adapter. GORM models and
// their mapping to domain entities stay inside this package.
package postgres

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
	"rental-management/backend/internal/modules/workspace/entity"
)

// Workspace is the "workspaces" table.
type Workspace struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`

	Name    string      `gorm:"not null"`
	OwnerID uuid.UUID   `gorm:"type:uuid;not null;index"`
	Owner   userpg.User `gorm:"constraint:OnDelete:RESTRICT"`
}

// Member is the "workspace_members" table.
type Member struct {
	WorkspaceID uuid.UUID   `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID   `gorm:"type:uuid;primaryKey;index"`
	Role        entity.Role `gorm:"type:text;not null"`
	CreatedAt   time.Time   `gorm:"not null"`
	UpdatedAt   time.Time   `gorm:"not null"`

	Workspace Workspace   `gorm:"constraint:OnDelete:CASCADE"`
	User      userpg.User `gorm:"constraint:OnDelete:CASCADE"`
}

func (Member) TableName() string { return "workspace_members" }

// Invitation is the "workspace_invitations" table.
type Invitation struct {
	ID           uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatedAt    time.Time   `gorm:"not null"`
	UpdatedAt    time.Time   `gorm:"not null"`
	WorkspaceID  uuid.UUID   `gorm:"type:uuid;not null;index"`
	Workspace    Workspace   `gorm:"constraint:OnDelete:CASCADE"`
	Email        string      `gorm:"not null;index"`
	Role         entity.Role `gorm:"type:text;not null"`
	TokenHash    string      `gorm:"not null;uniqueIndex"`
	InvitedByID  uuid.UUID   `gorm:"type:uuid;not null"`
	InvitedBy    userpg.User `gorm:"constraint:OnDelete:CASCADE"`
	ExpiresAt    time.Time   `gorm:"not null"`
	AcceptedAt   *time.Time
	AcceptedByID *uuid.UUID `gorm:"type:uuid"`
}

func (Invitation) TableName() string { return "workspace_invitations" }
