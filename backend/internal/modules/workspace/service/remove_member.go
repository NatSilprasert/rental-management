package service

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
)

// RemoveMember removes someone else (needs members:manage and a higher rank),
// or lets the actor leave. The owner can't leave or be removed.
func (s *Service) RemoveMember(ctx context.Context, actor *entity.Member, targetUserID uuid.UUID) error {
	if targetUserID == actor.UserID {
		if actor.Role == entity.RoleOwner {
			return apperr.Forbidden("The owner can't leave the workspace")
		}
		return s.repo.DeleteMember(ctx, actor.WorkspaceID, actor.UserID)
	}
	target, err := s.getMember(ctx, actor.WorkspaceID, targetUserID)
	if err != nil {
		return err
	}
	if !actor.Can(entity.PermMembersManage) || !actor.Role.Outranks(target.Role) {
		return apperr.Forbidden("You don't have permission to remove this member")
	}
	return s.repo.DeleteMember(ctx, actor.WorkspaceID, targetUserID)
}
