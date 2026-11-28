package service

import (
	"context"
	"fmt"
	"strings"

	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/token"
)

// CreateInvitation creates an invitation and returns its raw token (only time
// it's available). Re-inviting the same email replaces the earlier pending invite.
func (s *Service) CreateInvitation(ctx context.Context, actor *entity.Member, email string, role entity.Role) (string, *entity.Invitation, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !role.Valid() || role == entity.RoleOwner {
		return "", nil, apperr.Validation("Invalid role")
	}
	if !actor.Role.Outranks(role) {
		return "", nil, apperr.Forbidden(fmt.Sprintf("You can't invite someone as %s", role))
	}
	isMember, err := s.repo.IsMemberByEmail(ctx, actor.WorkspaceID, email)
	if err != nil {
		return "", nil, err
	}
	if isMember {
		return "", nil, apperr.Conflict("This person is already a member")
	}

	raw, hash := token.New()
	draft := &entity.Invitation{
		WorkspaceID: actor.WorkspaceID, Email: email, Role: role, TokenHash: hash,
		InvitedByID: actor.UserID, ExpiresAt: s.now().Add(s.invitationTTL),
	}
	var inv *entity.Invitation
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.repo.DeletePendingByEmail(ctx, actor.WorkspaceID, email); err != nil {
			return err
		}
		inv, err = s.repo.CreateInvitation(ctx, draft)
		return err
	})
	if err != nil {
		return "", nil, err
	}
	return raw, inv, nil
}
