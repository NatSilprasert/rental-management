package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
)

func (s *Service) UpdateIntent(ctx context.Context, workspaceID, id uuid.UUID, d entity.IntentDetails) (*entity.Intent, error) {
	if err := d.Normalize(); err != nil {
		return nil, err
	}
	return explainConflict(s.repo.UpdateIntent(ctx, workspaceID, id, d))
}
