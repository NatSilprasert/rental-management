package service

import (
	"context"
	"time"

	"rental-management/backend/internal/modules/auth/entity"
	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/platform/apperr"
)

// LoginWithGoogle verifies the Google sign-in, upserts the user and opens a
// session. It returns the raw session token for the cookie.
func (s *Service) LoginWithGoogle(ctx context.Context, code, nonce, pkceVerifier string, meta entity.SessionMeta) (string, time.Time, error) {
	if !s.GoogleEnabled() {
		return "", time.Time{}, apperr.Validation("Google sign-in is not configured")
	}
	id, err := s.google.Exchange(ctx, code, nonce, pkceVerifier)
	if err != nil {
		return "", time.Time{}, &apperr.Error{Kind: apperr.KindUnauthorized, Message: "Google sign-in failed", Err: err}
	}
	if !id.EmailVerified || id.Email == "" {
		return "", time.Time{}, apperr.Unauthorized("Your Google account email is not verified")
	}

	u, err := s.users.UpsertByGoogleSub(ctx, &userentity.User{
		GoogleSub: id.Subject, Email: id.Email, Name: id.Name, AvatarURL: id.AvatarURL,
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return s.createSession(ctx, u, meta)
}
