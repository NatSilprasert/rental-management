package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
)

func (s *Service) ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]entity.Member, error) {
	return s.repo.ListMembers(ctx, workspaceID)
}
