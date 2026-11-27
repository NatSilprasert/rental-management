package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
)

// GetMembership is used by the workspace middleware (and GET workspace).
// Non-members get NotFound (not Forbidden) so workspace IDs can't be probed.
func (s *Service) GetMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error) {
	m, err := s.repo.GetMembership(ctx, workspaceID, userID)
	if errors.Is(err, apperr.ErrNotFound) {
		return nil, apperr.NotFound("Workspace not found")
	}
	return m, err
}
