// Package service implements the workspace use cases, one per file.
package service

import (
	"time"

	"rental-management/backend/internal/modules/workspace/port"
)

type Service struct {
	repo          port.Repository
	users         port.UserRegistry
	tx            port.TxManager
	invitationTTL time.Duration
	now           func() time.Time
}

var _ port.UseCase = (*Service)(nil)

func New(repo port.Repository, users port.UserRegistry, tx port.TxManager, invitationTTL time.Duration) *Service {
	return &Service{
		repo: repo, users: users, tx: tx, invitationTTL: invitationTTL,
		now: func() time.Time { return time.Now().UTC() },
	}
}
