package service

import (
	"context"

	"github.com/google/uuid"
)

// DeleteWorkspace soft-deletes the workspace.
func (s *Service) DeleteWorkspace(ctx context.Context, workspaceID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, workspaceID)
}
