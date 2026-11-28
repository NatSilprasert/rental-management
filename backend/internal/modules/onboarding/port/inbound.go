// Package port declares the onboarding module's boundaries.
//   - inbound.go:  what the module offers (called by adapters such as rest)
//   - outbound.go: what the module needs (implemented by adapters)
package port

import (
	"context"

	"github.com/google/uuid"

	"rental-management/backend/internal/modules/onboarding/entity"
)

// UseCase is the inbound port.
type UseCase interface {
	CompleteOnboarding(ctx context.Context, userID uuid.UUID, setup entity.Setup) (*entity.Result, error)
}
