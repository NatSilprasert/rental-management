package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"rental-management/backend/internal/platform/apperr"
)

func (s *Service) RevokeInvitation(ctx context.Context, workspaceID, invitationID uuid.UUID) error {
	err := s.repo.DeleteInvitation(ctx, workspaceID, invitationID)
	if errors.Is(err, apperr.ErrNotFound) {
		return apperr.NotFound("Invitation not found")
	}
	return err
}
