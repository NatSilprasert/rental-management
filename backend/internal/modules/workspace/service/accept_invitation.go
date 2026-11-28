package service

import (
	"context"
	"errors"
	"fmt"

	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
)

// AcceptInvitation adds the signed-in user to the workspace. The user's email
// must match the invited email. Joining this way completes their registration.
func (s *Service) AcceptInvitation(ctx context.Context, rawToken string, u *userentity.User) (*entity.Member, error) {
	inv, err := s.findInvitation(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	switch inv.Status(s.now()) {
	case entity.InvitationAccepted:
		return nil, apperr.Conflict("This invitation has already been used")
	case entity.InvitationExpired:
		return nil, apperr.Validation("This invitation has expired. Ask for a new one")
	}
	if !inv.IsFor(u.Email) {
		return nil, apperr.Forbidden(fmt.Sprintf("This invitation was sent to %s. Sign in with that account to accept it", inv.Email))
	}

	if existing, err := s.repo.GetMembership(ctx, inv.WorkspaceID, u.ID); err == nil {
		_ = s.repo.MarkAccepted(ctx, inv.ID, u.ID, s.now())
		if err := s.users.MarkOnboarded(ctx, u.ID, s.now()); err != nil {
			return nil, err
		}
		return existing, nil
	} else if !errors.Is(err, apperr.ErrNotFound) {
		return nil, err
	}

	m := &entity.Member{WorkspaceID: inv.WorkspaceID, UserID: u.ID, Role: inv.Role}
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := s.repo.MarkAccepted(ctx, inv.ID, u.ID, s.now()); err != nil {
			return err
		}
		// MarkAccepted locked the row, so this role can no longer be edited:
		// read it again in case it changed since the lookup above.
		current, err := s.findInvitation(ctx, rawToken)
		if err != nil {
			return err
		}
		m.Role = current.Role
		if err := s.repo.AddMember(ctx, m); err != nil {
			return err
		}
		return s.users.MarkOnboarded(ctx, u.ID, s.now())
	})
	if err != nil {
		return nil, err
	}
	m.Workspace = inv.Workspace
	return m, nil
}
