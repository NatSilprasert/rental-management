package service

import (
	"context"

	"github.com/google/uuid"
)

func (s *Service) DeleteRoom(ctx context.Context, workspaceID, id uuid.UUID) error {
	return s.repo.Delete(ctx, workspaceID, id)
}
