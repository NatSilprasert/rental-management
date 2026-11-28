package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
)

// Lookups return apperr NotFound when there's no matching row; updates and
// deletes by ID do too when nothing was affected.
//
// Writes return the stored entity, complete with its relations, so use cases
// and handlers never have to fill in fields themselves.

type WorkspaceRepository interface {
	Create(ctx context.Context, w *entity.Workspace) (*entity.Workspace, error)
	UpdateName(ctx context.Context, id uuid.UUID, name string) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

type MemberRepository interface {
	// AddMember returns the membership with its workspace and user.
	AddMember(ctx context.Context, m *entity.Member) (*entity.Member, error)
	// ListForUser returns the user's memberships with their (non-deleted) workspace.
	ListForUser(ctx context.Context, userID uuid.UUID) ([]entity.Member, error)
	// GetMembership returns the membership with its workspace.
	GetMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error)
	// ListMembers and GetMember return memberships with their user.
	ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]entity.Member, error)
	GetMember(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error)
	// UpdateMemberRole returns the membership with its workspace and user.
	UpdateMemberRole(ctx context.Context, workspaceID, userID uuid.UUID, role entity.Role) (*entity.Member, error)
	DeleteMember(ctx context.Context, workspaceID, userID uuid.UUID) error
	IsMemberByEmail(ctx context.Context, workspaceID uuid.UUID, email string) (bool, error)
}

type InvitationRepository interface {
	// CreateInvitation returns the invitation with its workspace and inviter.
	CreateInvitation(ctx context.Context, inv *entity.Invitation) (*entity.Invitation, error)
	// ListPendingInvitations returns unaccepted, unexpired invitations.
	ListPendingInvitations(ctx context.Context, workspaceID uuid.UUID, now time.Time) ([]entity.Invitation, error)
	// DeletePendingByEmail removes earlier pending invites so re-inviting replaces them.
	DeletePendingByEmail(ctx context.Context, workspaceID uuid.UUID, email string) error
	GetInvitationByHash(ctx context.Context, tokenHash string) (*entity.Invitation, error)
	// GetPendingInvitation returns one unaccepted, unexpired invitation with its inviter.
	GetPendingInvitation(ctx context.Context, workspaceID, id uuid.UUID, now time.Time) (*entity.Invitation, error)
	// UpdateInvitationRole only touches invitations that haven't been accepted.
	// It returns the invitation with its workspace and inviter.
	UpdateInvitationRole(ctx context.Context, workspaceID, id uuid.UUID, role entity.Role) (*entity.Invitation, error)
	DeleteInvitation(ctx context.Context, workspaceID, id uuid.UUID) error
	// MarkAccepted fails with Conflict if the invitation was already accepted,
	// so two concurrent accepts can't both succeed.
	MarkAccepted(ctx context.Context, id, userID uuid.UUID, at time.Time) error
}

// Repository is everything the use cases need from storage.
type Repository interface {
	WorkspaceRepository
	MemberRepository
	InvitationRepository
}

// UserRegistry records a user's registration status (owned by the user module).
type UserRegistry interface {
	MarkOnboarded(ctx context.Context, userID uuid.UUID, at time.Time) error
}

// TxManager runs fn atomically; repository calls made with fn's ctx join the transaction.
type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
