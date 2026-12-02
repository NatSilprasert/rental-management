package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/platform/apperr"
)

func (s *Service) GetSettings(ctx context.Context, workspaceID uuid.UUID) (*entity.Settings, error) {
	saved, err := s.repo.GetSettings(ctx, workspaceID)
	if errors.Is(err, apperr.ErrNotFound) {
		defaults := entity.DefaultSettings(workspaceID)
		return &defaults, nil
	}
	return saved, err
}

func (s *Service) UpdateSettings(ctx context.Context, settings entity.Settings) (*entity.Settings, error) {
	if err := settings.Normalize(); err != nil {
		return nil, err
	}
	return s.repo.SaveSettings(ctx, settings)
}
