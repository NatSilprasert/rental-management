package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
)

// ListInvitations returns the workspace's pending invitations.
func (s *Service) ListInvitations(ctx context.Context, workspaceID uuid.UUID) ([]entity.Invitation, error) {
	return s.repo.ListPendingInvitations(ctx, workspaceID, s.now())
}
