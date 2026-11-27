package service

import (
	"context"

	"rental-management/backend/internal/platform/token"
)

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return s.sessions.DeleteByHash(ctx, token.Hash(rawToken))
}
