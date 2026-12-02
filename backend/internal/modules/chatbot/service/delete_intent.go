package service

import (
	"context"

	"github.com/google/uuid"
)

func (s *Service) DeleteIntent(ctx context.Context, workspaceID, id uuid.UUID) error {
	return s.repo.DeleteIntent(ctx, workspaceID, id)
}
