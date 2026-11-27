// Package entity is the auth domain model: sessions and verified identities.
package entity

import (
	"time"

	"github.com/google/uuid"

	userentity "rental-management/backend/internal/modules/user/entity"
)

// Session is a signed-in browser. Only the token's hash is kept.
type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	User      userentity.User
	TokenHash string
	ExpiresAt time.Time
	UserAgent string
	IP        string
}

// NeedsRenewal reports whether less than half of ttl remains (sliding sessions).
func (s *Session) NeedsRenewal(now time.Time, ttl time.Duration) bool {
	return s.ExpiresAt.Sub(now) < ttl/2
}

// SessionMeta is request info recorded with a new session.
type SessionMeta struct {
	UserAgent string
	IP        string
}

// Identity is what an external identity provider asserts about a person.
type Identity struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	AvatarURL     string
}
