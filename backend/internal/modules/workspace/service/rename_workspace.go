package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
)

func (s *Service) RenameWorkspace(ctx context.Context, workspaceID uuid.UUID, name string) (*entity.Workspace, error) {
	if err := s.repo.UpdateName(ctx, workspaceID, strings.TrimSpace(name)); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, workspaceID)
}
