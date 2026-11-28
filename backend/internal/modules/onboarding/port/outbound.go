package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/onboarding/entity"
	userentity "rental-management/backend/internal/modules/user/entity"
	workspaceentity "rental-management/backend/internal/modules/workspace/entity"
)

type Repository interface {
	// SaveReferral stores the user's answer, replacing any earlier one.
	SaveReferral(ctx context.Context, r *entity.Referral) error
}

// Users is the part of the user module onboarding needs.
type Users interface {
	// LockByID returns the user and holds the row until the transaction ends.
	LockByID(ctx context.Context, id uuid.UUID) (*userentity.User, error)
	MarkOnboarded(ctx context.Context, userID uuid.UUID, at time.Time) error
}

// Workspaces is the part of the workspace module onboarding needs.
type Workspaces interface {
	ListWorkspaces(ctx context.Context, userID uuid.UUID) ([]workspaceentity.Member, error)
	CreateWorkspace(ctx context.Context, owner *userentity.User, name string) (*workspaceentity.Member, error)
	CreateInvitation(ctx context.Context, actor *workspaceentity.Member, email string, role workspaceentity.Role) (string, *workspaceentity.Invitation, error)
}

// TxManager runs fn atomically; calls made with fn's ctx join the transaction.
type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
