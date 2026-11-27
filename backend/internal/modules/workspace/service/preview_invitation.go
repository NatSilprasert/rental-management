package service

import (
	"context"

	"rental-management/backend/internal/modules/workspace/entity"
)

// PreviewInvitation looks up an invitation by its raw token (for the accept page).
func (s *Service) PreviewInvitation(ctx context.Context, rawToken string) (*entity.Invitation, entity.InvitationStatus, error) {
	inv, err := s.findInvitation(ctx, rawToken)
	if err != nil {
		return nil, "", err
	}
	return inv, inv.Status(s.now()), nil
}
