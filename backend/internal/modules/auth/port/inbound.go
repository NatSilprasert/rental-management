// Package port declares the auth module's boundaries.
//   - inbound.go:  what the module offers (called by adapters such as rest)
//   - outbound.go: what the module needs (implemented by adapters)
package port

import (
	"context"
	"time"

	"rental-management/backend/internal/modules/auth/entity"
	userentity "rental-management/backend/internal/modules/user/entity"
)

// UseCase is the inbound port.
type UseCase interface {
	GoogleEnabled() bool
	GoogleAuthURL(state, nonce, pkceVerifier string) string
	LoginWithGoogle(ctx context.Context, code, nonce, pkceVerifier string, meta entity.SessionMeta) (rawToken string, expiresAt time.Time, err error)
	DevLogin(ctx context.Context, email, name string, meta entity.SessionMeta) (rawToken string, expiresAt time.Time, err error)
	// Authenticate resolves a session token to its user. refreshedExpiry is
	// non-nil when the session was extended and the cookie should be renewed.
	Authenticate(ctx context.Context, rawToken string) (u *userentity.User, refreshedExpiry *time.Time, err error)
	Logout(ctx context.Context, rawToken string) error
}
