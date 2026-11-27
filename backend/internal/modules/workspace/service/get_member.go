package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
)

// getMember is shared by the member use cases.
func (s *Service) getMember(ctx context.Context, workspaceID, userID uuid.UUID) (*entity.Member, error) {
	m, err := s.repo.GetMember(ctx, workspaceID, userID)
	if errors.Is(err, apperr.ErrNotFound) {
		return nil, apperr.NotFound("Member not found")
	}
	return m, err
}
