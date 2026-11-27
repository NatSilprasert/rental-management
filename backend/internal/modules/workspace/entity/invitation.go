package entity

import (
	"strings"
	"time"

	"github.com/google/uuid"

	userentity "rental-management/backend/internal/modules/user/entity"
)

type Invitation struct {
	ID           uuid.UUID
	WorkspaceID  uuid.UUID
	Email        string // lower-case
	Role         Role
	TokenHash    string
	InvitedByID  uuid.UUID
	ExpiresAt    time.Time
	AcceptedAt   *time.Time
	AcceptedByID *uuid.UUID
	CreatedAt    time.Time

	Workspace Workspace
	InvitedBy userentity.User
}

type InvitationStatus string //	@name	InvitationStatus

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationExpired  InvitationStatus = "expired"
)

func (i *Invitation) Status(now time.Time) InvitationStatus {
	switch {
	case i.AcceptedAt != nil:
		return InvitationAccepted
	case !now.Before(i.ExpiresAt):
		return InvitationExpired
	default:
		return InvitationPending
	}
}

// IsFor reports whether the invitation was addressed to email.
func (i *Invitation) IsFor(email string) bool { return strings.EqualFold(i.Email, email) }
