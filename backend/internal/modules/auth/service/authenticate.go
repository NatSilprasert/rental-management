package service

import (
	"context"
	"errors"
	"time"

	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/token"
)

// Authenticate resolves a raw session token to its user. Sessions slide:
// when less than half the TTL remains, the expiry is pushed out and the new
// expiry is returned so the caller can refresh the cookie.
func (s *Service) Authenticate(ctx context.Context, rawToken string) (*userentity.User, *time.Time, error) {
	if rawToken == "" {
		return nil, nil, apperr.Unauthorized("Please sign in")
	}
	now := s.now()
	sess, err := s.sessions.FindActive(ctx, token.Hash(rawToken), now)
	if errors.Is(err, apperr.ErrNotFound) {
		return nil, nil, apperr.Unauthorized("Your session has expired. Please sign in again")
	}
	if err != nil {
		return nil, nil, err
	}

	if sess.NeedsRenewal(now, s.ttl) {
		newExpiry := now.Add(s.ttl)
		if err := s.sessions.Extend(ctx, sess.ID, newExpiry); err != nil {
			return nil, nil, err
		}
		return &sess.User, &newExpiry, nil
	}
	return &sess.User, nil, nil
}
