package service

import (
	"context"
	"strings"
	"time"

	"rental-management/backend/internal/modules/auth/entity"
	userentity "rental-management/backend/internal/modules/user/entity"
)

// DevLogin signs in (creating if needed) a user by email without Google.
// Only reachable when DEV_LOGIN_ENABLED=true in development.
func (s *Service) DevLogin(ctx context.Context, email, name string, meta entity.SessionMeta) (string, time.Time, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	u, err := s.users.UpsertByGoogleSub(ctx, &userentity.User{GoogleSub: "dev|" + email, Email: email, Name: name})
	if err != nil {
		return "", time.Time{}, err
	}
	return s.createSession(ctx, u, meta)
}
