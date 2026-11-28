// Package service implements the onboarding use cases, one per file.
package service

import (
	"time"

	"rental-management/backend/internal/modules/onboarding/port"
)

type Service struct {
	repo       port.Repository
	users      port.Users
	workspaces port.Workspaces
	tx         port.TxManager
	now        func() time.Time
}

var _ port.UseCase = (*Service)(nil)

func New(repo port.Repository, users port.Users, workspaces port.Workspaces, tx port.TxManager) *Service {
	return &Service{
		repo: repo, users: users, workspaces: workspaces, tx: tx,
		now: func() time.Time { return time.Now().UTC() },
	}
}
