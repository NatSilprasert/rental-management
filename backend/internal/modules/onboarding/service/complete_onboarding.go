package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/onboarding/entity"
	"rental-management/backend/internal/platform/apperr"
)

const maxWorkspaceName = 100

// CompleteOnboarding creates the workspace, its invitations and the referral
// answer, and marks the user registered — all of it, or none of it.
//
// It's open to users who haven't registered yet, and to registered users who no
// longer belong to any workspace.
func (s *Service) CompleteOnboarding(ctx context.Context, userID uuid.UUID, setup entity.Setup) (*entity.Result, error) {
	name := strings.TrimSpace(setup.WorkspaceName)
	if name == "" || utf8.RuneCountInString(name) > maxWorkspaceName {
		return nil, apperr.Validation("Enter a workspace name of up to 100 characters")
	}
	referral, err := newReferral(userID, setup.Source, setup.SourceDetail)
	if err != nil {
		return nil, err
	}
	if err := checkInvites(setup.Invites); err != nil {
		return nil, err
	}

	result := &entity.Result{}
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		// Locking first makes a double submit wait here, then find it's done.
		user, err := s.users.LockByID(ctx, userID)
		if err != nil {
			return err
		}
		memberships, err := s.workspaces.ListWorkspaces(ctx, userID)
		if err != nil {
			return err
		}
		if user.Onboarded() && len(memberships) > 0 {
			return apperr.Conflict("You've already finished setting up")
		}

		membership, err := s.workspaces.CreateWorkspace(ctx, user, name)
		if err != nil {
			return err
		}
		result.Membership = *membership
		for _, invite := range setup.Invites {
			token, invitation, err := s.workspaces.CreateInvitation(ctx, membership, invite.Email, invite.Role)
			if err != nil {
				return err
			}
			result.Invites = append(result.Invites, entity.SentInvite{Invitation: *invitation, Token: token})
		}
		if err := s.repo.SaveReferral(ctx, referral); err != nil {
			return err
		}
		return s.users.MarkOnboarded(ctx, userID, s.now())
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// checkInvites rejects lists the workspace rules can't catch one by one.
func checkInvites(invites []entity.Invite) error {
	if len(invites) > entity.MaxInvites {
		return apperr.Validation(fmt.Sprintf("You can invite up to %d people for now", entity.MaxInvites))
	}
	seen := make(map[string]bool, len(invites))
	for _, invite := range invites {
		email := strings.ToLower(strings.TrimSpace(invite.Email))
		// A second invitation would silently cancel the first one's link.
		if seen[email] {
			return apperr.Validation(email + " is on the list twice")
		}
		seen[email] = true
	}
	return nil
}
