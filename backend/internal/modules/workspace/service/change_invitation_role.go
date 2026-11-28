package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
)

// ChangeInvitationRole edits a pending invitation; the link already sent stays
// valid. The actor must outrank both the invited role and the new one.
func (s *Service) ChangeInvitationRole(ctx context.Context, actor *entity.Member, invitationID uuid.UUID, newRole entity.Role) (*entity.Invitation, error) {
	if !newRole.Valid() || newRole == entity.RoleOwner {
		return nil, apperr.Validation("Invalid role")
	}
	inv, err := s.repo.GetPendingInvitation(ctx, actor.WorkspaceID, invitationID, s.now())
	if errors.Is(err, apperr.ErrNotFound) {
		return nil, apperr.NotFound("Invitation not found")
	}
	if err != nil {
		return nil, err
	}
	if !actor.Can(entity.PermMembersManage) || !actor.Role.Outranks(inv.Role) || !actor.Role.Outranks(newRole) {
		return nil, apperr.Forbidden("You don't have permission to change this invitation's role")
	}
	if err := s.repo.UpdateInvitationRole(ctx, actor.WorkspaceID, invitationID, newRole); err != nil {
		// Accepted or revoked since we read it.
		if errors.Is(err, apperr.ErrNotFound) {
			return nil, apperr.NotFound("Invitation not found")
		}
		return nil, err
	}
	inv.Role = newRole
	return inv, nil
}
