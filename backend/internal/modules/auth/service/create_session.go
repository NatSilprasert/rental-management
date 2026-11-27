package service

import (
	"context"
	"time"

	"rental-management/backend/internal/modules/auth/entity"
	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/platform/token"
)

// createSession is shared by the sign-in use cases.
func (s *Service) createSession(ctx context.Context, u *userentity.User, meta entity.SessionMeta) (string, time.Time, error) {
	raw, hash := token.New()
	expiresAt := s.now().Add(s.ttl)
	err := s.sessions.Create(ctx, &entity.Session{
		UserID: u.ID, TokenHash: hash, ExpiresAt: expiresAt,
		UserAgent: truncate(meta.UserAgent, 255), IP: meta.IP,
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return raw, expiresAt, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
