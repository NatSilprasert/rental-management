// Package port declares the workspace module's boundaries.
//   - inbound.go:  what the module offers (called by adapters such as rest)
//   - outbound.go: what the module needs (implemented by adapters)
package port

import (
	"context"

	"github.com/google/uuid"

	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/modules/workspace/entity"
)

// UseCase is the inbound port.
type UseCase interface {
	CreateWorkspace(ctx context.Context, owner *userentity.User, name string) (*entity.Member, error)
	ListWorkspaces(ctx context.Context, userID uuid.UUID) ([]entity.Member, error)
	GetMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error)
	RenameWorkspace(ctx context.Context, workspaceID uuid.UUID, name string) (*entity.Workspace, error)
	DeleteWorkspace(ctx context.Context, workspaceID uuid.UUID) error

	ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]entity.Member, error)
	ChangeMemberRole(ctx context.Context, actor *entity.Member, targetUserID uuid.UUID, role entity.Role) (*entity.Member, error)
	RemoveMember(ctx context.Context, actor *entity.Member, targetUserID uuid.UUID) error

	CreateInvitation(ctx context.Context, actor *entity.Member, email string, role entity.Role) (rawToken string, inv *entity.Invitation, err error)
	ListInvitations(ctx context.Context, workspaceID uuid.UUID) ([]entity.Invitation, error)
	ChangeInvitationRole(ctx context.Context, actor *entity.Member, invitationID uuid.UUID, role entity.Role) (*entity.Invitation, error)
	RevokeInvitation(ctx context.Context, workspaceID, invitationID uuid.UUID) error
	PreviewInvitation(ctx context.Context, rawToken string) (*entity.Invitation, entity.InvitationStatus, error)
	AcceptInvitation(ctx context.Context, rawToken string, u *userentity.User) (*entity.Member, error)
}
