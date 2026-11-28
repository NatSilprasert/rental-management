package service

import (
	"context"
	"strings"

	"rental-management/backend/internal/modules/workspace/entity"
)

// RenameWorkspace returns the actor's membership with the renamed workspace.
func (s *Service) RenameWorkspace(ctx context.Context, actor *entity.Member, name string) (*entity.Member, error) {
	if err := s.repo.UpdateName(ctx, actor.WorkspaceID, strings.TrimSpace(name)); err != nil {
		return nil, err
	}
	return s.repo.GetMembership(ctx, actor.WorkspaceID, actor.UserID)
}
