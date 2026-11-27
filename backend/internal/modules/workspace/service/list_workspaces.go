package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
)

// ListWorkspaces returns the user's memberships, each with its workspace.
func (s *Service) ListWorkspaces(ctx context.Context, userID uuid.UUID) ([]entity.Member, error) {
	return s.repo.ListForUser(ctx, userID)
}
