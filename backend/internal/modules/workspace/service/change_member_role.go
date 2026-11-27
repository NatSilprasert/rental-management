package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
)

// ChangeMemberRole: the actor must outrank both the member's current role and
// the new role. Ownership can't be granted here (needs a dedicated transfer flow).
func (s *Service) ChangeMemberRole(ctx context.Context, actor *entity.Member, targetUserID uuid.UUID, newRole entity.Role) (*entity.Member, error) {
	if !newRole.Valid() || newRole == entity.RoleOwner {
		return nil, apperr.Validation("Invalid role")
	}
	if targetUserID == actor.UserID {
		return nil, apperr.Forbidden("You can't change your own role")
	}
	target, err := s.getMember(ctx, actor.WorkspaceID, targetUserID)
	if err != nil {
		return nil, err
	}
	if !actor.Can(entity.PermMembersManage) || !actor.Role.Outranks(target.Role) || !actor.Role.Outranks(newRole) {
		return nil, apperr.Forbidden("You don't have permission to change this member's role")
	}
	if err := s.repo.UpdateMemberRole(ctx, actor.WorkspaceID, targetUserID, newRole); err != nil {
		return nil, err
	}
	target.Role = newRole
	return target, nil
}
