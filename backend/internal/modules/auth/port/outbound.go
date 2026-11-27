package port

import (
	"context"
	"time"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/auth/entity"
	userentity "rental-management/backend/internal/modules/user/entity"
)

type UserRepository interface {
	UpsertByGoogleSub(ctx context.Context, u *userentity.User) (*userentity.User, error)
}

type SessionRepository interface {
	Create(ctx context.Context, s *entity.Session) error
	// FindActive returns the unexpired session with its user, or apperr NotFound.
	FindActive(ctx context.Context, tokenHash string, now time.Time) (*entity.Session, error)
	Extend(ctx context.Context, id uuid.UUID, expiresAt time.Time) error
	DeleteByHash(ctx context.Context, tokenHash string) error
}

// IdentityProvider is an OpenID Connect provider (Google).
type IdentityProvider interface {
	AuthURL(state, nonce, pkceVerifier string) string
	// Exchange trades an authorization code for a verified identity, checking
	// the ID token's signature, audience and nonce.
	Exchange(ctx context.Context, code, nonce, pkceVerifier string) (*entity.Identity, error)
}
