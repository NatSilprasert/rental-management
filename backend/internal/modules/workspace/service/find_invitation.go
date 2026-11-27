package service

import (
	"context"
	"errors"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/token"
)

// findInvitation is shared by the preview and accept use cases.
func (s *Service) findInvitation(ctx context.Context, rawToken string) (*entity.Invitation, error) {
	inv, err := s.repo.GetInvitationByHash(ctx, token.Hash(rawToken))
	if errors.Is(err, apperr.ErrNotFound) {
		return nil, apperr.NotFound("Invitation not found")
	}
	return inv, err
}
