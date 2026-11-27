// Package service implements the auth use cases, one per file.
package service

import (
	"time"

	"rental-management/backend/internal/modules/auth/port"
)

type Service struct {
	users    port.UserRepository
	sessions port.SessionRepository
	google   port.IdentityProvider // nil when Google sign-in isn't configured
	ttl      time.Duration
	now      func() time.Time
}

var _ port.UseCase = (*Service)(nil)

func New(users port.UserRepository, sessions port.SessionRepository, google port.IdentityProvider, sessionTTL time.Duration) *Service {
	return &Service{
		users: users, sessions: sessions, google: google, ttl: sessionTTL,
		now: func() time.Time { return time.Now().UTC() },
	}
}
