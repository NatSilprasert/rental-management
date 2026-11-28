// Package service implements the onboarding use cases, one per file.
package service

import "rental-management/backend/internal/modules/onboarding/port"

type Service struct {
	repo port.Repository
}

var _ port.UseCase = (*Service)(nil)

func New(repo port.Repository) *Service { return &Service{repo: repo} }
